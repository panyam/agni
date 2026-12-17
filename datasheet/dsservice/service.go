// Package dsservice is the datasheet producer's service. It serves the extraction workbench's
// doc-IR, its shared PartSpec draft, the per-author annotation overlays and the folder tree the
// workbench browses. It is transport-neutral over injected ports, as the engine's service package
// is (C13). It lives in the datasheet module so the engine never imports it (C34, agni issue 744).
package dsservice

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/panyam/agni/datasheet/folder"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/candidate"
	candpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/candidate"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ErrConflict is the optimistic-concurrency failure. A SaveDraft gets it when its base_version no
// longer matches the on-disk version, because another writer saved first. A transport maps it to
// Connect Aborted, and the client treats that code as "refetch and retry", distinct from a bad
// request.
var ErrConflict = errors.New("version conflict")

// ErrExtractNotEnabled is returned when ExtractDocIR is called on a server started without a
// configured doc-IR producer (--pdf2doc). A transport maps it to FailedPrecondition (the operator
// must enable extraction), distinct from a bad request.
var ErrExtractNotEnabled = errors.New("doc-IR extraction not enabled")

// DocLoader materializes a datasheet's doc-IR. The URI names the source document (the PDF the
// browser renders), and the adapter resolves and parses the datasheet's sibling doc-IR. The
// os-backed adapter (agnids) owns the sibling-file convention. A datasheet with no derived doc-IR
// yet returns (nil, nil), a normal state that GetDocument reports as extracted=false. An unknown
// mount or a containment violation is returned already classified (service.ErrNotFound / service.ErrInvalidPath),
// and a present-but-unparseable doc-IR is any other error, classified as invalid.
type DocLoader interface {
	Document(ctx context.Context, uri mounts.URI) (*docpb.Document, error)
}

// StoredLoader is a DocLoader that also answers the pushed datasheet whose page parts hold uri's
// doc-IR, with the doc-IR's header and no pages, or nil when none does (agni issue 2577).
type StoredLoader interface {
	Stored(ctx context.Context, uri mounts.URI) (*dsapi.Datasheet, *docpb.Document, error)
}

// DatasheetLoader is a DocLoader that also reads a pushed datasheet's doc-IR by its id, the PDF's
// hex SHA-256, for a datasheet no folder mounts (agni issue 2595). DatasheetDocument answers nil for
// a datasheet with no doc-IR yet. DatasheetStored answers the datasheet and its doc-IR's header when
// its pages are read from parts, or nil when its doc-IR comes whole, as one the corpus derived does.
type DatasheetLoader interface {
	DatasheetDocument(ctx context.Context, id string) (*docpb.Document, error)
	DatasheetStored(ctx context.Context, id string) (*dsapi.Datasheet, *docpb.Document, error)
}

// DatasheetAnnotations is an AnnotationStore that also keeps a pushed datasheet's overlays by its
// id. They are the overlays a mounted copy of the same PDF reads, since both are keyed by the PDF's
// hash (agni issue 2595).
type DatasheetAnnotations interface {
	GetDatasheet(ctx context.Context, id string) ([]*dsapi.AnnotationSet, error)
	SaveDatasheet(ctx context.Context, id, author string, set *dsapi.AnnotationSet) error
}

// errNoPushedReads is a request naming a pushed datasheet on a server whose ports can't read one.
var errNoPushedReads = fmt.Errorf("%w: this server reads no pushed datasheets", ErrNoDatasheetStore)

// classifyLoad classifies a load's error as service.ClassifyLoadErr does, and keeps this package's own
// conditions, a server with no corpus or no datasheet store, for the transport to map.
func classifyLoad(err error) error {
	if errors.Is(err, ErrNoDatasheetStore) || errors.Is(err, ErrNoCorpus) {
		return err
	}
	return service.ClassifyLoadErr(err)
}

// target is the document a request names: a mounted PDF's uri, or a pushed datasheet's id.
type target struct {
	uri mounts.URI
	id  string
}

// targetOf reads a request's uri and datasheet, exactly one of which names the document.
func targetOf(uri, datasheet string) (target, error) {
	switch {
	case datasheet != "" && uri != "":
		return target{}, fmt.Errorf("%w: name the document by uri or by datasheet, not both", service.ErrInvalidArgument)
	case datasheet != "":
		id, err := datasheetID(datasheet)
		return target{id: id}, err
	}
	u, err := service.ParseArtifactURI(uri)
	return target{uri: u}, err
}

