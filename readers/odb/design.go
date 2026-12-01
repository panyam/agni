package odb

import (
	"io/fs"
	"sort"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
	"github.com/panyam/agni/internal/refdes"
)

// Read parses the ODB++ job rooted at fsys into an ir.Design.
//
// Fidelity: lossy-bounded. We extract the netlist, the packages as footprints, every component
// property, and the board layer stack. The netlist is each placed component, with each pin's net
// taken from its toeprint record. Copper geometry goes to the board sidecar (ReadBoardGeometry,
// C7/C8). A net is built from the pins on it, as the KiCad board reader builds one. So a net with no
// pin on it is dropped, and a pin on the `$NONE$` net is unconnected. sourceFile is provenance only.
func Read(fsys fs.FS, sourceFile string) (*ir.Design, error) {
	p, err := parseJob(fsys)
	if err != nil {
		return nil, err
	}
	return p.toDesign(sourceFile), nil
}

func (p *parsedJob) toDesign(src string) *ir.Design {
	prov := func() *ir.Provenance { return &ir.Provenance{SourceFile: src} }
	d := &ir.Design{
		IrVersion:    "0",
		SourceFormat: "odb++",
		Name:         p.jobName(src),
		Attributes:   map[string]string{},
		Prov:         prov(),
	}
	putAttr(d.Attributes, "odb_step", p.step)
	putAttr(d.Attributes, "odb_source", p.info["ODB_SOURCE"])
	putAttr(d.Attributes, "odb_save_app", p.info["SAVE_APP"])
	if v := p.info["ODB_VERSION_MAJOR"]; v != "" {
		d.Attributes["odb_version"] = v + "." + p.info["ODB_VERSION_MINOR"]
	}

	for _, pkg := range p.eda.pkgs {
		d.Footprints = append(d.Footprints, &ir.Footprint{Name: pkg.name, Prov: prov()})
	}
	// Each package is also the part type of the components placed from it, with the package's pins
	// as the part's pins. So a part whose package has no electrical pin, such as a fiducial or a
	// label, reads as a part with no pins, not as a part whose pins are unknown (agni issue 1437).
	lib := &ir.PartLibrary{Name: partLibrary, Prov: prov()}
	typed := map[int]bool{}

	byNet := map[int]*ir.Net{}
	seen := map[*ir.Net]map[string]bool{}
	var order []int
	counts := map[string]int{}
	var refs []string
	for _, c := range p.allComponents() {
		if skipRefDes(c.ref) {
			continue
		}
		if counts[c.ref] == 0 {
			refs = append(refs, c.ref)
		}
		counts[c.ref]++
		pkgName := ""
		if c.pkg >= 0 && c.pkg < len(p.eda.pkgs) {
			pkgName = p.eda.pkgs[c.pkg].name
		}
		comp := &ir.Component{RefDes: c.ref, FootprintRef: pkgName, Attributes: map[string]string{}, Prov: prov()}
		props := map[string]string{}
		putAttr(comp.Attributes, "part", c.part)
		putAttr(comp.Attributes, "side", sideWord(c.back))
		for _, pr := range c.props {
			key := pr[0]
			// Checks, the BOM and diff read the Value key. So a producer's spelling of it, KiCad's
			// Value or a Valor-lineage VALUE, is folded onto that one key.
			if strings.EqualFold(key, "value") {
				key = "Value"
			}
			putAttr(comp.Attributes, key, pr[1])
			putAttr(props, key, pr[1])
		}
		sec := &ir.ComponentSection{Index: 0, PartRef: pkgName, Attributes: props, Prov: prov()}
		if pkgName != "" {
			sec.LibraryRef = partLibrary
			if !typed[c.pkg] {
				typed[c.pkg] = true
				lib.Parts = append(lib.Parts, packagePart(p.eda.pkgs[c.pkg], prov))
			}
		}
		comp.Sections = []*ir.ComponentSection{sec}
		d.Components = append(d.Components, comp)

		for _, t := range c.pins {
			if p.eda.netName(t.net) == "" {
				continue
			}
			net := byNet[t.net]
			if net == nil {
				net = &ir.Net{Name: p.eda.netName(t.net), Prov: prov()}
				byNet[t.net] = net
				seen[net] = map[string]bool{}
				order = append(order, t.net)
			}
			key := c.ref + "." + t.name
			if seen[net][key] {
				continue
			}
			seen[net][key] = true
			net.Connections = append(net.Connections, &ir.Connection{ComponentRef: c.ref, PinRef: t.name, Prov: prov()})
		}
	}
	sort.Ints(order)
	planes, pours := p.planeNets()
	for _, i := range order {
		switch {
		case planes[i]:
			byNet[i].Attributes = map[string]string{netgraph.AttrPlaneNet: "true"}
		case pours[i]:
			byNet[i].Attributes = map[string]string{netgraph.AttrPourNet: "true"}
		}
		d.Nets = append(d.Nets, byNet[i])
	}
	if len(lib.Parts) > 0 {
		d.Libraries = []*ir.PartLibrary{lib}
	}

	// A repeated designator is two placements claiming one name. The list is declared even when
	// empty, so `duplicate-ref-des` knows this reader looked (agni issue 309).
	diag := &ir.InputDiagnostics{Supplied: []string{"ref_des_collisions"}}
	for _, ref := range refs {
		if counts[ref] < 2 {
			continue
		}
		col := &ir.RefDesCollision{RefDes: ref}
		for i := 0; i < counts[ref]; i++ {
			col.Instances = append(col.Instances, prov())
		}
		diag.RefDesCollisions = append(diag.RefDesCollisions, col)
	}
	d.InputDiagnostics = diag

	idx := int32(0)
	for _, l := range p.matrix.layers {
		if l.context != "BOARD" || l.typ == "COMPONENT" {
			continue
		}
		layer := &ir.Layer{Name: l.name, Index: idx, Function: layerFunction(l.typ), Attributes: map[string]string{}, Prov: prov()}
		idx++
		putAttr(layer.Attributes, "layer_function_raw", l.typ)
		putAttr(layer.Attributes, "polarity", l.polarity)
		d.Layers = append(d.Layers, layer)
	}
	return d
}

