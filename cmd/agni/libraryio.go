package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/projects"
)

// libraryIOCmds are `agni libraries export` and `agni libraries import` (agni issue 2638). The server
// keeps a library, and yaml is how one comes in from a repo or goes out to one.
func libraryIOCmds(remote func(cmd *cobra.Command) (*remoteServer, error)) []*cobra.Command {
	export := &cobra.Command{
		Use:   "export <id> <folder>",
		Short: "Write a library as a project.yaml in a folder",
		Long: `export writes the library's project.yaml into the folder, making the folder when it is missing:
its BOM mapping, naming lexicon, symbol and library folders and approved parts. It leaves the
library's own files on the server, and says how many it left.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := remote(cmd)
			if err != nil {
				return err
			}
			name := librariesKindCLI.name(args[0])
			libs := webapiconnect.NewLibraryServiceClient(r.http, r.url)
			lib, err := libs.GetLibrary(cmd.Context(), &webapi.GetLibraryRequest{Name: name})
			if err != nil {
				return err
			}
			rendered, err := libs.RenderLibrary(cmd.Context(), &webapi.RenderLibraryRequest{Name: name})
			if err != nil {
				return err
			}
			if err := os.MkdirAll(args[1], 0o750); err != nil {
				return err
			}
			path := filepath.Join(args[1], projects.ProjectDescriptor)
			if err := os.WriteFile(path, rendered.GetContent(), 0o600); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), path)
			if n := len(lib.GetFiles()); n > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "note: %s keeps %d files of its own, and export left them on the server\n", name, n)
			}
			return nil
		},
	}

	var draftID string
	var commit bool
	imp := &cobra.Command{
		Use:   "import <id> <project.yaml or its folder>",
		Short: "Stage a project.yaml's library sections as a draft of a library",
		Long: `import reads a project.yaml and writes its BOM mapping, keys, assignments and approved parts into a
draft of the library, so the library ends up as the yaml says once the draft commits. It updates each entry the
yaml names, adds the ones the library lacks, and removes the ones the yaml leaves out. An existing
assignment keeps its place, and a new one goes at the end. The library is created, empty, when the
server lacks it. Try the draft with the viewer's Pack panel or TryPackDraft, and commit it there, or
pass --commit.

Symbol and library folders have no section service yet (agni issue 2644). A yaml whose symbols or
lib differ from the library's is refused; agni libraries push replaces a library whole.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := remote(cmd)
			if err != nil {
				return err
			}
			p, err := readLocalProject(args[1])
			if err != nil {
				return err
			}
			id := orDefault(draftID, "import-"+strconv.FormatInt(time.Now().UnixMilli(), 36))
			res, err := importLibrary(cmd.Context(), r, librariesKindCLI.name(args[0]), p, id, commit)
			if err != nil {
				return fmt.Errorf("%s: %w", p.descriptor, err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), res)
			return nil
		},
	}
	imp.Flags().StringVar(&draftID, "draft", "", "the draft's id; import-<time> when empty")
	imp.Flags().BoolVar(&commit, "commit", false, "commit the draft, making it the library's next version")
	return []*cobra.Command{export, imp}
}

