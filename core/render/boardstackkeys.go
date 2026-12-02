package render

import (
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A board's stack splits as its layers do (agni issue 2051). BoardStack of the board as read gives
// the stack's rows, drill spans, outline and part bodies, the stack's board data. Two fields come
// from the schematic. A body's class and colour come from the design (WithPartClasses), and a drill's net
// takes the schematic's name where the board names it differently (RenameBoardNets). Renaming moves
// no hole and no body, so StackKeys rewrites those two fields for a schematic, and JoinStack puts them
// back, giving the stack BoardStack draws for the joined board.

// StackKeys is what a schematic adds to view, the stack of a board as read. It holds each body's
// class and colour, from the part classes in opts, and each drill span's nets as renames maps them.
// A span keeps no nets of its own when renames changes none of them. It returns nil for a nil view.
func StackKeys(view *geom.BoardStackView, renames map[string]string, opts ...Option) *geom.BoardStackKeys {
	if view == nil {
		return nil
	}
	style := resolveStyle(opts)
	out := &geom.BoardStackKeys{}
	for _, body := range view.GetBodies() {
		class, color := partClassColor(style, body.GetRefDes())
		out.Bodies = append(out.Bodies, &geom.BoardBodyKey{PartClass: class, Color: color})
	}
	for _, sp := range view.GetDrills() {
		nets := &geom.BoardDrillNets{}
		renamed := false
		for _, n := range sp.GetNet() {
			if to, ok := renames[n]; ok && to != n {
				renamed = true
				n = to
			}
			nets.Net = append(nets.Net, n)
		}
		if !renamed {
			nets.Net = nil
		}
		out.Drills = append(out.Drills, nets)
	}
	return out
}

// JoinStack is view with keys put back: each body's class and colour, and each drill span's nets
// where keys renames them. It shares view's bytes, so it costs no copy, and view is not changed. A
// nil keys leaves view as it is.
func JoinStack(view *geom.BoardStackView, keys *geom.BoardStackKeys) *geom.BoardStackView {
	if view == nil || keys == nil {
		return view
	}
	out := shallowCopy(view)
	if len(view.GetBodies()) > 0 {
		out.Bodies = make([]*geom.BoardPartBody, len(view.GetBodies()))
		for i, body := range view.GetBodies() {
			if i >= len(keys.GetBodies()) {
				out.Bodies[i] = body
				continue
			}
			joined := shallowCopy(body)
			joined.PartClass, joined.Color = keys.GetBodies()[i].GetPartClass(), keys.GetBodies()[i].GetColor()
			out.Bodies[i] = joined
		}
	}
	if len(view.GetDrills()) > 0 {
		out.Drills = make([]*geom.BoardDrillSpan, len(view.GetDrills()))
		for i, sp := range view.GetDrills() {
			if i >= len(keys.GetDrills()) || len(keys.GetDrills()[i].GetNet()) == 0 {
				out.Drills[i] = sp
				continue
			}
			joined := shallowCopy(sp)
			joined.Net = keys.GetDrills()[i].GetNet()
			out.Drills[i] = joined
		}
	}
	return out
}

// shallowCopy is a new m holding m's fields. A message or list field shares m's, so the caller sets a
// field on the copy rather than changing one in place.
func shallowCopy[M proto.Message](m M) M {
	src := m.ProtoReflect()
	dst := src.New()
	src.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		dst.Set(fd, v)
		return true
	})
	return dst.Interface().(M)
}