// planeNets reports, by eda/data net number, each net whose plane subnet (PLN) owns copper on a
// POWER_GROUND layer of the matrix. The role pass reads such a net as a power net the board states
// (agni issue 1991). A via's pad also sits on every plane layer it crosses, under the via's own net,
// so a net's tracks and vias mark nothing. pours reports each net whose plane subnet owns copper on
// any other layer, such as a pour on a signal layer or a MIXED one. The role pass reads a pour as a
// power mark only on a net named as a supply (agni issue 1996).
func (p *parsedJob) planeNets() (planes, pours map[int]bool) {
	plane := map[string]bool{}
	for _, l := range p.matrix.layers {
		if l.context == "BOARD" && l.typ == "POWER_GROUND" {
			plane[strings.ToLower(l.name)] = true
		}
	}
	planes, pours = map[int]bool{}, map[int]bool{}
	for i, n := range p.eda.nets {
		for _, sn := range n.subnets {
			if sn.typ != "PLN" {
				continue
			}
			for _, f := range sn.fids {
				if f.typ != 'C' || f.layer < 0 || f.layer >= len(p.eda.layers) {
					continue
				}
				if plane[strings.ToLower(p.eda.layers[f.layer])] {
					planes[i] = true
				} else {
					pours[i] = true
				}
			}
		}
	}
	return planes, pours
}

// partLibrary names the library that holds a job's package part types.
const partLibrary = "odb++"

// packagePart is the part type of a package, with one pin per electrical pin, named as a toeprint
// names it. A pin the producer marks mechanical is left out.
func packagePart(pkg edaPkg, prov func() *ir.Provenance) *ir.PartType {
	pt := &ir.PartType{Name: pkg.name, Prov: prov()}
	seen := map[string]bool{}
	for _, pin := range pkg.pins {
		if pin.mech || pin.name == "" || seen[pin.name] {
			continue
		}
		seen[pin.name] = true
		pt.Pins = append(pt.Pins, &ir.Pin{Designator: pin.name, Prov: prov()})
	}
	return pt
}

// skipRefDes reports whether a designator is absent, or is a placeholder the source has not
// annotated ("REF**", "C?1845"). The netlist and the board join on ref_des, so both skip through it.
func skipRefDes(ref string) bool { return ref == "" || refdes.IsPlaceholder(ref) }

func sideWord(back bool) string {
	if back {
		return "bottom"
	}
	return "top"
}

// layerFunction normalizes a matrix layer TYPE onto ir.LayerFunction. The source word is kept
// beside it in layer_function_raw.
func layerFunction(typ string) ir.LayerFunction {
	switch typ {
	case "SIGNAL", "MIXED":
		return ir.LayerFunction_LAYER_FUNCTION_SIGNAL
	case "POWER_GROUND":
		return ir.LayerFunction_LAYER_FUNCTION_PLANE
	case "DIELECTRIC":
		return ir.LayerFunction_LAYER_FUNCTION_DIELECTRIC
	case "SOLDER_MASK":
		return ir.LayerFunction_LAYER_FUNCTION_SOLDER_MASK
	case "SILK_SCREEN":
		return ir.LayerFunction_LAYER_FUNCTION_SILKSCREEN
	case "SOLDER_PASTE":
		return ir.LayerFunction_LAYER_FUNCTION_PASTE
	}
	return ir.LayerFunction_LAYER_FUNCTION_UNSPECIFIED
}

// putAttr sets m[k]=v only when v is non-empty.
func putAttr(m map[string]string, k, v string) {
	if v != "" {
		m[k] = v
	}
}