// importLibrary writes p's BOM mapping, keys and assignments into draft id of the library name, and
// commits it when commit is set. It returns the draft's name, or the committed hash.
func importLibrary(ctx context.Context, r *remoteServer, name string, p localProject, id string, commit bool) (string, error) {
	libs := webapiconnect.NewLibraryServiceClient(r.http, r.url)
	lib, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: name})
	if connect.CodeOf(err) == connect.CodeNotFound {
		lib, err = libs.CreateLibrary(ctx, &webapi.CreateLibraryRequest{LibraryId: strings.TrimPrefix(name, librariesKindCLI.prefix), Library: &webapi.Library{Title: p.title}})
	}
	if err != nil {
		return "", err
	}
	want := p.record.GetConfig()
	have := lib.GetConfig()
	for _, s := range []struct {
		key        string
		same       bool
		ticketWait string
	}{
		{"symbols", slices.Equal(want.GetSymbolPathUris(), have.GetSymbolPathUris()), "2644"},
		{"lib", slices.Equal(want.GetLibraryUris(), have.GetLibraryUris()), "2644"},
	} {
		if !s.same {
			return "", fmt.Errorf("its %s differs from %s's, and no section service edits %s yet (agni issue %s); agni libraries push replaces a library whole", s.key, name, s.key, s.ticketWait)
		}
	}
	draft := name + "/drafts/" + id
	lex := want.GetConventions().GetLexicon()

	keys := webapiconnect.NewLibraryKeyServiceClient(r.http, r.url)
	var keyReqs []*webapi.UpdateLibraryKeyRequest
	for _, k := range slices.Sorted(maps.Keys(lex.GetKeys())) {
		keyReqs = append(keyReqs, &webapi.UpdateLibraryKeyRequest{Key: &webapi.LibraryKey{Name: name + "/keys/" + k, Spec: lex.GetKeys()[k]}, AllowMissing: true})
	}
	if _, err := keys.BatchUpdateLibraryKeys(ctx, &webapi.BatchUpdateLibraryKeysRequest{Parent: name, Draft: draft, Requests: keyReqs}); err != nil {
		return "", err
	}
	assigns := webapiconnect.NewLibraryAssignmentServiceClient(r.http, r.url)
	var assignReqs []*webapi.UpdateLibraryAssignmentRequest
	keep := map[string]bool{}
	for _, a := range lex.GetAssign() {
		keep[a.GetName()] = true
		assignReqs = append(assignReqs, &webapi.UpdateLibraryAssignmentRequest{Assignment: &webapi.LibraryAssignment{Name: name + "/assignments/" + a.GetName(), Assignment: a}, AllowMissing: true})
	}
	if _, err := assigns.BatchUpdateLibraryAssignments(ctx, &webapi.BatchUpdateLibraryAssignmentsRequest{Parent: name, Draft: draft, Requests: assignReqs}); err != nil {
		return "", err
	}
	for _, a := range have.GetLexicon().GetAssign() {
		if !keep[a.GetName()] {
			if _, err := assigns.DeleteLibraryAssignment(ctx, &webapi.DeleteLibraryAssignmentRequest{Name: name + "/assignments/" + a.GetName(), Draft: draft}); err != nil {
				return "", err
			}
		}
	}
	for k := range have.GetLexicon().GetKeys() {
		if _, ok := lex.GetKeys()[k]; !ok {
			if _, err := keys.DeleteLibraryKey(ctx, &webapi.DeleteLibraryKeyRequest{Name: name + "/keys/" + k, Draft: draft}); err != nil {
				return "", err
			}
		}
	}
	if !proto.Equal(want.GetBom(), have.GetBom()) {
		m := want.GetBom()
		if m == nil {
			m = &configpb.BomMapping{}
		}
		boms := webapiconnect.NewBomMappingServiceClient(r.http, r.url)
		if _, err := boms.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: &webapi.LibraryBomMapping{Name: name + "/bomMapping", Mapping: m}, Draft: draft}); err != nil {
			return "", err
		}
	}
	if err := importApprovedParts(ctx, r, name, draft, want.GetApprovedParts(), have.GetApprovedParts()); err != nil {
		return "", err
	}
	if !commit {
		return draft, nil
	}
	drafts := webapiconnect.NewPackDraftServiceClient(r.http, r.url)
	done, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: draft})
	if err != nil {
		return "", err
	}
	if done.GetRendered() != nil {
		return "", errors.New(name + " is linked, so the commit returned yaml for its source rather than changing it; commit that yaml to the source")
	}
	return name + "\t" + done.GetHash(), nil
}

// importApprovedParts makes the draft's approved parts want's: it removes the parts want leaves out,
// then writes each of want's in one batch (agni issue 2645). Removing first lets a part move to
// another id under the same part number.
func importApprovedParts(ctx context.Context, r *remoteServer, name, draft string, want, have []*ir.ApprovedPart) error {
	id := func(ap *ir.ApprovedPart) string {
		if ap.GetId() != "" {
			return ap.GetId()
		}
		return url.PathEscape(ap.GetPartNumber())
	}
	// A yaml part leaves out the id its part number gives, and the server's keeps it.
	withIDs := func(list []*ir.ApprovedPart) []*ir.ApprovedPart {
		out := make([]*ir.ApprovedPart, len(list))
		for i, ap := range list {
			out[i] = proto.Clone(ap).(*ir.ApprovedPart)
			out[i].Id = id(ap)
		}
		return out
	}
	if sameMessages(withIDs(want), withIDs(have)) {
		return nil
	}
	parts := webapiconnect.NewApprovedPartServiceClient(r.http, r.url)
	keep := map[string]bool{}
	var reqs []*webapi.UpdateApprovedPartRequest
	for _, ap := range want {
		keep[id(ap)] = true
		reqs = append(reqs, &webapi.UpdateApprovedPartRequest{ApprovedPart: &webapi.LibraryApprovedPart{Name: name + "/approvedParts/" + id(ap), Part: ap}, AllowMissing: true})
	}
	for _, ap := range have {
		if !keep[id(ap)] {
			if _, err := parts.DeleteApprovedPart(ctx, &webapi.DeleteApprovedPartRequest{Name: name + "/approvedParts/" + id(ap), Draft: draft}); err != nil {
				return err
			}
		}
	}
	if len(reqs) == 0 {
		return nil
	}
	_, err := parts.BatchUpdateApprovedParts(ctx, &webapi.BatchUpdateApprovedPartsRequest{Parent: name, Draft: draft, Requests: reqs})
	return err
}

func sameMessages[M proto.Message](a, b []M) bool {
	return slices.EqualFunc(a, b, func(x, y M) bool { return proto.Equal(x, y) })
}
