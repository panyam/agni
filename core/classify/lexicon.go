package classify

import ir "github.com/panyam/agni/gen/go/agni/v1/ir"

// Lexicon is the naming vocabulary for one READ. It holds the role vocabulary (rail, ground,
// feedback, switching, control, gate-drive and supply-pin names), the classification vocabulary
// (device-class token hints) and the value vocabulary. The loader holds it as a VALUE rather than a
// process global, so two designs read in one process can be stamped with different project
// conventions (WS3-106).
//
// The stamps below turn a vocabulary into DATA (ir.Net.roles, ir.Component.device_classes, POWER_IN
// pin directions). Rules then read the data and no longer consult the vocabulary (WS3-072's
// left-shift). The package-level Stamp, StampNetRoles, StampValues and StampPowerInPins are the
// process-level forms of the methods here, and they read the globals through ActiveLexicon.
//
// A nil *Lexicon means the process defaults.
type Lexicon struct {
	Role  *RoleVocab
	Class *ClassVocab
	// Value carries the bare-number unit conventions (WS3-118).
	Value *ValueVocab
}

// DefaultLexicon returns the engine's built-in vocabularies. A read with no project convention uses
// this value.
func DefaultLexicon() *Lexicon {
	return &Lexicon{Role: DefaultRoleVocab(), Class: DefaultClassVocab(), Value: DefaultValueVocab()}
}

// ActiveLexicon captures the process-level vocabularies as a value, for callers that install a
// convention globally (`agni serve`, through naming.ApplyLexicon). The globals are read ONCE here, at
// read time, rather than by every downstream name match.
func ActiveLexicon() *Lexicon {
	return &Lexicon{Role: activeRoleVocab, Class: activeClassVocab, Value: DefaultValueVocab()}
}

// role resolves the role vocabulary, falling back to the process default, so a nil or partially
// filled Lexicon is usable. A missing half in operator config means the default, not an error.
func (l *Lexicon) role() *RoleVocab {
	if l == nil || l.Role == nil {
		return activeRoleVocab
	}
	return l.Role
}

// class resolves the classification vocabulary, with the same nil-means-default contract as role.
func (l *Lexicon) class() *ClassVocab {
	if l == nil || l.Class == nil {
		return activeClassVocab
	}
	return l.Class
}

// value resolves the bare-number unit vocabulary, with the same nil-means-default contract as role.
func (l *Lexicon) value() *ValueVocab {
	if l == nil || l.Value == nil {
		return DefaultValueVocab()
	}
	return l.Value
}

// ValueVocab returns the bare-number unit vocabulary in effect (the built-in default when unset).
func (l *Lexicon) ValueVocab() *ValueVocab { return l.value() }

// RoleVocab returns the role vocabulary in effect (the process default when unset), for consumers
// that must match a bare NAME after the read, such as the spec-language name FFIs and pin-role
// derivation, which have no net to read a stamped role from.
func (l *Lexicon) RoleVocab() *RoleVocab { return l.role() }

// ClassVocab returns the classification vocabulary in effect (the process default when unset).
func (l *Lexicon) ClassVocab() *ClassVocab { return l.class() }

// Stamp runs the classification pass with this lexicon, filling each component's device_classes SET.
// See the package-level Stamp for the pass's contract.
//
// It REPLACES the set. Replacing keeps a re-stamp idempotent, and it also drops any datasheet tag
// from an earlier StampClassesFromSpecs. So StampClassesFromSpecs must run after it. See
// docsite/content/architecture/ingestion-and-ir.md#derived-fields-and-the-tiers-that-fill-them.
func (l *Lexicon) Stamp(d *ir.Design) {
	index := PartIndex(d)
	for _, c := range d.GetComponents() {
		c.DeviceClasses = TagsOf(l.Classify(c, FirstPart(index, c)), ir.ClassSource_CLASS_SOURCE_CONVENTION)
	}
}

// StampNetRoles fills each net's roles SET from this lexicon. See the package-level StampNetRoles.
func (l *Lexicon) StampNetRoles(d *ir.Design) {
	v := l.role()
	stampMarkedRails(PartIndex(d), d.GetComponents(), d.GetNets(), v)
	for _, n := range d.GetNets() {
		n.Roles = rolesFor(v, n)
	}
	inferRails(d, v)
}

// StampPowerInPins promotes under-typed supply pins to POWER_IN using this lexicon's supply-pin names.
// See the package-level StampPowerInPins.
func (l *Lexicon) StampPowerInPins(d *ir.Design) {
	v := l.role()
	if formatTypesNoPins(d.GetSourceFormat()) {
		return
	}
	typesPowerIn := formatTypesPowerIn(d.GetSourceFormat())
	noLoad := partsDrawingNoSupply(PartIndex(d), d.GetComponents())
	for _, lib := range d.GetLibraries() {
		for _, pt := range lib.GetParts() {
			// A part type every instance of which is a connector, a test point, a passive or a diode
			// draws no supply, so a VCC pin there names the signal it carries (agni issue 1953). Stamp
			// has already classed the components, since it runs first.
			if noLoad[pt] {
				continue
			}
			for _, pin := range pt.GetPins() {
				if underspecifiedInputDir(pin.GetDirection(), typesPowerIn) && v.IsSupplyPin(pin.GetName()) {
					pin.Direction = ir.PinDirection_PIN_DIRECTION_POWER_IN
				}
			}
		}
	}
}

// drawsNoSupplyClasses are the classes whose parts pass current or carry a signal off the board and
// draw no supply: connectors, test points, two-terminal passives and the diode family.
var drawsNoSupplyClasses = map[string]bool{
	string(ClassConnector): true, string(ClassTestConnector): true, string(ClassTestPoint): true,
	string(ClassResistor): true, string(ClassThermistor): true, string(ClassCapacitor): true,
	string(ClassInductor): true, string(ClassFerrite): true, string(ClassFuse): true,
	string(ClassDiode): true,
}

// partsDrawingNoSupply returns the part types whose every instance is in drawsNoSupplyClasses
// (agni issue 1953). A part type with no instance is left out, so its pins keep the name-based
// promotion. A part shared by a connector and an IC stays out too, since the IC may draw on the pin.
// It takes the design's part index and components, read by StampPowerInPins during ingestion.
func partsDrawingNoSupply(index map[string]*ir.PartType, comps []*ir.Component) map[*ir.PartType]bool {
	noLoad := map[*ir.PartType]bool{}
	load := map[*ir.PartType]bool{}
	for _, c := range comps {
		quiet := false
		for _, name := range ClassNames(c) {
			if drawsNoSupplyClasses[name] {
				quiet = true
				break
			}
		}
		for _, s := range c.GetSections() {
			p := index[s.GetLibraryRef()+"/"+s.GetPartRef()]
			if p == nil {
				p = index["/"+s.GetPartRef()]
			}
			if p == nil {
				continue
			}
			if quiet {
				noLoad[p] = true
			} else {
				load[p] = true
			}
		}
	}
	for p := range load {
		delete(noLoad, p)
	}
	return noLoad
}
