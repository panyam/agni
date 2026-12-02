package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// Importer reads a GitHub repo for one import (agni issue 2036). mountset.Table is the server's.
type Importer interface {
	// ImportMount makes a mount over source at ref, read through a GitHub connection the caller
	// holds that reads source, and a function that removes it. Only the mount's reader can open it,
	// and it is gone once release runs. With no connection that reads source it returns an error
	// wrapping ErrNeedsConnection, and a ref the repo lacks is ErrNotFound.
	ImportMount(ctx context.Context, source, ref string) (m ImportedMount, release func(), err error)
}

// ImportedMount is the mount an Importer made for one import.
type ImportedMount struct {
	// Name is the mount's name.
	Name string
	// Commit is the commit SHA the ref named when the mount was made. The mount's files are those.
	Commit string
	// Reader is the subject whose connection reads the mount. It is the caller's own, or on a
	// server that signs no one in, the one owner every connection there shares.
	Reader string
}

// ErrNeedsConnection is why an import found no GitHub connection that reads its repo. It wraps
// ErrFailedPrecondition, so a transport that knows nothing of it still answers FAILED_PRECONDITION.
var ErrNeedsConnection = fmt.Errorf("%w: no GitHub connection of yours reads this repo", ErrFailedPrecondition)

// ErrGrantNoImport is ErrNeedsConnection for a caller an operator's grant lets read the repo
// (agni issue 2071). A grant opens the repo's mounts to them, but it holds no token, and an import
// reads the repo with the importer's own.
var ErrGrantNoImport = fmt.Errorf("%w, and an operator's grant to read it gives no import", ErrNeedsConnection)

// ConnectGitHubError says a request needs a GitHub connection the caller doesn't have, and where a
// browser makes one. A transport sends it as FAILED_PRECONDITION with a ConnectGitHub detail.
type ConnectGitHubError struct {
	// Source is the repo, "github://<owner>/<repo>".
	Source string
	// URL is where a browser connects GitHub, "" on a server with no GitHub App.
	URL string
	// Granted is true when an operator's grant lets the caller read Source, which still gives no
	// import.
	Granted bool
}

func (e *ConnectGitHubError) Error() string {
	if e.Granted {
		s := fmt.Sprintf("an operator's grant lets you read %s, but an import reads it through a GitHub connection of your own", e.Source)
		if e.URL == "" {
			return s + ", and this server has no GitHub App to connect one through; an operator adds one with agni connections add"
		}
		return s + "; connect GitHub at " + e.URL + " and import again"
	}
	if e.URL == "" {
		return fmt.Sprintf("no GitHub connection of yours reads %s, and this server has no GitHub App to connect one through; an operator adds one with agni connections add", e.Source)
	}
	return fmt.Sprintf("no GitHub connection of yours reads %s; connect GitHub at %s and import again", e.Source, e.URL)
}

func (e *ConnectGitHubError) Unwrap() error { return ErrNeedsConnection }

// Detail is the wire detail for e.
func (e *ConnectGitHubError) Detail() *webapi.ConnectGitHub {
	return &webapi.ConnectGitHub{Source: e.Source, Url: e.URL}
}

// WithImports lets the service import designs from GitHub through imp, and returns s (agni issue
// 2036). connectURL is where a browser connects GitHub on this server, "" when it has no GitHub App.
// Without it, ImportDesign answers FAILED_PRECONDITION.
func (s *DesignService) WithImports(imp Importer, connectURL string) *DesignService {
	s.importer, s.connectURL = imp, connectURL
	return s
}

// repoPattern is a GitHub owner and repo, as GitHub allows them.
var repoPattern = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

// ImportDesign copies one commit of a repo into a stored design.
func (s *DesignService) ImportDesign(ctx context.Context, req *webapi.ImportDesignRequest) (*webapi.ImportDesignResponse, error) {
	if s.importer == nil || s.proposer == nil {
		return nil, fmt.Errorf("%w: this server imports no designs from GitHub; start it with --store, --uploads and --connections-key", ErrFailedPrecondition)
	}
	repo := strings.TrimSuffix(strings.TrimPrefix(req.GetSource(), "github://"), ".git")
	if !repoPattern.MatchString(repo) {
		return nil, fmt.Errorf("%w: source %q: name a repo as <owner>/<repo> or github://<owner>/<repo>", ErrInvalidArgument, req.GetSource())
	}
	if !newIDPattern.MatchString(req.GetDesignId()) {
		return nil, fmt.Errorf("%w: design id %q must be lowercase letters, digits, '.', '_' or '-', starting with a letter or digit", ErrInvalidArgument, req.GetDesignId())
	}
	folder, err := cleanSourcePath(req.GetFolder())
	if err != nil {
		return nil, err
	}
	source := "github://" + repo
	m, release, err := s.importer.ImportMount(ctx, source, req.GetRef())
	if errors.Is(err, ErrNeedsConnection) {
		return nil, &ConnectGitHubError{Source: source, URL: s.connectURL, Granted: errors.Is(err, ErrGrantNoImport)}
	}
	if err != nil {
		return nil, err
	}
	defer release()
	imported := &webapi.ArtifactImport{
		Source: source, Ref: req.GetRef(), Commit: m.Commit,
		Importer: CallerFrom(ctx).Subject, ImportTime: timestamppb.New(s.clock()),
	}
	// A server that signs no one in has no caller, and the mount reads as the owner its connections
	// share, so a file the mount fetches on first read reaches GitHub with that owner's token.
	if CallerFrom(ctx).Subject == "" {
		ctx = WithCaller(ctx, Caller{Subject: m.Reader})
	}
	uri := "mount://" + m.Name
	if folder != "" {
		uri += "/" + folder
	}
	resp, err := s.addDesigns(ctx, &webapi.AddDesignsRequest{
		Uri:      uri,
		Designs:  []*webapi.DesignToAdd{{Folder: folder, Entry: req.GetEntry(), DesignId: req.GetDesignId()}},
		OnExists: webapi.OnExists_ON_EXISTS_UPDATE,
	}, addOptions{stamp: func(a *addedDesign) error { return stampImport(a, imported) }, refreshPacks: true})
	if err != nil {
		return nil, err
	}
	out := &webapi.ImportDesignResponse{Outcome: resp.GetResults()[0].GetOutcome()}
	name := StandaloneDesignName(req.GetDesignId())
	if out.Design, err = s.catalog.Design(ctx, name); err != nil {
		return nil, err
	}
	revs, err := s.ListDesignRevisions(ctx, &webapi.ListDesignRevisionsRequest{Parent: name})
	if err != nil {
		return nil, err
	}
	for _, rev := range revs.GetRevisions() {
		if rev.GetCurrent() {
			out.Revision = rev
		}
	}
	return out, nil
}

// stampImport pins each artifact a writes at the commit, and marks it imported, so the store keeps
// the commit as a revision and no read of it is guarded by the repo. A project the design.yaml
// extends is kept as a pack from the files it read, as an upload is, so it is open too. A re-import
// keeps it again, so the pack follows the commit.
func stampImport(a *addedDesign, imp *webapi.ArtifactImport) error {
	for i := range a.writes {
		src := a.writes[i].Source
		src.Ref, src.Version, src.Follow = imp.GetCommit(), imp.GetCommit(), false
		src.ReadHash = manifestHash(a.writes[i].Files)
		src.ReadTime = imp.GetImportTime()
		src.Imported = imp
	}
	return nil
}