// document loads t's doc-IR.
func (s *DatasheetService) document(ctx context.Context, t target) (*docpb.Document, error) {
	if t.id == "" {
		return s.loader.Document(ctx, t.uri)
	}
	dl, ok := s.loader.(DatasheetLoader)
	if !ok {
		return nil, errNoPushedReads
	}
	return dl.DatasheetDocument(ctx, t.id)
}

// stored answers the pushed datasheet whose page parts hold t's doc-IR, with its header, or nil.
func (s *DatasheetService) stored(ctx context.Context, t target) (*dsapi.Datasheet, *docpb.Document, error) {
	if t.id != "" {
		dl, ok := s.loader.(DatasheetLoader)
		if !ok {
			return nil, nil, errNoPushedReads
		}
		return dl.DatasheetStored(ctx, t.id)
	}
	if sl, ok := s.loader.(StoredLoader); ok {
		return sl.Stored(ctx, t.uri)
	}
	return nil, nil, nil
}

// DraftStore keeps drafts and publishes them (agni issue 749). A draft is the editing copy of a
// PartSpec. DraftStore is the published corpus's store and holds both entity types. It holds drafts
// by MPN, and it holds the published specs and the index that the contract's PartSpecService reads.
// The os-backed adapter (agnids) keeps both in the --corpus directory.
//
// Get matches an MPN case-insensitively and returns (nil, false, nil) when there is no draft. A part
// number can have a draft per maker (agni issue 2503). maker picks one, and an empty maker picks the
// draft naming none, or the part number's only draft. Publish picks its draft the same way.
// ListByDocument returns the drafts citing a datasheet URI, ordered by MPN, or every draft for an
// empty URI. Save is
// compare-and-swap. baseVersion must equal the stored version, and an empty baseVersion asserts
// absence. Otherwise Save returns ErrConflict. On success it returns the new version. Publish
// validates the draft and makes it the current published spec. It returns a *PublishRefused when
// the draft is not fit to publish. PutListing replaces the corpus's listing with rows the service
// has already checked, and moves the corpus generation, which it returns.
type DraftStore interface {
	Get(ctx context.Context, mpn, maker string) (*dsapi.Draft, bool, error)
	ListByDocument(ctx context.Context, documentURI string) ([]*dsapi.Draft, error)
	Save(ctx context.Context, draft *dsapi.Draft, baseVersion string) (newVersion string, err error)
	Publish(ctx context.Context, mpn, maker string) (*Published, error)
	PutListing(ctx context.Context, rows []*parampb.Datasheet) (generation uint64, err error)
}

// Published is a successful publication.
type Published struct {
	Replaced   bool
	Generation uint64
}

// PublishRefused describes a draft that was not published. Either it does not validate, or another
// published file already seeds its MPN. It is an answer for the author, not a failure of the
// service, so PublishDraft reports it in its response rather than as an error.
type PublishRefused struct {
	Reason   string
	Problems []param.Problem
}

func (e *PublishRefused) Error() string { return e.Reason }

// DocExtractor runs the configured doc-IR producer (pdf2doc/docling) over a datasheet, writing the
// sibling doc-IR and returning it. The os-backed adapter (agnids) shells out to the configured
// command. Available reports whether a producer is configured, so the service can tell the client
// whether to offer extraction. Extract returns the produced Document, or an error (a producer run or
// parse failure, or a bad URI).
type DocExtractor interface {
	Available() bool
	Extract(ctx context.Context, uri mounts.URI) (*docpb.Document, error)
}

// AnnotationStore persists and loads a datasheet's per-author region-annotation overlays
// (WS13-011). The os-backed adapter (agnids) writes one file per author in the mount. Unlike
// DraftStore it has NO compare-and-swap, because each author owns their own file. Save overwrites
// just that author's overlay, and Get UNIONS every author's overlay for the datasheet.
// Get returns an empty slice (not an error) when nobody has annotated yet. author is a
// client-supplied coordination namespace, not an authenticated identity.
type AnnotationStore interface {
	Get(ctx context.Context, uri mounts.URI) ([]*dsapi.AnnotationSet, error)
	Save(ctx context.Context, uri mounts.URI, author string, set *dsapi.AnnotationSet) error
}

