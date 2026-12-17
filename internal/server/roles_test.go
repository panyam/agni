package server

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	_ "github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// servedWrites are the rpcs named like writes that the serve role takes: each stores a check's
// answer and changes no design (agni issue 2331).
var servedWrites = []string{
	"/agni.v1.webapi.DesignService/CreateReport",
	"/agni.v1.webapi.DesignService/DeleteReport",
	"/agni.v1.webapi.ReviewService/CreateReview",
	"/agni.v1.webapi.ReviewService/DeleteReview",
	// A mark is a note about a design, kept apart from it, so it changes no design (agni issue 2397).
	"/agni.v1.webapi.MarkService/CreateMark",
	"/agni.v1.webapi.MarkService/UpdateMark",
	"/agni.v1.webapi.MarkService/DeleteMark",
	"/agni.v1.webapi.MarkService/BatchCreateMarks",
	"/agni.v1.webapi.MarkService/RenameMarkList",
	"/agni.v1.webapi.MarkService/DeleteMarkList",
}

// Every rpc whose name says it changes something is in WriteProcedures, which the serve role
// refuses and the chart routes to ingest, or in servedWrites. A new write rpc fails here until it
// picks one.
func TestEveryWriteRPCHasARole(t *testing.T) {
	writes := regexp.MustCompile(`^(Create|Update|Delete|BatchCreate|BatchUpdate|Rename|Import|Add|Link|Unlink|Sync|Write|Rotate|Upload|Freeze|Commit|Try|Prepare|Reset)`)
	seen := 0
	protoregistry.GlobalFiles.RangeFilesByPackage("agni.v1.webapi", func(f protoreflect.FileDescriptor) bool {
		for i := range f.Services().Len() {
			svc := f.Services().Get(i)
			for j := range svc.Methods().Len() {
				m := svc.Methods().Get(j)
				seen++
				path := fmt.Sprintf("/%s/%s", svc.FullName(), m.Name())
				if !writes.MatchString(string(m.Name())) {
					continue
				}
				if !slices.Contains(WriteProcedures, path) && !slices.Contains(servedWrites, path) {
					t.Errorf("%s reads as a write, and is in neither WriteProcedures nor servedWrites", path)
				}
			}
		}
		return true
	})
	if seen < 100 {
		t.Fatalf("read %d rpcs; want the webapi package's, over 100", seen)
	}
	for _, p := range append(slices.Clone(WriteProcedures), servedWrites...) {
		if !writes.MatchString(p[strings.LastIndex(p, "/")+1:]) {
			t.Errorf("%s doesn't read as a write", p)
		}
	}
}
