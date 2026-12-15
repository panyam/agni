package classify

import ir "github.com/panyam/agni/gen/go/agni/v1/ir"

// MPNAliases lists the built-in attribute keys for a manufacturer part number, in preference order.
// It is the default of the lexicon's attribute.mpn, and a project adds its own keys there.
//
// It is exported because a reader needs the same spellings to find the fact in its own grammar (EDIF
// scans cell `property` nodes by name). This pass decides which field the fact goes into. A reader
// reads no configuration, so a project's own keys never reach that scan.
//
// These are read-only. Nothing writes a canonical MPN attribute. The answer goes in the typed
// ir.Component.mpn field, and the pass derives it FROM these raw keys. KiCad's "Part Number" field is
// here since public boards (HackRF One, Cynthion) put their part numbers in it (agni 1285), and
// "PartNumber" since Altium boards (the foxBMS ones) spell some parts that way (agni 1349).
var MPNAliases = []string{"MPN", "Manufacturer_PN", "Manufacturer PN", "mpn", "Part Number", "PartNumber"}

// StampMPN fills ir.Component.mpn once at ingestion, for every format. It is a
// DERIVED-NORMALIZATION pass under C9. No reader populates the field. A design built without the pass
// leaves it empty, and consumers read that as "no part number stated".
//
// It is a shared pass rather than reader work (agni issue 519). If one reader promoted the number
// privately, every other format would have an empty component.mpn and a silently disabled parameter
// tier. See docsite/content/build/format-reader.md#getting-the-part-number-wrong-fails-quietly.
//
// It tries three sources, most specific first, and stops at the first that answers.
//
//  1. THE COMPONENT'S OWN ATTRIBUTES, under any alias. The usual case, since a part number is stated per
//     placement and a library symbol is coarser than an orderable product.
//  2. ITS PART TYPE's typed mpn, for the sources that model the type AS an orderable part.
//  3. ITS PART TYPE's attributes, under any alias, for a reader that has not been converted to the
//     typed field.
//
// It resolves the part through PartIndex/FirstPart. Stamp and check.NewModel resolve it the same way,
// so a component's class and its part number cannot disagree about which part type it has.
//
// It is idempotent, since it skips a component that already has an MPN. The keys come from the read's
// lexicon (attribute.mpn), so the pass runs in DeriveDesign rather than with the parse.
func (l *Lexicon) StampMPN(d *ir.Design) {
	v := l.role()
	index := PartIndex(d)
	for _, c := range d.GetComponents() {
		if c.GetMpn() != "" {
			continue
		}
		if m := componentAttr(c, v.attrs.mpn); m != "" {
			c.Mpn = m
			continue
		}
		if m := l.PartMPN(FirstPart(index, c)); m != "" {
			c.Mpn = m
		}
	}
}

// PartMPN is the part number a part type states for itself: its typed mpn, else an attribute under
// one of the lexicon's MPN keys, else "" (sources 2 and 3 of StampMPN). A nil part states none. For
// an EDIF cell it is the number the cell carries, which a placement's own number can differ from
// when the part was swapped and the symbol kept (agni issue 2584).
func (l *Lexicon) PartMPN(p *ir.PartType) string {
	if p == nil {
		return ""
	}
	if m := p.GetMpn(); m != "" {
		return m
	}
	return attrValue(p.GetAttributes(), l.role().attrs.mpn)
}

// StampMPN is the process-level form of (*Lexicon).StampMPN.
func StampMPN(d *ir.Design) { ActiveLexicon().StampMPN(d) }
