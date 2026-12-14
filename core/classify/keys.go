package classify

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
)

// The types a property key takes (agni 2413).
const (
	KeyString  = "string"
	KeyEnum    = "enum"
	KeyVoltage = "voltage"
	KeyCurrent = "current"
)

// DefaultTolerance is the fraction a name's voltage or current widens by when its key states none.
// A 3V3 name then reads 3.135 to 3.465 V, the band a 5% regulator holds.
const DefaultTolerance = 0.05

// keySpec is one compiled KeySpec.
type keySpec struct {
	typ    string
	values map[string]string // lower-cased value -> the value as declared
	tol    float64
}

// keySchema is the keys a lexicon's assignments may set: the engine's, then a pack's over them.
type keySchema map[string]keySpec

// compileKeys merges a pack's keys over the engine's. A pack may set an engine key's tolerance or an
// enum's values, and may not change its type, since the engine's rules read the key as that type.
func compileKeys(engine, pack map[string]*configpb.KeySpec) (keySchema, error) {
	out := keySchema{}
	for _, layer := range []struct {
		keys   map[string]*configpb.KeySpec
		engine bool
	}{{engine, true}, {pack, false}} {
		names := make([]string, 0, len(layer.keys))
		for k := range layer.keys {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			spec, err := compileKey(k, layer.keys[k])
			if err != nil {
				return nil, err
			}
			if prev, ok := out[k]; ok && !layer.engine && prev.typ != spec.typ {
				return nil, fmt.Errorf("key %s: the engine reads it as %s, so a pack cannot declare it %s", k, prev.typ, spec.typ)
			}
			out[k] = spec
		}
	}
	return out, nil
}

func compileKey(name string, k *configpb.KeySpec) (keySpec, error) {
	if !keyName.MatchString(name) {
		return keySpec{}, fmt.Errorf("key %q is not a key name (lowercase letters, digits and _)", name)
	}
	spec := keySpec{typ: k.GetType()}
	switch spec.typ {
	case KeyString, KeyEnum, KeyVoltage, KeyCurrent:
	case "":
		return keySpec{}, fmt.Errorf("key %s needs a type: string, enum, voltage or current", name)
	default:
		return keySpec{}, fmt.Errorf("key %s: type %q is not string, enum, voltage or current", name, spec.typ)
	}
	if spec.typ == KeyEnum {
		if len(k.GetValues()) == 0 {
			return keySpec{}, fmt.Errorf("key %s is an enum, so it needs values", name)
		}
		spec.values = map[string]string{}
		for _, v := range k.GetValues() {
			spec.values[strings.ToLower(v)] = v
		}
	} else if len(k.GetValues()) > 0 {
		return keySpec{}, fmt.Errorf("key %s is a %s, so it takes no values", name, spec.typ)
	}
	numeric := spec.typ == KeyVoltage || spec.typ == KeyCurrent
	if k.Tolerance != nil {
		t := k.GetTolerance()
		if !numeric {
			return keySpec{}, fmt.Errorf("key %s is a %s, so it takes no tolerance", name, spec.typ)
		}
		if t < 0 || t >= 1 || math.IsNaN(t) {
			return keySpec{}, fmt.Errorf("key %s: tolerance %g is not a fraction from 0 up to 1", name, t)
		}
		spec.tol = t
	} else if numeric {
		spec.tol = DefaultTolerance
	}
	return spec, nil
}

// checkSet reports why an assignment may not set key to value: the key is undeclared, or the value is
// not of its type.
func (s keySchema) checkSet(assign, key, value string) error {
	spec, ok := s[key]
	if !ok {
		return s.undeclared(assign, key)
	}
	if _, ok := spec.read(value); !ok {
		if spec.typ == KeyEnum {
			return fmt.Errorf("assignment %s: sets %s %q, which is not one of %s", assign, key, value, spec.allowed())
		}
		return fmt.Errorf("assignment %s: sets %s %q, which is not a %s", assign, key, value, spec.typ)
	}
	return nil
}

// checkGroup reports why an assignment's named group may not set key: the key is undeclared.
func (s keySchema) checkGroup(assign, key string) error {
	if _, ok := s[key]; !ok {
		return s.undeclared(assign, key)
	}
	return nil
}

func (s keySchema) undeclared(assign, key string) error {
	return fmt.Errorf("assignment %s: sets key %s, which no keys block declares; declare it under keys: with its type", assign, key)
}

// allowed lists an enum's values for an error.
func (k keySpec) allowed() string {
	vals := make([]string, 0, len(k.values))
	for _, v := range k.values {
		vals = append(vals, v)
	}
	sort.Strings(vals)
	return strings.Join(vals, ", ")
}

// typedValue is a value read as its key's type.
type typedValue struct {
	text string
	num  *float64
	unit string
}

// read reads value as the key's type. An enum's value takes its declared spelling.
func (k keySpec) read(value string) (typedValue, bool) {
	switch k.typ {
	case KeyEnum:
		v, ok := k.values[strings.ToLower(value)]
		return typedValue{text: v}, ok
	case KeyVoltage:
		v, ok := ParseVolts(value)
		if !ok {
			return typedValue{}, false
		}
		return typedValue{text: strconv.FormatFloat(v, 'g', -1, 64), num: &v, unit: "V"}, true
	case KeyCurrent:
		v, ok := ParseAmps(value)
		if !ok {
			return typedValue{}, false
		}
		return typedValue{text: strconv.FormatFloat(v, 'g', -1, 64), num: &v, unit: "A"}, true
	}
	return typedValue{text: value}, value != ""
}

// widen is the range a name's point of a numeric key covers, by the key's tolerance.
func (k keySpec) widen(v float64) (lo, hi float64) { return WidenBy(v, k.tol) }

// WidenBy is the range v covers at a tolerance, a fraction of v. The bounds are rounded to a
// nanounit, so 1.8 at 0.05 reads 1.71 to 1.89 rather than carrying float noise.
func WidenBy(v, tol float64) (lo, hi float64) {
	d := math.Abs(v) * tol
	return roundNano(v - d), roundNano(v + d)
}

func roundNano(f float64) float64 { return math.Round(f*1e9) / 1e9 }

// ParseAmps reads a current as a name spells it: 2A, 500MA, 1A5, 0.5A, or a bare number in amps.
func ParseAmps(s string) (float64, bool) {
	u := strings.ToUpper(strings.TrimSpace(s))
	scale := 1.0
	if strings.HasSuffix(u, "MA") {
		u, scale = strings.TrimSuffix(u, "MA"), 1e-3
	} else if whole, frac, ok := strings.Cut(u, "A"); ok && frac != "" && allDigits(whole) && allDigits(frac) {
		u = whole + "." + frac
	} else {
		u = strings.TrimSuffix(u, "A")
	}
	if u == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(u, 64)
	if err != nil || v < 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}
	return v * scale, true
}

// KeyType is a key's declared type under a lexicon: the lexicon's own declaration, else the engine's,
// else "" for a key neither declares, such as one a datasheet's pin table gives (agni issue 2425).
func KeyType(lex *configpb.NamingLexicon, key string) string {
	if k, ok := lex.GetKeys()[key]; ok {
		return k.GetType()
	}
	return defaultPack().GetKeys()[key].GetType()
}

// Measured reports whether a key type is a voltage or a current, a number with a unit.
func Measured(keyType string) bool { return keyType == KeyVoltage || keyType == KeyCurrent }
