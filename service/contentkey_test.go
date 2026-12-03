package service

import (
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"google.golang.org/protobuf/proto"
)

// TestContentKeyChangesWithThePackedVersion holds a board's content key to packedBoardVersion. A
// browser keeps GetBoardFeatures under that key for a year, so a version bump must name a new key even
// when the packed layers are byte for byte the same (agni issue 2105).
func TestContentKeyChangesWithThePackedVersion(t *testing.T) {
	sheet := &geom.PackedSheet{}
	key := func() string {
		k, err := contentKey(func(add func(proto.Message) error) error { return add(sheet) })
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	before := key()
	if again := key(); again != before {
		t.Fatalf("the same content named two keys, %s and %s", before, again)
	}
	saved := packedBoardVersion
	packedBoardVersion = saved + "-next"
	defer func() { packedBoardVersion = saved }()
	if after := key(); after == before {
		t.Errorf("a new packedBoardVersion kept the key %s", before)
	}
}
