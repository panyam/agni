package edif

// backAnnotatedRefDes maps an instance id to its back-annotated designator (agni issue 1228). The
// design gives it as (viewMap (instanceBackAnnotate (instanceRef ID ...) (designator "R1001"))).
// An export can renumber parts after layout and write the new ref-des there. The page instance then
// keeps its old inline (designator "R4"), or has none at all. So both the netlist read and the
// schematic geometry read take the back-annotated designator. If only one of the two reads took it,
// a .eds's placements and its components would key differently.
//
// EDIF 2 0 0 puts a viewMap inside a cell, beside its views, and Xpedition writes it in the top cell
// that design names (agni issue 2555). So the viewMaps of design and of that cell are both read.
//
// Only a top-level instance is mapped. An instanceRef nesting another instanceRef names an instance
// inside a block, and neither read keys a placement by that path. An id annotated with two different
// designators maps to neither, since nothing in the file says which one is current.
func backAnnotatedRefDes(root *node) map[string]string {
	dn := findFirst(root, "design")
	if dn == nil {
		return nil
	}
	out := map[string]string{}
	conflicted := map[string]bool{}
	maps := dn.Children("viewMap")
	if top := topCell(root); top != nil {
		maps = append(maps, top.Children("viewMap")...)
	}
	for _, vm := range maps {
		for _, ba := range vm.Children("instanceBackAnnotate") {
			ref := ba.Child("instanceRef")
			if ref == nil || ref.Child("instanceRef") != nil {
				continue
			}
			id := parseName(ref.Arg(1)).ID
			des := stringDisplayText(ba.Child("designator"))
			if id == "" || des == "" || conflicted[id] {
				continue
			}
			if prev, ok := out[id]; ok && prev != des {
				delete(out, id)
				conflicted[id] = true
				continue
			}
			out[id] = des
		}
	}
	return out
}
