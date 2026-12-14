// Package leangeom_test checks agni's generated lean geom structs against protoc-gen-go's (agni
// issue 2314). It holds tests only: the structs live in gen/go/agni/v1/geom/lean, which make proto
// regenerates and cleans.
package leangeom_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	corev1 "github.com/panyam/protokit/protos/gen/protokit/core/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/panyam/agni/gen/go/agni/v1/geom"
	geomlean "github.com/panyam/agni/gen/go/agni/v1/geom/lean"
	leanpb "github.com/panyam/agni/gen/go/agni/v1/geom/leanpb"
	"github.com/panyam/agni/readers/ipc2581"
	"github.com/panyam/agni/readers/kicad"
)

var deterministic = proto.MarshalOptions{Deterministic: true}

// boards are the board fixtures in the tree, from both readers that cover every geom board shape the
// renderer tests draw.
func boards(t *testing.T) map[string]*geom.BoardGeometry {
	t.Helper()
	out := map[string]*geom.BoardGeometry{}
	for _, glob := range []string{
		"../../examples/common/boards/*", "../../core/render/testdata/*.kicad_pcb",
		"../../core/render/testdata/*.ipc2581.xml", "../../readers/kicad/testdata/*.kicad_pcb",
	} {
		paths, _ := filepath.Glob(glob)
		for _, p := range paths {
			f, err := os.Open(p)
			if err != nil {
				t.Fatal(err)
			}
			var b *geom.BoardGeometry
			switch filepath.Ext(p) {
			case ".kicad_pcb":
				b, err = kicad.ReadBoardGeometry(f, filepath.Base(p))
			case ".xml":
				b, err = ipc2581.ReadBoardGeometry(f, filepath.Base(p))
			default:
				f.Close()
				continue
			}
			f.Close()
			if err != nil {
				t.Fatalf("%s: %v", p, err)
			}
			out[p] = b
		}
	}
	if len(out) < 10 {
		t.Fatalf("found %d boards, want at least 10", len(out))
	}
	return out
}

func schematics(t *testing.T) map[string]*geom.SchematicGeometry {
	t.Helper()
	out := map[string]*geom.SchematicGeometry{}
	paths, _ := filepath.Glob("../../readers/kicad/testdata/*.kicad_sch")
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		s, err := kicad.ReadSchematicGeometry(f, filepath.Base(p))
		f.Close()
		if err != nil {
			continue // a fixture of a malformed file, which the reader's own tests cover
		}
		out[p] = s
	}
	if len(out) < 10 {
		t.Fatalf("found %d schematics, want at least 10", len(out))
	}
	return out
}

// clearZeroValues clears each set field that lean holds by value and whose message is empty, after
// clearing those inside it. Lean holds such a field as its zero value and writes nothing for it, so
// protobuf reads lean's bytes with the field unset. That is the one difference lean makes, and the
// nullable fields keep it where unset means something else.
func clearZeroValues(m protoreflect.Message) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if fd.Message() == nil {
			return true
		}
		switch {
		case fd.IsList():
			for i := 0; i < v.List().Len(); i++ {
				clearZeroValues(v.List().Get(i).Message())
			}
		case fd.IsMap():
			if fd.MapValue().Message() != nil {
				v.Map().Range(func(_ protoreflect.MapKey, mv protoreflect.Value) bool {
					clearZeroValues(mv.Message())
					return true
				})
			}
		default:
			clearZeroValues(v.Message())
			if heldByValue(fd) && proto.Size(v.Message().Interface()) == 0 {
				m.Clear(fd)
			}
		}
		return true
	})
}

func heldByValue(fd protoreflect.FieldDescriptor) bool {
	if fo, ok := proto.GetExtension(fd.Options(), corev1.E_Field).(*corev1.FieldOptions); ok && fo.GetNullable() {
		return false
	}
	mo, _ := proto.GetExtension(fd.Message().Options(), corev1.E_Message).(*corev1.MessageOptions)
	return mo.GetValue()
}

// withoutZeroValues decodes in as a message of want's type and clears its empty value fields. It
// decodes rather than clones, since proto.Clone drops a -0 that a double field holds, and readers
// write -0 for some rotations.
func withoutZeroValues(t *testing.T, in []byte, want proto.Message) proto.Message {
	t.Helper()
	m := want.ProtoReflect().New().Interface()
	if err := proto.Unmarshal(in, m); err != nil {
		t.Fatal(err)
	}
	clearZeroValues(m.ProtoReflect())
	return m
}

type leanMessage interface {
	Marshal() ([]byte, error)
	Unmarshal([]byte) error
}

