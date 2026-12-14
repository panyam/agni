package classify

import (
	"sort"
	"strings"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// manufacturerAttrKeys are the built-in attribute keys a part's maker is stated under, the default
// of the lexicon's attribute.manufacturer (agni issue 2503). Each is compared without regard to case.
var manufacturerAttrKeys = []string{"Manufacturer", "Manufacturer Name", "Manufacturer_Name", "MFR", "Mfr Name", "Mfg"}

// builtinMakers gives a maker the other names it is commonly stated under, the default of the
// lexicon's manufacturer map. A corporate suffix such as Inc. or Incorporated needs no entry, since
// param.SameMaker drops one, and neither does a division a maker's own name begins, such as Vishay
// Siliconix for Vishay. The entries are names no rule could derive from each other.
var builtinMakers = map[string][]string{
	"Analog Devices":            {"ADI"},
	"Diodes Incorporated":       {"Diodes Inc", "Diodes Inc."},
	"Infineon Technologies":     {"Infineon", "International Rectifier"},
	"Microchip Technology":      {"Microchip", "Atmel"},
	"NXP Semiconductors":        {"NXP"},
	"onsemi":                    {"ON Semiconductor", "ON Semi", "ONSEMI"},
	"Renesas Electronics":       {"Renesas"},
	"Samsung Electro-Mechanics": {"Samsung", "SEMCO"},
	"STMicroelectronics":        {"ST", "STMicro"},
	"Texas Instruments":         {"TI"},
}

func builtinMakerVocab() map[string]*configpb.AttributeKeys {
	out := make(map[string]*configpb.AttributeKeys, len(builtinMakers))
	for name, aliases := range builtinMakers {
		out[name] = &configpb.AttributeKeys{Keys: append([]string{}, aliases...)}
	}
	return out
}

// mergeMakers lays a convention's makers over the base's. A maker's aliases are added to the base's,
// unless the convention replaces them.
func mergeMakers(base, over map[string]*configpb.AttributeKeys) map[string]*configpb.AttributeKeys {
	if len(base)+len(over) == 0 {
		return nil
	}
	out := make(map[string]*configpb.AttributeKeys, len(base)+len(over))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range over {
		out[k] = mergeKeys(out[k], v)
	}
	return out
}

// makerKey is how two spellings of one maker's name compare: upper-cased, with spaces collapsed.
func makerKey(name string) string { return strings.Join(strings.Fields(strings.ToUpper(name)), " ") }

// compileMakers maps each maker's name, and each of its aliases, to the maker's name. An alias two
// makers both claim goes to the first maker in sorted order, so the answer never depends on map order.
func compileMakers(m map[string]*configpb.AttributeKeys) map[string]string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	out := map[string]string{}
	for _, n := range names {
		if _, taken := out[makerKey(n)]; !taken {
			out[makerKey(n)] = n
		}
	}
	for _, n := range names {
		for _, a := range m[n].GetKeys() {
			if _, taken := out[makerKey(a)]; !taken {
				out[makerKey(a)] = n
			}
		}
	}
	return out
}

// Maker returns the name the lexicon gives a maker, such as "Texas Instruments" for "TI". A name the
// lexicon does not know comes back trimmed and otherwise as given. An empty name stays empty.
func (l *Lexicon) Maker(name string) string { return l.role().maker(name) }

func (v *RoleVocab) maker(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if n, ok := v.makers[makerKey(name)]; ok {
		return n
	}
	return name
}

// StampManufacturer fills ir.Component.manufacturer once at ingestion, for every format, as StampMPN
// fills mpn (agni issue 2503). It reads the component's own attributes under the lexicon's
// attribute.manufacturer keys, then its part type's, and writes the name the lexicon gives that maker.
// A component that already has one keeps it, so the pass is idempotent.
func (l *Lexicon) StampManufacturer(d *ir.Design) {
	v := l.role()
	index := PartIndex(d)
	for _, c := range d.GetComponents() {
		if c.GetManufacturer() != "" {
			continue
		}
		m := componentAttr(c, v.attrs.manufacturer)
		if m == "" {
			if p := FirstPart(index, c); p != nil {
				m = attrValue(p.GetAttributes(), v.attrs.manufacturer)
			}
		}
		c.Manufacturer = v.maker(m)
	}
}

// StampManufacturer is the process-level form of (*Lexicon).StampManufacturer.
func StampManufacturer(d *ir.Design) { ActiveLexicon().StampManufacturer(d) }
