package render

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// TestStackJoinTwin writes, or with no -update checks, the twin web/src/boardstack.test.ts joins
// (agni issue 2051). It holds the Jetson cut's stack as read, its StackKeys with every net renamed
// and parts classed by ref-des, and the stack of the board joined with the same.
func TestStackJoinTwin(t *testing.T) {
	b := readSplitBoard(t, splitBoards[0])
	renames := map[string]string{}
	for _, nc := range b.GetNets() {
		if nc.GetNet() != "" {
			renames[nc.GetNet()] = "SCH_" + nc.GetNet()
		}
	}
	classes := WithPartClasses(func(ref string) []string {
		if strings.HasPrefix(ref, "R") {
			return []string{"resistor"}
		}
		return nil
	})
	read := BoardStack(b)
	files := map[string]proto.Message{
		"read.binpb":   read,
		"keys.binpb":   StackKeys(read, renames, classes),
		"joined.binpb": BoardStack(RenameBoardNets(b, renames), classes),
	}
	dir := filepath.Join("testdata", "stack_join_twin")
	for name, m := range files {
		want, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, name)
		if *update {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s is not what render writes; run `go test ./core/render -run TestStackJoinTwin -update`", path)
		}
	}
	if !proto.Equal(JoinStack(read, files["keys.binpb"].(*geom.BoardStackKeys)), files["joined.binpb"]) {
		t.Error("the twin's stack and keys joined differ from its joined stack")
	}
}