// roundTrip decodes want's bytes into l and encodes l again. protobuf must read the result back as
// want with its empty value fields cleared, and when want had none, the bytes must match.
func roundTrip(t *testing.T, name string, want proto.Message, l leanMessage) {
	t.Helper()
	in, err := deterministic.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Unmarshal(in); err != nil {
		t.Fatalf("%s: lean Unmarshal: %v", name, err)
	}
	out, err := l.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	expect := withoutZeroValues(t, in, want)
	got := want.ProtoReflect().New().Interface()
	if err := proto.Unmarshal(out, got); err != nil {
		t.Fatalf("%s: protobuf can't read lean's bytes: %v", name, err)
	}
	if !proto.Equal(got, expect) {
		t.Errorf("%s: protobuf reads lean's bytes as a different message", name)
	}
	if same, _ := deterministic.Marshal(expect); bytes.Equal(same, in) && !bytes.Equal(in, out) {
		t.Errorf("%s: lean's bytes differ from protobuf's (%d against %d bytes)", name, len(out), len(in))
	}
}

func TestBoardsRoundTripThroughLean(t *testing.T) {
	for name, b := range boards(t) {
		roundTrip(t, name, b, &geomlean.BoardGeometry{})
	}
}

func TestSchematicsRoundTripThroughLean(t *testing.T) {
	for name, s := range schematics(t) {
		roundTrip(t, name, s, &geomlean.SchematicGeometry{})
	}
}

func TestLeanpbConvertsBoardsBothWays(t *testing.T) {
	for name, b := range boards(t) {
		in, _ := deterministic.Marshal(b)
		back := leanpb.BoardGeometryFromLean(leanpb.BoardGeometryToLean(b))
		if !proto.Equal(back, withoutZeroValues(t, in, b)) {
			t.Errorf("%s: converting to lean and back changed the board", name)
		}
	}
}

// Unset and (0,0) mean different things for these fields, so lean keeps them as pointers.
func TestNullablePointsKeepUnsetApartFromTheOrigin(t *testing.T) {
	origin := &geom.Point{}
	for _, tc := range []struct {
		name string
		msg  proto.Message
		lean leanMessage
		get  func(leanMessage) *geomlean.Point
	}{
		{"a straight track", &geom.TrackSegment{B: &geom.Point{X: 5}}, &geomlean.TrackSegment{},
			func(l leanMessage) *geomlean.Point { return l.(*geomlean.TrackSegment).Mid }},
		{"an arc through the origin", &geom.TrackSegment{B: &geom.Point{X: 5}, Mid: origin}, &geomlean.TrackSegment{},
			func(l leanMessage) *geomlean.Point { return l.(*geomlean.TrackSegment).Mid }},
		{"a hidden pin label", &geom.PinPoint{PortRef: "1"}, &geomlean.PinPoint{},
			func(l leanMessage) *geomlean.Point { return l.(*geomlean.PinPoint).LabelOrigin }},
		{"a pin label at the origin", &geom.PinPoint{PortRef: "1", LabelOrigin: origin}, &geomlean.PinPoint{},
			func(l leanMessage) *geomlean.Point { return l.(*geomlean.PinPoint).LabelOrigin }},
		{"a pin number placed with the name", &geom.PinPoint{PortRef: "1"}, &geomlean.PinPoint{},
			func(l leanMessage) *geomlean.Point { return l.(*geomlean.PinPoint).NumberOrigin }},
		{"a pin number at the origin", &geom.PinPoint{PortRef: "1", NumberOrigin: origin}, &geomlean.PinPoint{},
			func(l leanMessage) *geomlean.Point { return l.(*geomlean.PinPoint).NumberOrigin }},
	} {
		in, _ := deterministic.Marshal(tc.msg)
		if err := tc.lean.Unmarshal(in); err != nil {
			t.Fatal(err)
		}
		out, _ := tc.lean.Marshal()
		if !bytes.Equal(in, out) {
			t.Errorf("%s: lean wrote %x, protobuf %x", tc.name, out, in)
		}
		wantSet := bytes.Contains([]byte(tc.name), []byte("origin"))
		if got := tc.get(tc.lean); (got != nil) != wantSet {
			t.Errorf("%s: lean's field is set = %v, want %v", tc.name, got != nil, wantSet)
		}
	}
}

// A pad at the board origin is the case lean changes on the wire: lean holds At as {0,0}, and
// protobuf reads lean's bytes with At unset. Code that moves to lean reads At without a nil check.
func TestAPadAtTheOriginIsTheZeroPoint(t *testing.T) {
	in, _ := deterministic.Marshal(&geom.Pad{Number: "1", At: &geom.Point{}})
	var l geomlean.Pad
	if err := l.Unmarshal(in); err != nil {
		t.Fatal(err)
	}
	if l.At != (geomlean.Point{}) {
		t.Errorf("At = %+v, want the zero point", l.At)
	}
	out, _ := l.Marshal()
	var back geom.Pad
	if err := proto.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	if back.At != nil {
		t.Errorf("protobuf reads lean's At as %v, want unset", back.At)
	}
}