// DatasheetService serves a datasheet's doc-IR and its saved PartSpec to the extraction workbench
// (the /datasheets page, WS13-006) over injected ports (CONSTRAINTS C13). It is the document
// analogue of DesignViewService, plus the manual backend's read/write side for the shared PartSpec.
// It performs no file I/O and knows no transport. The workbench lists its folders through the
// engine's own WorkspaceService, which agnids serves beside this one (agni issue 1734). Per-user
// workbench UI state is kept in the client (localStorage), never here.
type DatasheetService struct {
	loader      DocLoader
	drafts      DraftStore
	extractor   DocExtractor
	annotations AnnotationStore
	sources     []candidate.Source
	deriver     Deriver
	// clock stamps a saved draft's update_time. Nil reads time.Now, and a test sets it.
	clock func() time.Time
}

func (s *DatasheetService) now() time.Time {
	if s.clock != nil {
		return s.clock()
	}
	return time.Now()
}

// NewDatasheetService returns a DatasheetService backed by the given doc-IR loader, draft store,
// doc-IR extractor and per-author annotation store. drafts may be nil, for a server started without
// a corpus; the draft rpcs then report ErrNoCorpus.
func NewDatasheetService(loader DocLoader, drafts DraftStore, extractor DocExtractor, annotations AnnotationStore) *DatasheetService {
	return &DatasheetService{loader: loader, drafts: drafts, extractor: extractor, annotations: annotations}
}

// WithCandidates sets the sources ProposeCandidates asks, in order. With none, it proposes nothing,
// and a person transcribes by hand as before (agni issue 261).
func (s *DatasheetService) WithCandidates(sources ...candidate.Source) *DatasheetService {
	s.sources = sources
	return s
}

// Deriver runs a corpus's recipes over a document's doc-IR for one part and returns the run's
// manifest. The error return is for a structural failure, such as a recipe that does not compile or a
// listing that cannot be read. What the run did not extract is a gap in the manifest, never an error.
type Deriver interface {
	Derivation(ctx context.Context, d *docpb.Document, mpn string) (*derivepb.RunManifest, error)
}

// WithDeriver sets the corpus GetDerivation runs, the one that derives values for a check. With none,
// GetDerivation answers derives=false (agni issue 1212).
func (s *DatasheetService) WithDeriver(d Deriver) *DatasheetService {
	s.deriver = d
	return s
}

// unnamedPart is the part a derivation runs for when neither the request nor the doc-IR names one.
// derive.Run keys what it emits on a part number, and the manifest is all GetDerivation returns.
const unnamedPart = "UNNAMED"

// GetDerivation runs the deriver over the datasheet's doc-IR for the request's part, else the part
// the doc-IR's title names. A datasheet with no doc-IR answers extracted=false, and a service with no
// deriver answers derives=false. A deriver that fails is an internal error.
func (s *DatasheetService) GetDerivation(ctx context.Context, req *dsapi.GetDerivationRequest) (*dsapi.GetDerivationResponse, error) {
	t, err := targetOf(req.GetUri(), req.GetDatasheet())
	if err != nil {
		return nil, err
	}
	d, err := s.document(ctx, t)
	if err != nil {
		return nil, classifyLoad(err)
	}
	if d == nil {
		return &dsapi.GetDerivationResponse{Derives: s.deriver != nil}, nil
	}
	if s.deriver == nil {
		return &dsapi.GetDerivationResponse{Extracted: true}, nil
	}
	mpn := strings.TrimSpace(req.GetMpn())
	if mpn == "" {
		mpn = strings.TrimSpace(d.GetTitle())
	}
	if mpn == "" {
		mpn = unnamedPart
	}
	m, err := s.deriver.Derivation(ctx, d, mpn)
	if err != nil {
		return nil, fmt.Errorf("%w: deriving the datasheet failed: %s", service.ErrInternal, err)
	}
	return &dsapi.GetDerivationResponse{Extracted: true, Derives: true, Manifest: m}, nil
}

