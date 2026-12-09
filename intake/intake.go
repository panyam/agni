// Package intake produces a SANITIZED, deterministic summary of a design (WS3-091). The
// /design-intake onboarding workflow builds on that factual skeleton. Its confidentiality guarantee
// is STRUCTURAL. The Skeleton type has no field that can hold a net name or a net-to-net connection, so
// an intake summary cannot leak the confidential parts of a design (net names, topology, layout). It
// holds only counts, device classes, part identities (the AVL/BOM view), anomaly kinds + ref-des,
// and nominal voltages. The /design-intake skill runs this first, then layers judgment on top.
package intake

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/stdlib/relations"
)

// Skeleton is the sanitized, deterministic intake summary. Every field is a COUNT, a device CLASS, a
// part identity (ref-des / MPN / manufacturer / value), an anomaly kind + ref-des, or a nominal
// VOLTAGE. There is no field for a net name, a connection, or any topology (CONSTRAINTS C16), so the
// boundary is enforced by this type. Same design + model => same Skeleton. The guarantee holds
// because the struct fits on one screen and every field's comment says what it drops.
//
// ITS JSON IS HAND-ROLLED, the one exception to the CLI's protojson convention (C31, agni issue
// 603). A proto twin would need this guarantee too. People edit a proto file to add fields for other
// reasons, so the guarantee would last only as long as everyone remembered it. Keep encoding/json
// until something needs intake on a wire, and design the guarantee then.
type Skeleton struct {
	Components    int            `json:"components"`
	Sections      int            `json:"sections"`
	Nets          int            `json:"nets"`
	ClassCount    map[string]int `json:"class_count"`              // device class (incl. family tags, so a TVS counts in both tvs and diode) -> ref-des count
	Unclassified  int            `json:"unclassified"`             // components the classifier could not place
	PartTypes     []PartTypeRow  `json:"part_types"`               // BOM grouped by (mpn, mfr, value, class), by count desc; the default view
	Parts         []PartRow      `json:"parts,omitempty"`          // per-component AVL, sorted by ref-des; emitted only with --parts full (else omitted to keep the summary small)
	RailNominals  []float64      `json:"rail_nominals"`            // distinct name-derived rail nominals; the NET NAMES are dropped here
	Anomalies     []Anomaly      `json:"anomalies,omitempty"`      // read/design issues, by kind; never a net name
	DatasheetGaps []string       `json:"datasheet_gaps,omitempty"` // MPNs on the board with no seeded PartSpec (needs a params tier)
	HasParams     bool           `json:"has_params"`               // whether MPN / datasheet-gap columns are populated
}

// PartRow is the AVL/BOM view of one component, part identity only, all safe to cross the boundary.
// MPN is empty unless a datasheet params tier is attached to the model.
type PartRow struct {
	RefDes       string `json:"ref_des"`
	MPN          string `json:"mpn,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Value        string `json:"value,omitempty"`
	Class        string `json:"class,omitempty"`
}

// PartTypeRow is one distinct part type in the BOM, a (MPN, manufacturer, value, class) tuple and how
// many components share it. It collapses jellybean passives (1000+ identical caps into one row) and
// leaves distinct MPNs one per row. A manufacturer-name variant ("Murata" vs "MURATA") shows up as
// two rows, and that is the intended AVL-hygiene signal.
type PartTypeRow struct {
	Count        int    `json:"count"`
	MPN          string `json:"mpn,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Value        string `json:"value,omitempty"`
	Class        string `json:"class,omitempty"`
}

// Anomaly is a detected read/design issue, reported as a kind + count + the ref-des it touches. It
// holds NO net name by construction, so a pin-net conflict names the pin's COMPONENT, not the nets.
type Anomaly struct {
	Kind   string   `json:"kind"`
	Count  int      `json:"count"`
	RefDes []string `json:"ref_des,omitempty"`
}

