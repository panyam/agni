package xschem

import (
	"bytes"
	"path"
	"slices"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/refdes"
	"github.com/panyam/agni/internal/symread"
)

// An xschem design is hierarchical when a placed symbol is a subcircuit, `type=subcircuit` in its K
// block (agni issue 134). Its schematic is the instance's or the symbol's schematic= attribute, else
// the .sch beside the .sym with the same name, as xschem finds it. The schematic's ipin, opin and
// iopin labels are its ports, each named for the symbol pin it joins.
//
// The read names hierarchy as the gEDA read does, after lepton-netlist (symread.Graft): a part inside
// placement x1 is x1/R1, a net inside it x1/N1, and a net reaching a port takes the parent's net on
// that pin. xschem's own flat SPICE netlister joins the same pins, under SPICE names such as R1_X1,
// and testdata/hier.xschem.spice is its netlist of testdata/hier_top.sch.

// hierInstance is one placement of a subcircuit, with the schematic it reads.
type hierInstance struct {
	ref, schematic string
}

// subcircuitSchematic returns the schematic a placement of symref reads, or "" when the symbol is
// not a subcircuit. cache holds each symbol's answer.
func subcircuitSchematic(p map[string]string, symref string, open SymbolOpener, cache map[string]string) string {
	if open == nil {
		return ""
	}
	sch, ok := cache[symref]
	if !ok {
		if data, err := open(symref); err == nil {
			if objs, err := parse(bytes.NewReader(data)); err == nil {
				for _, o := range objs {
					if o.typ != 'K' {
						continue
					}
					k := props(o.braceAt(0))
					if k["type"] == "subcircuit" {
						sch = k["schematic"]
						if sch == "" {
							sch = strings.TrimSuffix(symref, path.Ext(symref)) + ".sch"
						}
					}
					break
				}
			}
		}
		cache[symref] = sch
	}
	if sch != "" && p["schematic"] != "" {
		return p["schematic"]
	}
	return sch
}

// expandHierarchy reads each placement's schematic into d in place of the subcircuit. stack is the
// schematics the read is inside, so one that places itself is refused.
func expandHierarchy(d *ir.Design, hier []hierInstance, open SymbolOpener, stack []string) {
	for _, h := range hier {
		reason := ir.UnexpandedReason_UNEXPANDED_REASON_UNSPECIFIED
		var objs []object
		switch data, err := open(h.schematic); {
		case slices.Contains(stack, h.schematic) || len(stack) >= symread.MaxHierDepth:
			reason = ir.UnexpandedReason_UNEXPANDED_REASON_CYCLE
		case err != nil || !IsXschem(data):
			reason = ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING
		default:
			if objs, err = parse(bytes.NewReader(data)); err != nil {
				reason = ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING
			}
		}
		if reason != ir.UnexpandedReason_UNEXPANDED_REASON_UNSPECIFIED {
			// The subcircuit stays a part, so its pins keep their nets, and the read says what it
			// left out.
			symread.NoteUnexpanded(d, h.schematic, "xschem-subcircuit", reason)
			continue
		}
		child, childHier, ports := extractSheet(objs, h.schematic, open)
		expandHierarchy(child, childHier, open, append(slices.Clone(stack), h.schematic))
		symread.Graft(d, child, h.ref, symread.Ports{Nets: ports})
	}
	diag := ensureDiag(d)
	diag.RefDesCollisions = symread.RefDesCollisions(d.Components)
	diag.UnannotatedComponents = refdes.Unannotated(d.Components)
}