// ProposeCandidates asks each source for the part's symbol in the datasheet's doc-IR, and returns
// every candidate that passes candidate.Validate with the row candidate.Accept makes of it. One that
// fails is counted in refused. A request with no part number or symbol is an invalid argument, and
// a datasheet with no doc-IR answers extracted=false.
func (s *DatasheetService) ProposeCandidates(ctx context.Context, req *dsapi.ProposeCandidatesRequest) (*dsapi.ProposeCandidatesResponse, error) {
	t, err := targetOf(req.GetUri(), req.GetDatasheet())
	if err != nil {
		return nil, err
	}
	if req.GetMpn() == "" || req.GetSymbol() == "" {
		return nil, fmt.Errorf("%w: a proposal needs a part number and a symbol", service.ErrInvalidArgument)
	}
	d, err := s.document(ctx, t)
	if err != nil {
		return nil, classifyLoad(err)
	}
	if d == nil {
		return &dsapi.ProposeCandidatesResponse{}, nil
	}
	docRef := req.GetDocRef()
	if docRef == "" {
		docRef = "src"
	}
	out := &dsapi.ProposeCandidatesResponse{Extracted: true}
	want := &candpb.Request{Mpn: req.GetMpn(), Symbol: req.GetSymbol()}
	for _, src := range s.sources {
		cands, err := src.Propose(want, d)
		if err != nil {
			return nil, fmt.Errorf("%w: a candidate source failed: %s", service.ErrInternal, err)
		}
		for _, c := range cands {
			p, err := candidate.Accept(c, d, docRef)
			if err != nil {
				out.Refused++
				continue
			}
			out.Candidates = append(out.Candidates, &dsapi.ProposedCandidate{Candidate: c, Parameter: p})
		}
	}
	return out, nil
}

// GetDocument returns the doc-IR for the datasheet at the request's URI. A datasheet with no
// derived doc-IR yet yields extracted=false and no document, and the workbench then shows the PDF
// with an empty region overlay. A load or parse failure is classified as an invalid argument, while
// an unknown mount or containment violation keeps its loader classification.
func (s *DatasheetService) GetDocument(ctx context.Context, req *dsapi.GetDocumentRequest) (*dsapi.GetDocumentResponse, error) {
	t, err := targetOf(req.GetUri(), req.GetDatasheet())
	if err != nil {
		return nil, err
	}
	// Extract reads a mounted PDF, so a pushed datasheet's pages come from a push or a preparer.
	extract := t.id == "" && s.extractor.Available()
	if req.GetPagesFromParts() {
		ds, header, err := s.stored(ctx, t)
		if err != nil {
			return nil, classifyLoad(err)
		}
		if ds != nil {
			return &dsapi.GetDocumentResponse{Extracted: ds.GetPagesPresent() > 0, Document: header, Datasheet: ds.GetName(),
				PagesPresent: ds.GetPagesPresent(), ExtractAvailable: extract}, nil
		}
	}
	d, err := s.document(ctx, t)
	if err != nil {
		return nil, classifyLoad(err)
	}
	if d == nil {
		return &dsapi.GetDocumentResponse{Extracted: false, ExtractAvailable: extract}, nil
	}
	return &dsapi.GetDocumentResponse{Extracted: true, Document: d, PagesPresent: int32(len(d.GetPages())), ExtractAvailable: extract}, nil // #nosec G115 -- a document's pages fit its int32 page_count
}

// ExtractDocIR runs the configured doc-IR producer over the datasheet and returns the produced
// doc-IR (the "first pass" the workbench then shows for review). A server with no producer
// configured rejects it as ErrExtractNotEnabled, and one with no corpus to keep the doc-IR in as
// ErrNoCorpus (both FailedPrecondition). A producer run or parse failure is a server-side error
// (Internal), and a bad URI keeps its classification.
func (s *DatasheetService) ExtractDocIR(ctx context.Context, req *dsapi.ExtractDocIRRequest) (*dsapi.ExtractDocIRResponse, error) {
	u, err := service.ParseArtifactURI(req.GetUri())
	if err != nil {
		return nil, err
	}
	if !s.extractor.Available() {
		return nil, ErrExtractNotEnabled
	}
	d, err := s.extractor.Extract(ctx, u)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrInvalidPath) || errors.Is(err, ErrNoCorpus) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: doc-IR extraction failed: %s", service.ErrInternal, err)
	}
	return &dsapi.ExtractDocIRResponse{Document: d}, nil
}

// GetDraft returns the draft for an MPN, or found=false when there is none.
func (s *DatasheetService) GetDraft(ctx context.Context, req *dsapi.GetDraftRequest) (*dsapi.GetDraftResponse, error) {
	if s.drafts == nil {
		return nil, ErrNoCorpus
	}
	mpn := strings.TrimSpace(req.GetMpn())
	if mpn == "" {
		return nil, fmt.Errorf("%w: GetDraft requires an mpn", service.ErrInvalidArgument)
	}
	d, found, err := s.drafts.Get(ctx, mpn, req.GetManufacturer())
	if err != nil {
		return nil, err
	}
	return &dsapi.GetDraftResponse{Found: found, Draft: d}, nil
}