// Build computes the sanitized intake Skeleton from a loaded model. Counts come from the model's
// classified component set (mirroring the component.class relation), and rail nominals from the
// name-derived net.nominal_voltage fact, projected to the VOLTAGE only so the net name never enters
// the result.
func Build(m check.Model) *Skeleton {
	s := &Skeleton{ClassCount: map[string]int{}, HasParams: m.HasParams()}
	gaps := map[string]struct{}{}
	for _, c := range m.Components() {
		s.Components++
		s.Sections += len(c.GetSections())
		classes := m.Classes(c.RefDes)
		if len(classes) == 0 {
			s.Unclassified++
		}
		for _, cl := range classes {
			s.ClassCount[string(cl)]++
		}
		mpn := m.ComponentMPN(c.RefDes)
		s.Parts = append(s.Parts, PartRow{
			RefDes:       c.RefDes,
			MPN:          mpn,
			Manufacturer: attr(c, "Manufacturer", "manufacturer"),
			Value:        attr(c, "Value", "value"),
			Class:        string(m.ComponentClass(c.RefDes)),
		})
		if m.HasParams() && mpn != "" && m.PartSpec(c.RefDes) == nil {
			// By DISTINCT mpn, not per placement, because one seeded textproto covers every
			// component carrying that mpn (agni issue 475).
			gaps[mpn] = struct{}{}
		}
	}
	for mpn := range gaps {
		s.DatasheetGaps = append(s.DatasheetGaps, mpn)
	}
	s.Nets = len(m.Nets())
	sort.Slice(s.Parts, func(i, j int) bool { return s.Parts[i].RefDes < s.Parts[j].RefDes })

	// BOM by distinct part TYPE (see PartTypeRow), sorted by count desc.
	typeIdx := map[[4]string]int{}
	for _, p := range s.Parts {
		key := [4]string{p.MPN, p.Manufacturer, p.Value, p.Class}
		if i, ok := typeIdx[key]; ok {
			s.PartTypes[i].Count++
		} else {
			typeIdx[key] = len(s.PartTypes)
			s.PartTypes = append(s.PartTypes, PartTypeRow{Count: 1, MPN: p.MPN, Manufacturer: p.Manufacturer, Value: p.Value, Class: p.Class})
		}
	}
	sort.Slice(s.PartTypes, func(i, j int) bool {
		a, b := s.PartTypes[i], s.PartTypes[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.Class != b.Class {
			return a.Class < b.Class
		}
		if a.MPN != b.MPN {
			return a.MPN < b.MPN
		}
		return a.Manufacturer < b.Manufacturer
	})

	// Rail nominals, the name-derived nominal of each rail net kept as the VOLTAGE only (Num), distinct.
	seen := map[float64]bool{}
	// The netlist tier reads no board, so nothing in it fetches a part and it cannot fail.
	netlist, err := relations.ModelTier(context.Background(), m, facts.KindNetlist)
	if err != nil {
		panic(fmt.Sprintf("intake: the netlist tier failed: %v", err))
	}
	for _, f := range netlist {
		if f.Relation == relations.RelNetNominalVoltage && f.Num != nil && !seen[*f.Num] {
			seen[*f.Num] = true
			s.RailNominals = append(s.RailNominals, *f.Num)
		}
	}
	sort.Float64s(s.RailNominals)

	// Anomalies carry kind + count + ref-des, never a net name.
	if col := collisionRefDes(m); len(col) > 0 {
		s.Anomalies = append(s.Anomalies, Anomaly{Kind: "ref_des_collision", Count: len(col), RefDes: col})
	}
	if pnc := m.PinNetConflicts(); len(pnc) > 0 {
		seenRef := map[string]bool{}
		var refs []string
		for _, p := range pnc {
			if !seenRef[p.RefDes] {
				seenRef[p.RefDes] = true
				refs = append(refs, p.RefDes)
			}
		}
		sort.Strings(refs)
		s.Anomalies = append(s.Anomalies, Anomaly{Kind: "pin_net_conflict", Count: len(pnc), RefDes: refs})
	}
	// A duplicated net name counts its nets, as check's duplicate-net-name reports them, and names
	// none of them. A viewer keys a net by its name, so a design that shows this lights two nets as
	// one (agni issue 144).
	dup := 0
	for _, n := range m.Nets() {
		if n.GetName() != "" && !check.IsToolNetName(n.GetName()) && m.NetNameCount(n.GetName()) > 1 {
			dup++
		}
	}
	if dup > 0 {
		s.Anomalies = append(s.Anomalies, Anomaly{Kind: "duplicate_net_name", Count: dup})
	}
	if b := m.UnmodeledBuses(); len(b) > 0 {
		s.Anomalies = append(s.Anomalies, Anomaly{Kind: "unmodeled_bus", Count: len(b)})
	}
	sort.Strings(s.DatasheetGaps)
	return s
}

func attr(c *ir.Component, keys ...string) string {
	for _, k := range keys {
		if v := c.GetAttributes()[k]; v != "" {
			return v
		}
	}
	return ""
}

func collisionRefDes(m check.Model) []string {
	var out []string
	for _, c := range m.RefDesCollisions() {
		out = append(out, c.GetRefDes())
	}
	sort.Strings(out)
	return out
}

// Markdown renders the Skeleton as the intake.md sections. It can only print what the Skeleton
// holds, and it holds no net name. full selects the parts view. false, the default, prints the BOM
// by distinct type, and true prints the per-component AVL.
func Markdown(s *Skeleton, full bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Aggregates\n- Components: %d | Sections: %d | Nets: %d\n\n", s.Components, s.Sections, s.Nets)

	fmt.Fprintf(&b, "## Class summary (query-derived)\n| Class | Ref count |\n|-------|-----------|\n")
	type cc struct {
		name string
		n    int
	}
	var cs []cc
	for k, v := range s.ClassCount {
		cs = append(cs, cc{k, v})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].n != cs[j].n {
			return cs[i].n > cs[j].n
		}
		return cs[i].name < cs[j].name
	})
	for _, c := range cs {
		fmt.Fprintf(&b, "| %s | %d |\n", c.name, c.n)
	}
	fmt.Fprintf(&b, "| unclassified | %d |\n\n", s.Unclassified)

	fmt.Fprintf(&b, "## Rails (nominal only; net names withheld)\n")
	for _, v := range s.RailNominals {
		fmt.Fprintf(&b, "- %gV\n", v)
	}
	b.WriteString("\n")

	if len(s.Anomalies) > 0 {
		fmt.Fprintf(&b, "## Anomalies\n")
		for _, a := range s.Anomalies {
			fmt.Fprintf(&b, "- %s: %d", a.Kind, a.Count)
			if len(a.RefDes) > 0 {
				fmt.Fprintf(&b, " (%s)", strings.Join(a.RefDes, ", "))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Printed whenever a corpus was attached, so an EMPTY queue is distinguishable from a run that
	// forgot the corpus (agni issue 474).
	if s.HasParams {
		fmt.Fprintf(&b, "## Datasheet gaps (MPN on board, no seeded spec)\n")
		if len(s.DatasheetGaps) == 0 {
			b.WriteString("- none: every MPN on this board has a seeded spec\n")
		}
		for _, mpn := range s.DatasheetGaps {
			fmt.Fprintf(&b, "- %s\n", mpn)
		}
		b.WriteString("\n")
	}

	if full {
		fmt.Fprintf(&b, "## Parts (AVL / BOM view, per-component)\n| Ref | MPN | Manufacturer | Value | Class |\n|-----|-----|--------------|-------|-------|\n")
		for _, p := range s.Parts {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", p.RefDes, p.MPN, p.Manufacturer, p.Value, p.Class)
		}
	} else {
		fmt.Fprintf(&b, "## Parts (BOM by distinct type; --parts full for the per-component AVL)\n| Count | MPN | Manufacturer | Value | Class |\n|-------|-----|--------------|-------|-------|\n")
		for _, t := range s.PartTypes {
			fmt.Fprintf(&b, "| %d | %s | %s | %s | %s |\n", t.Count, t.MPN, t.Manufacturer, t.Value, t.Class)
		}
	}
	return b.String()
}