// ListDrafts returns the drafts citing a datasheet, or every draft when the request names none.
func (s *DatasheetService) ListDrafts(ctx context.Context, req *dsapi.ListDraftsRequest) (*dsapi.ListDraftsResponse, error) {
	if s.drafts == nil {
		return nil, ErrNoCorpus
	}
	if req.GetDocumentUri() != "" {
		if _, err := service.ParseArtifactURI(req.GetDocumentUri()); err != nil {
			return nil, err
		}
	}
	hash := req.GetContentHash()
	if hash != "" && req.GetDocumentUri() != "" {
		return nil, fmt.Errorf("%w: list drafts by document_uri or by content_hash, not both", service.ErrInvalidArgument)
	}
	ds, err := s.drafts.ListByDocument(ctx, req.GetDocumentUri())
	if err != nil {
		return nil, err
	}
	if hash != "" {
		ds = slices.DeleteFunc(ds, func(d *dsapi.Draft) bool { return !citesHash(d, hash) })
	}
	return &dsapi.ListDraftsResponse{Drafts: ds}, nil
}

// citesHash reports whether one of d's SourceDocs is the PDF whose content hash is hash. The
// workbench writes a datasheet's hash into the SourceDoc it cites, from a mount or a pushed page
// alike (agni issue 2595).
func citesHash(d *dsapi.Draft, hash string) bool {
	for _, doc := range d.GetSpec().GetDocs() {
		if doc.GetContentHash() == hash {
			return true
		}
	}
	return false
}

// SaveDraft persists a draft with optimistic concurrency. A version mismatch surfaces as ErrConflict
// (mapped to Aborted so the client refetches). A draft must name its MPN, and its spec must carry the
// same one, because the MPN is the draft's key. This rpc never renames a draft.
func (s *DatasheetService) SaveDraft(ctx context.Context, req *dsapi.SaveDraftRequest) (*dsapi.SaveDraftResponse, error) {
	if s.drafts == nil {
		return nil, ErrNoCorpus
	}
	d := req.GetDraft()
	mpn := strings.TrimSpace(d.GetMpn())
	if mpn == "" || d.GetSpec() == nil {
		return nil, fmt.Errorf("%w: SaveDraft requires a draft with an mpn and a spec", service.ErrInvalidArgument)
	}
	if !strings.EqualFold(mpn, strings.TrimSpace(d.GetSpec().GetMpn())) {
		return nil, fmt.Errorf("%w: the draft is keyed by %q but its spec names %q", service.ErrInvalidArgument, mpn, d.GetSpec().GetMpn())
	}
	for _, u := range d.GetDocumentUris() {
		if _, err := service.ParseArtifactURI(u); err != nil {
			return nil, err
		}
	}
	// NO VALIDATION HERE, DELIBERATELY. Saving records what the author has. The response reports,
	// after the write, whether the draft is any good. Rejecting an invalid save would leave the
	// author with a document they cannot save and cannot fix through the UI. PublishDraft
	// validates.
	//
	// The draft records who saved it and when, for the landing page's list (agni issue 2578).
	d = proto.Clone(d).(*dsapi.Draft)
	d.UpdatedBy = service.CallerFrom(ctx).Subject
	d.UpdateTime = timestamppb.New(s.now())
	version, err := s.drafts.Save(ctx, d, req.GetBaseVersion())
	if err != nil {
		return nil, err
	}
	// The problems are judged AFTER the write and reported, not enforced. The editor
	// (transcribe.tsx) renders them rather than keeping its own copy of the rules.
	return &dsapi.SaveDraftResponse{Version: version, Problems: validationProblems(d.GetSpec())}, nil
}

// PublishDraft validates a draft and makes it the current published spec for its MPN. A draft that
// is not fit to publish is answered with published=false and its problems, not an error.
func (s *DatasheetService) PublishDraft(ctx context.Context, req *dsapi.PublishDraftRequest) (*dsapi.PublishDraftResponse, error) {
	if s.drafts == nil {
		return nil, ErrNoCorpus
	}
	mpn := strings.TrimSpace(req.GetMpn())
	if mpn == "" {
		return nil, fmt.Errorf("%w: PublishDraft requires an mpn", service.ErrInvalidArgument)
	}
	p, err := s.drafts.Publish(ctx, mpn, req.GetManufacturer())
	var refused *PublishRefused
	if errors.As(err, &refused) {
		return &dsapi.PublishDraftResponse{Reason: refused.Reason, Problems: toProblems(refused.Problems)}, nil
	}
	if err != nil {
		return nil, err
	}
	return &dsapi.PublishDraftResponse{Published: true, Replaced: p.Replaced, Generation: p.Generation}, nil
}

// PutListing checks the rows before anything is written, so a row the corpus could not key never
// reaches it. An empty listing is refused, since it would unlist every document.
func (s *DatasheetService) PutListing(ctx context.Context, req *dsapi.PutListingRequest) (*dsapi.PutListingResponse, error) {
	if s.drafts == nil {
		return nil, ErrNoCorpus
	}
	rows := req.GetDatasheets()
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w: the listing has no documents", service.ErrInvalidArgument)
	}
	if err := folder.CheckListing(rows); err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	gen, err := s.drafts.PutListing(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &dsapi.PutListingResponse{Documents: int32(len(rows)), Generation: gen}, nil // #nosec G115 -- a listing of more than 2^31 documents does not parse in memory
}

// validationProblems renders param's classified findings onto the wire type. The mapping is total.
// An unrecognized kind is sent as UNSPECIFIED, and its message still shows in the editor rather
// than vanishing.
func validationProblems(spec *parampb.PartSpec) []*dsapi.ValidationProblem {
	return toProblems(param.Problems(spec))
}

// toProblems converts param's problems to the wire's, classified by kind.
func toProblems(found []param.Problem) []*dsapi.ValidationProblem {
	if len(found) == 0 {
		return nil
	}
	out := make([]*dsapi.ValidationProblem, 0, len(found))
	for _, p := range found {
		kind := dsapi.ValidationProblem_KIND_UNSPECIFIED
		switch p.Kind {
		case param.ProblemStructural:
			kind = dsapi.ValidationProblem_KIND_STRUCTURAL
		case param.ProblemCompleteness:
			kind = dsapi.ValidationProblem_KIND_COMPLETENESS
		}
		out = append(out, &dsapi.ValidationProblem{Kind: kind, Message: p.Message})
	}
	return out
}

// GetAnnotations returns the region-annotation overlay for a datasheet as the union of every
// author's overlay. An empty union (nobody has annotated) is a normal state, not an error.
func (s *DatasheetService) GetAnnotations(ctx context.Context, req *dsapi.GetAnnotationsRequest) (*dsapi.GetAnnotationsResponse, error) {
	t, err := targetOf(req.GetUri(), req.GetDatasheet())
	if err != nil {
		return nil, err
	}
	var sets []*dsapi.AnnotationSet
	if t.id == "" {
		sets, err = s.annotations.Get(ctx, t.uri)
	} else if da, ok := s.annotations.(DatasheetAnnotations); ok {
		sets, err = da.GetDatasheet(ctx, t.id)
	} else {
		err = errNoPushedReads
	}
	if err != nil {
		return nil, classifyLoad(err)
	}
	return &dsapi.GetAnnotationsResponse{Sets: sets}, nil
}

// SaveAnnotations persists one author's overlay, replacing that author's prior overlay for the
// datasheet. There is no optimistic concurrency: each author owns their own file. An absent set or
// an empty author is an invalid argument (the author names the file and cannot be inferred). A server
// with no corpus to keep annotations in reports ErrNoCorpus.
func (s *DatasheetService) SaveAnnotations(ctx context.Context, req *dsapi.SaveAnnotationsRequest) (*dsapi.SaveAnnotationsResponse, error) {
	t, err := targetOf(req.GetUri(), req.GetDatasheet())
	if err != nil {
		return nil, err
	}
	set := req.GetSet()
	if set == nil {
		return nil, fmt.Errorf("%w: SaveAnnotations requires a set", service.ErrInvalidArgument)
	}
	if set.GetAuthor() == "" {
		return nil, fmt.Errorf("%w: SaveAnnotations requires a non-empty author", service.ErrInvalidArgument)
	}
	save := func() error { return s.annotations.Save(ctx, t.uri, set.GetAuthor(), set) }
	if t.id != "" {
		da, ok := s.annotations.(DatasheetAnnotations)
		if !ok {
			return nil, errNoPushedReads
		}
		save = func() error { return da.SaveDatasheet(ctx, t.id, set.GetAuthor(), set) }
	}
	if err := save(); err != nil {
		if errors.Is(err, ErrNoCorpus) {
			return nil, err
		}
		return nil, classifyLoad(err)
	}
	return &dsapi.SaveAnnotationsResponse{}, nil
}
