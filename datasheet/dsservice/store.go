package dsservice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/doccache"
	"github.com/panyam/agni/datasheet/docparts"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/pdfpages"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// DatasheetsKind is the --store kind the datasheets sit under. A datasheet's record is
// "{id}/datasheet", and each page's "{id}/pages/{page}", so a push writes only its own pages'
// records.
const DatasheetsKind = "datasheets"

// PartsPath is where a host serves the datasheets' parts by hash, "/datasheets/parts/{hash}".
const PartsPath = "/datasheets/parts/"

// PushedPath starts the paths a host serves a datasheet's bytes at: its PDF at
// PushedPath+"{datasheet}/pdf", and each page at PushedPath+"{datasheet}/pages/{page}/raw". The
// workbench's /datasheets/raw/ and /datasheets/files/ take every path one segment under
// /datasheets/, so these sit under a literal segment of their own.
const PushedPath = "/datasheets/pushed/"

// ErrNoDatasheetStore is a call on a server with nowhere to keep datasheets.
var ErrNoDatasheetStore = errors.New("this server keeps no pushed datasheets")

// MissingError names the parts a BatchCreateDatasheetPages needs sent first. A transport sends it as
// a webapi.BlobsMissing detail, as a design's write does.
type MissingError struct{ Hashes []string }

func (e *MissingError) Error() string {
	return fmt.Sprintf("%d of the pages' parts have not been sent; send them with UploadDatasheetBlobs and ask again", len(e.Hashes))
}

func (e *MissingError) Unwrap() error { return service.ErrFailedPrecondition }

// Detail is the error as the wire carries it.
func (e *MissingError) Detail() *webapi.BlobsMissing { return &webapi.BlobsMissing{Sha256: e.Hashes} }

// Records is the records store a DatasheetStore keeps its datasheets and pages in: --store's, whose
// Create answers fs.ErrExist for a key it holds.
type Records interface {
	service.OperationRecords
	Create(ctx context.Context, key string, body []byte) error
}

// DatasheetStore is DatasheetStoreService over injected ports (C13, agni issue 2577). parts is the
// parts store designs use, uploads the --uploads blob store a PDF goes in, records the datasheets'
// kind of --store, and refs the blob references the server's sweeps read. It does no file I/O.
type DatasheetStore struct {
	parts         service.PartStore
	uploads       blobs.Store
	records       Records
	refs          *service.BlobRefStore
	copies        *compress.Stage
	copyEncoding  string
	requireCaller bool
	now           func() time.Time
	// docs keeps the documents Document joins, keyed by their pages' parts (agni issue 2617). Nil
	// joins on every call.
	docs *doccache.Cache
	// queue queues a datasheet's missing pages to be read on the server (agni issue 2577). Nil
	// refuses an upload that asks.
	queue func(ctx context.Context, name string) (string, error)
}

// NewDatasheetStore returns the service over its ports. A nil parts or records answers every call
// ErrNoDatasheetStore, and a nil uploads refuses a PDF.
func NewDatasheetStore(parts service.PartStore, uploads blobs.Store, records Records, refs *service.BlobRefStore) *DatasheetStore {
	return &DatasheetStore{parts: parts, uploads: uploads, records: records, refs: refs, now: time.Now}
}

// WithDocCache keeps the documents Document joins in docs, so the workbench's requests for one
// datasheet share one join (agni issue 2617). A page pushed after a join changes the key, so the next
// Document joins again with it.
func (s *DatasheetStore) WithDocCache(docs *doccache.Cache) *DatasheetStore {
	s.docs = docs
	return s
}

// WithPrepareQueue sets how an upload asking for its pages to be read queues them: queue takes the
// datasheet's name, "datasheets/{sha256}", and answers the operation's name (agni issue 2577).
func (s *DatasheetStore) WithPrepareQueue(queue func(ctx context.Context, name string) (string, error)) *DatasheetStore {
	s.queue = queue
	return s
}

// RequireCaller refuses a write from a caller the transport named no one for, as
// ErrPermissionDenied. A server that asks who calls sets it, so a push needs what publishing a spec
// needs: a signed-in caller.
func (s *DatasheetStore) RequireCaller() *DatasheetStore {
	s.requireCaller = true
	return s
}

// WithCompressStage writes the parts' brotli copies through stage under encoding, as
// DesignViewService.WithCompressStage does.
func (s *DatasheetStore) WithCompressStage(stage *compress.Stage, encoding string) *DatasheetStore {
	s.copies, s.copyEncoding = stage, encoding
	return s
}

func (s *DatasheetStore) ready() error {
	if s == nil || s.parts == nil || s.records == nil || s.refs == nil {
		return ErrNoDatasheetStore
	}
	return nil
}

// writer answers who writes, or ErrPermissionDenied when the server asks and no one is named.
func (s *DatasheetStore) writer(ctx context.Context) (string, error) {
	who := service.CallerFrom(ctx).Subject
	if who == "" && s.requireCaller {
		return "", fmt.Errorf("%w: writing a datasheet needs a signed-in caller, as publishing a spec does", service.ErrPermissionDenied)
	}
	if who == "" {
		who = "anonymous"
	}
	return who, nil
}

var idPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// datasheetID is the id in name, "datasheets/{id}".
func datasheetID(name string) (string, error) {
	id, ok := strings.CutPrefix(name, "datasheets/")
	if !ok || !idPattern.MatchString(id) {
		return "", fmt.Errorf("%w: %q is not datasheets/ and the 64 hex digits of the PDF's SHA-256", service.ErrInvalidArgument, name)
	}
	return id, nil
}

func recordKey(id string) string        { return id + "/datasheet" }
func pagesDir(id string) string         { return id + "/pages" }
func pageKey(id string, n int32) string { return fmt.Sprintf("%s/pages/%d", id, n) }
func pageOwner(id string, n int32) string {
	return fmt.Sprintf("datasheets/%s/pages/%d", id, n)
}
func pdfOwner(id string) string { return "datasheets/" + id + "/pdf" }

// CreateDatasheet implements DatasheetStoreService.
func (s *DatasheetStore) CreateDatasheet(ctx context.Context, req *dsapi.CreateDatasheetRequest) (*dsapi.Datasheet, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	who, err := s.writer(ctx)
	if err != nil {
		return nil, err
	}
	in := req.GetDatasheet()
	id, ok := strings.CutPrefix(in.GetContentHash(), "sha256:")
	if !ok || !idPattern.MatchString(id) {
		return nil, fmt.Errorf("%w: content_hash %q is not sha256: and 64 hex digits", service.ErrInvalidArgument, in.GetContentHash())
	}
	if in.GetPageCount() < 1 {
		return nil, fmt.Errorf("%w: a datasheet needs its page_count", service.ErrInvalidArgument)
	}
	now := timestamppb.New(s.now())
	rec := &dsapi.Datasheet{
		Name: "datasheets/" + id, ContentHash: in.GetContentHash(), PageCount: in.GetPageCount(),
		Title: in.GetTitle(), Maker: in.GetMaker(), Covers: in.GetCovers(), Variants: in.GetVariants(), SourceUrl: in.GetSourceUrl(),
		FileName: path.Base(in.GetFileName()),
		CreatedBy: who, CreateTime: now, UpdateTime: now,
	}
	b, err := protojson.Marshal(rec)
	if err != nil {
		return nil, err
	}
	err = s.records.Create(ctx, recordKey(id), b)
	if errors.Is(err, fs.ErrExist) {
		// The same PDF created again is the datasheet already there.
		old, err := s.get(ctx, id)
		if err != nil {
			return nil, err
		}
		if old.GetPageCount() != in.GetPageCount() {
			return nil, fmt.Errorf("%w: %s has %d pages, not %d", service.ErrInvalidArgument, old.GetName(), old.GetPageCount(), in.GetPageCount())
		}
		return s.output(ctx, old)
	}
	if err != nil {
		return nil, err
	}
	return s.output(ctx, rec)
}

// metadata are the fields UpdateDatasheet changes.
var metadata = []string{"title", "maker", "covers", "variants", "source_url"}

// UpdateDatasheet implements DatasheetStoreService.
func (s *DatasheetStore) UpdateDatasheet(ctx context.Context, req *dsapi.UpdateDatasheetRequest) (*dsapi.Datasheet, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if _, err := s.writer(ctx); err != nil {
		return nil, err
	}
	in := req.GetDatasheet()
	id, err := datasheetID(in.GetName())
	if err != nil {
		return nil, err
	}
	paths := req.GetUpdateMask().GetPaths()
	if len(paths) == 0 {
		paths = metadata
	}
	for _, p := range paths {
		if !slices.Contains(metadata, p) {
			return nil, fmt.Errorf("%w: update_mask names %q; a datasheet's metadata is %s", service.ErrInvalidArgument, p, strings.Join(metadata, ", "))
		}
	}
	rec, err := s.edit(ctx, id, func(rec *dsapi.Datasheet) {
		for _, p := range paths {
			switch p {
			case "title":
				rec.Title = in.GetTitle()
			case "maker":
				rec.Maker = in.GetMaker()
			case "covers":
				rec.Covers = in.GetCovers()
			case "variants":
				rec.Variants = in.GetVariants()
			case "source_url":
				rec.SourceUrl = in.GetSourceUrl()
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return s.output(ctx, rec)
}

// edit reads the record of id, changes it and writes it back.
func (s *DatasheetStore) edit(ctx context.Context, id string, change func(*dsapi.Datasheet)) (*dsapi.Datasheet, error) {
	rec, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	change(rec)
	rec.UpdateTime = timestamppb.New(s.now())
	b, err := protojson.Marshal(rec)
	if err != nil {
		return nil, err
	}
	return rec, s.records.Put(ctx, recordKey(id), b)
}

// FindMissingDatasheetBlobs implements DatasheetStoreService.
func (s *DatasheetStore) FindMissingDatasheetBlobs(ctx context.Context, req *dsapi.FindMissingDatasheetBlobsRequest) (*dsapi.FindMissingDatasheetBlobsResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if _, err := s.writer(ctx); err != nil {
		return nil, err
	}
	out := &dsapi.FindMissingDatasheetBlobsResponse{}
	for _, h := range req.GetParts() {
		hash, err := blobs.ParseHash(h)
		if err != nil {
			return nil, fmt.Errorf("%w: part %q: %v", service.ErrInvalidArgument, h, err)
		}
		ok, err := s.parts.Has(ctx, hash)
		if err != nil {
			return nil, err
		}
		if !ok {
			out.Parts = append(out.Parts, h)
		}
	}
	if h := req.GetContentHash(); h != "" {
		if s.uploads == nil {
			return nil, errNoUploads
		}
		hash, err := blobs.ParseHash(h)
		if err != nil {
			return nil, fmt.Errorf("%w: content hash %q: %v", service.ErrInvalidArgument, h, err)
		}
		ok, err := s.uploads.Has(ctx, hash)
		if err != nil {
			return nil, err
		}
		out.Pdf = !ok
	}
	return out, nil
}

var errNoUploads = fmt.Errorf("%w: this server keeps no PDFs; start agnids serve with --uploads, or create the datasheet with --no-pdf", service.ErrFailedPrecondition)

// UploadDatasheetBlobs implements DatasheetStoreService.
func (s *DatasheetStore) UploadDatasheetBlobs(ctx context.Context, req *dsapi.UploadDatasheetBlobsRequest) (*dsapi.UploadDatasheetBlobsResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if _, err := s.writer(ctx); err != nil {
		return nil, err
	}
	out := &dsapi.UploadDatasheetBlobsResponse{}
	for i, b := range req.GetParts() {
		ref, err := pageRef(b)
		if err != nil {
			return nil, fmt.Errorf("%w: part %d: %v", service.ErrInvalidArgument, i, err)
		}
		if err := service.PutPart(ctx, s.parts, s.copies, s.copyEncoding, ref, b); err != nil {
			return nil, err
		}
		out.Parts = append(out.Parts, ref.GetHash())
	}
	if pdf := req.GetPdf(); len(pdf) > 0 {
		if err := s.putPDF(ctx, req.GetContentHash(), pdf); err != nil {
			return nil, err
		}
	}
	if req.GetPrepare() {
		op, err := s.prepare(ctx, req)
		if err != nil {
			return nil, err
		}
		out.Operation = op
	}
	return out, nil
}

// prepare queues the pages req's datasheet lacks to be read from its stored PDF, and answers the
// operation's name, or empty when it has every page.
func (s *DatasheetStore) prepare(ctx context.Context, req *dsapi.UploadDatasheetBlobsRequest) (string, error) {
	if len(req.GetPdf()) == 0 {
		return "", fmt.Errorf("%w: prepare reads the PDF the request carries, and it carries none", service.ErrInvalidArgument)
	}
	if s.queue == nil {
		return "", fmt.Errorf("%w: this server reads no pages itself; run agnids push on the PDF", service.ErrFailedPrecondition)
	}
	rec, _, err := s.Catalog(ctx, strings.TrimPrefix(req.GetContentHash(), "sha256:"))
	if err != nil {
		return "", err
	}
	if rec.GetPagesPresent() >= rec.GetPageCount() {
		return "", nil
	}
	return s.queue(ctx, rec.GetName())
}

// putPDF keeps a datasheet's PDF, once it hashes to the datasheet's name and has its page count.
func (s *DatasheetStore) putPDF(ctx context.Context, contentHash string, pdf []byte) error {
	if s.uploads == nil {
		return errNoUploads
	}
	if h := string(blobs.HashOf(pdf)); h != contentHash {
		return fmt.Errorf("%w: the PDF hashes to %s, not %q", service.ErrInvalidArgument, h, contentHash)
	}
	id := strings.TrimPrefix(contentHash, "sha256:")
	rec, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	n, err := pdfpages.Count(pdf)
	if err != nil {
		return fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	if n != int(rec.GetPageCount()) {
		return fmt.Errorf("%w: the PDF has %d pages, and %s says %d", service.ErrInvalidArgument, n, rec.GetName(), rec.GetPageCount())
	}
	// The reference goes first, so a sweep between the writes keeps the PDF.
	if err := s.refs.Put(ctx, &storepb.BlobRefs{Owner: pdfOwner(id), Uploads: []string{contentHash}}); err != nil {
		return err
	}
	if _, err := s.uploads.Put(ctx, bytes.NewReader(pdf)); err != nil {
		return err
	}
	if !rec.GetPdfStored() {
		_, err = s.edit(ctx, id, func(r *dsapi.Datasheet) { r.PdfStored = true })
	}
	return err
}

// pageRef is the ref of a page part's bytes, which must be a page as MakePart writes one, so a hash
// names the same bytes on every server and nothing but pages goes in the parts store.
func pageRef(b []byte) (*webapi.PartRef, error) {
	pg := &docpb.Page{}
	if err := proto.Unmarshal(b, pg); err != nil {
		return nil, fmt.Errorf("not a page: %v", err)
	}
	if len(pg.ProtoReflect().GetUnknown()) > 0 || pg.GetNumber() < 1 {
		return nil, errors.New("not a page: it holds fields a page has not, or no page number")
	}
	ref, canonical, err := service.MakePart(pg)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(canonical, b) {
		return nil, errors.New("a page's bytes are its deterministic encoding, and these are not")
	}
	return ref, nil
}

// BatchCreateDatasheetPages implements DatasheetStoreService.
func (s *DatasheetStore) BatchCreateDatasheetPages(ctx context.Context, req *dsapi.BatchCreateDatasheetPagesRequest) (*dsapi.BatchCreateDatasheetPagesResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	who, err := s.writer(ctx)
	if err != nil {
		return nil, err
	}
	id, err := datasheetID(req.GetParent())
	if err != nil {
		return nil, err
	}
	rec, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.GetProducer() == "" {
		return nil, fmt.Errorf("%w: pages need their producer, the doc-IR's, such as docling/2.5.1", service.ErrInvalidArgument)
	}
	if req.GetContentHash() != rec.GetContentHash() {
		return nil, fmt.Errorf("%w: the pages were read from %q, and %s is %s", service.ErrInvalidArgument, req.GetContentHash(), rec.GetName(), rec.GetContentHash())
	}
	seen := map[int32]bool{}
	var missing []string
	for _, p := range req.GetPages() {
		n := p.GetNumber()
		if n < 1 || n > rec.GetPageCount() || seen[n] {
			return nil, fmt.Errorf("%w: page %d is repeated or outside 1 to %d", service.ErrInvalidArgument, n, rec.GetPageCount())
		}
		seen[n] = true
		if p.GetPart().GetType() != docparts.PageType {
			return nil, fmt.Errorf("%w: page %d's part is %q, want %q", service.ErrInvalidArgument, n, p.GetPart().GetType(), docparts.PageType)
		}
		ok, err := s.parts.Has(ctx, blobs.Hash(p.GetPart().GetHash()))
		if err != nil {
			return nil, err
		}
		if !ok {
			missing = append(missing, p.GetPart().GetHash())
		}
	}
	if len(missing) > 0 {
		return nil, &MissingError{Hashes: missing}
	}
	for _, p := range req.GetPages() {
		b, err := s.read(ctx, p.GetPart().GetHash())
		if err != nil {
			return nil, err
		}
		if int64(len(b)) != p.GetPart().GetSize() {
			return nil, fmt.Errorf("%w: page %d's part holds %d bytes, and the request says %d", service.ErrInvalidArgument, p.GetNumber(), len(b), p.GetPart().GetSize())
		}
		pg, err := docparts.ParsePage(p.GetPart(), b)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
		}
		if pg.GetNumber() != p.GetNumber() {
			return nil, fmt.Errorf("%w: the request's page %d is a part of page %d", service.ErrInvalidArgument, p.GetNumber(), pg.GetNumber())
		}
	}
	out := &dsapi.BatchCreateDatasheetPagesResponse{}
	for _, p := range req.GetPages() {
		state, err := s.createPage(ctx, id, p, req.GetProducer(), who)
		if err != nil {
			return nil, err
		}
		switch state {
		case pageCreated:
			out.Created = append(out.Created, p.GetNumber())
		case pageUnchanged:
			out.Unchanged = append(out.Unchanged, p.GetNumber())
		default:
			out.Kept = append(out.Kept, p.GetNumber())
		}
	}
	if out.Datasheet, err = s.output(ctx, rec); err != nil {
		return nil, err
	}
	return out, nil
}

type pageState int

const (
	pageCreated pageState = iota
	pageUnchanged
	pageKept
)

// createPage writes page p's record unless the datasheet has one. A record naming the same part is
// unchanged, and one naming another part is kept, the first read standing. The page's blob reference
// goes before its record, so a sweep between the two keeps the part. Losing a race to another push
// puts the winner's reference back.
func (s *DatasheetStore) createPage(ctx context.Context, id string, p *dsapi.DocumentPage, producer, who string) (pageState, error) {
	n := p.GetNumber()
	if old, err := s.page(ctx, id, n); err == nil {
		return sameOrKept(old, p), nil
	} else if !errors.Is(err, service.ErrNotFound) {
		return 0, err
	}
	if err := s.refs.Put(ctx, &storepb.BlobRefs{Owner: pageOwner(id, n), Parts: []string{p.GetPart().GetHash()}}); err != nil {
		return 0, err
	}
	rec := &dsapi.DatasheetPage{Name: pageOwner(id, n), Number: n, Part: p.GetPart(), Producer: producer, PushedBy: who, CreateTime: timestamppb.New(s.now())}
	b, err := protojson.Marshal(rec)
	if err != nil {
		return 0, err
	}
	err = s.records.Create(ctx, pageKey(id, n), b)
	if !errors.Is(err, fs.ErrExist) {
		return pageCreated, err
	}
	old, err := s.page(ctx, id, n)
	if err != nil {
		return 0, err
	}
	if err := s.refs.Put(ctx, &storepb.BlobRefs{Owner: pageOwner(id, n), Parts: []string{old.GetPart().GetHash()}}); err != nil {
		return 0, err
	}
	return sameOrKept(old, p), nil
}

func sameOrKept(old *dsapi.DatasheetPage, p *dsapi.DocumentPage) pageState {
	if old.GetPart().GetHash() == p.GetPart().GetHash() {
		return pageUnchanged
	}
	return pageKept
}

// page reads page n's record.
func (s *DatasheetStore) page(ctx context.Context, id string, n int32) (*dsapi.DatasheetPage, error) {
	b, err := s.records.Get(ctx, pageKey(id, n))
	if err != nil {
		return nil, err
	}
	p := &dsapi.DatasheetPage{}
	if err := protojson.Unmarshal(b, p); err != nil {
		return nil, fmt.Errorf("datasheets/%s/pages/%d: %w", id, n, err)
	}
	p.RawUri = PartsPath + p.GetPart().GetHash()
	return p, nil
}

// pages reads every page record of id, in page order.
func (s *DatasheetStore) pages(ctx context.Context, id string) ([]*dsapi.DatasheetPage, error) {
	es, err := s.records.List(ctx, pagesDir(id))
	if err != nil {
		return nil, err
	}
	var out []*dsapi.DatasheetPage
	for _, e := range es {
		n, err := strconv.ParseInt(e.Name, 10, 32)
		if e.IsDir || err != nil {
			continue
		}
		p, err := s.page(ctx, id, int32(n))
		if errors.Is(err, service.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GetNumber() < out[j].GetNumber() })
	return out, nil
}

// output fills a record's output-only fields: how many pages it has, and its PDF's URI.
func (s *DatasheetStore) output(ctx context.Context, rec *dsapi.Datasheet) (*dsapi.Datasheet, error) {
	id := strings.TrimPrefix(rec.GetName(), "datasheets/")
	es, err := s.records.List(ctx, pagesDir(id))
	if err != nil {
		return nil, err
	}
	rec.PagesPresent = 0
	for _, e := range es {
		if !e.IsDir {
			rec.PagesPresent++
		}
	}
	rec.PdfUri = ""
	if rec.GetPdfStored() {
		rec.PdfUri = PushedPath + id + "/pdf"
	}
	return rec, nil
}

func (s *DatasheetStore) get(ctx context.Context, id string) (*dsapi.Datasheet, error) {
	b, err := s.records.Get(ctx, recordKey(id))
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, fmt.Errorf("%w: no datasheet datasheets/%s; create it first", service.ErrNotFound, id)
		}
		return nil, err
	}
	rec := &dsapi.Datasheet{}
	if err := protojson.Unmarshal(b, rec); err != nil {
		return nil, fmt.Errorf("datasheets/%s: %w", id, err)
	}
	return rec, nil
}

func (s *DatasheetStore) read(ctx context.Context, hash string) ([]byte, error) {
	rc, err := s.parts.Open(ctx, blobs.Hash(hash))
	if errors.Is(err, blobs.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: the parts store lost part %s", service.ErrNotFound, hash)
	}
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// GetDatasheet implements DatasheetStoreService.
func (s *DatasheetStore) GetDatasheet(ctx context.Context, req *dsapi.GetDatasheetRequest) (*dsapi.Datasheet, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	id, err := datasheetID(req.GetName())
	if err != nil {
		return nil, err
	}
	rec, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.output(ctx, rec)
}

var partFilter = regexp.MustCompile(`^\s*part\s*=\s*"([^"]*)"\s*$`)

// defaultPageSize is ListDatasheets' page when the request names none.
const defaultPageSize = 100

// ListDatasheets implements DatasheetStoreService.
func (s *DatasheetStore) ListDatasheets(ctx context.Context, req *dsapi.ListDatasheetsRequest) (*dsapi.ListDatasheetsResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	part := ""
	if f := req.GetFilter(); f != "" {
		m := partFilter.FindStringSubmatch(f)
		if m == nil {
			return nil, fmt.Errorf("%w: filter %q: want part = \"X\"", service.ErrInvalidArgument, f)
		}
		part = param.MPNKey(m[1])
	}
	size := int(req.GetPageSize())
	if size <= 0 {
		size = defaultPageSize
	}
	es, err := s.records.List(ctx, "")
	if err != nil {
		return nil, err
	}
	out := &dsapi.ListDatasheetsResponse{}
	for _, e := range es {
		if !e.IsDir || !idPattern.MatchString(e.Name) || "datasheets/"+e.Name <= req.GetPageToken() {
			continue
		}
		rec, err := s.get(ctx, e.Name)
		if errors.Is(err, service.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if part != "" && !names(rec, part) {
			continue
		}
		if len(out.Datasheets) == size {
			out.NextPageToken = out.Datasheets[size-1].GetName()
			break
		}
		if rec, err = s.output(ctx, rec); err != nil {
			return nil, err
		}
		out.Datasheets = append(out.Datasheets, rec)
	}
	return out, nil
}

// names reports whether rec names part among its variants or covers.
func names(rec *dsapi.Datasheet, part string) bool {
	return slices.ContainsFunc(append(slices.Clone(rec.GetVariants()), rec.GetCovers()...), func(v string) bool { return param.MPNKey(v) == part })
}

// DeleteDatasheet implements DatasheetStoreService. Each blob reference goes after the record that
// names its blob, so a sweep between the writes still keeps what a record names.
func (s *DatasheetStore) DeleteDatasheet(ctx context.Context, req *dsapi.DeleteDatasheetRequest) (*dsapi.DeleteDatasheetResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if _, err := s.writer(ctx); err != nil {
		return nil, err
	}
	id, err := datasheetID(req.GetName())
	if err != nil {
		return nil, err
	}
	pages, err := s.pages(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.records.Delete(ctx, recordKey(id)); err != nil {
		return nil, err
	}
	for _, p := range pages {
		if err := s.records.Delete(ctx, pageKey(id, p.GetNumber())); err != nil && !errors.Is(err, service.ErrNotFound) {
			return nil, err
		}
		if err := s.refs.Delete(ctx, pageOwner(id, p.GetNumber())); err != nil {
			return nil, err
		}
	}
	return &dsapi.DeleteDatasheetResponse{}, s.refs.Delete(ctx, pdfOwner(id))
}

// Catalog answers a datasheet and the catalog of the pages it has so far.
func (s *DatasheetStore) Catalog(ctx context.Context, id string) (*dsapi.Datasheet, *dsapi.DocumentCatalog, error) {
	rec, err := s.get(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	pages, err := s.pages(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	cat := &dsapi.DocumentCatalog{ContentHash: rec.GetContentHash(), SourceFormat: "pdf", Title: rec.GetTitle(), PageCount: rec.GetPageCount()}
	var producers []string
	for _, p := range pages {
		cat.Pages = append(cat.Pages, &dsapi.DocumentPage{Number: p.GetNumber(), Part: p.GetPart()})
		if !slices.Contains(producers, p.GetProducer()) {
			producers = append(producers, p.GetProducer())
		}
	}
	cat.Producer = strings.Join(producers, "; ")
	rec.PagesPresent = int32(len(cat.Pages)) // #nosec G115 -- at most page_count, an int32
	return rec, cat, nil
}

// Document answers the doc-IR of the datasheet whose PDF hashes to id, joined from the pages it has
// so far, or nil when no datasheet of that id is kept or it has no page yet. A server with no store
// answers nil. The document may be shared with other callers (WithDocCache), so a caller
// clones it before changing it.
func (s *DatasheetStore) Document(ctx context.Context, id string) (*docpb.Document, error) {
	if s.ready() != nil {
		return nil, nil
	}
	_, cat, err := s.Catalog(ctx, id)
	if errors.Is(err, service.ErrNotFound) {
		return nil, nil
	}
	if err != nil || len(cat.GetPages()) == 0 {
		return nil, err
	}
	parts := make([]string, len(cat.GetPages()))
	for i, p := range cat.GetPages() {
		parts[i] = fmt.Sprintf("%d=%s", p.GetNumber(), p.GetPart().GetHash())
	}
	return s.docs.Get(doccache.PartsKey("pushed", id, parts), func() (*docpb.Document, error) {
		return docparts.Join(cat, func(h string) ([]byte, error) { return s.read(ctx, h) })
	})
}

// ListDatasheetPages implements DatasheetStoreService.
func (s *DatasheetStore) ListDatasheetPages(ctx context.Context, req *dsapi.ListDatasheetPagesRequest) (*dsapi.ListDatasheetPagesResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	id, err := datasheetID(req.GetParent())
	if err != nil {
		return nil, err
	}
	if _, err := s.get(ctx, id); err != nil {
		return nil, err
	}
	pages, err := s.pages(ctx, id)
	return &dsapi.ListDatasheetPagesResponse{Pages: pages}, err
}

var pageName = regexp.MustCompile(`^datasheets/([0-9a-f]{64})/pages/([1-9][0-9]{0,8})$`)

// GetDatasheetPage implements DatasheetStoreService.
func (s *DatasheetStore) GetDatasheetPage(ctx context.Context, req *dsapi.GetDatasheetPageRequest) (*dsapi.DatasheetPage, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	m := pageName.FindStringSubmatch(req.GetName())
	if m == nil {
		return nil, fmt.Errorf("%w: %q is not datasheets/{datasheet}/pages/{page}", service.ErrInvalidArgument, req.GetName())
	}
	n, err := strconv.ParseInt(m[2], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	p, err := s.page(ctx, m[1], int32(n))
	if errors.Is(err, service.ErrNotFound) {
		return nil, fmt.Errorf("%w: %s has not been read yet", service.ErrNotFound, req.GetName())
	}
	return p, err
}

// PDF opens the stored PDF of datasheet id, or answers ErrNotFound when it has none.
func (s *DatasheetStore) PDF(ctx context.Context, id string) (io.ReadCloser, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if !idPattern.MatchString(id) {
		return nil, fmt.Errorf("%w: %q is not a datasheet id", service.ErrInvalidArgument, id)
	}
	rec, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !rec.GetPdfStored() || s.uploads == nil {
		src := rec.GetSourceUrl()
		if src == "" {
			src = "not recorded"
		}
		return nil, fmt.Errorf("%w: %s keeps no PDF; its source is %s", service.ErrNotFound, rec.GetName(), src)
	}
	rc, err := s.uploads.Open(ctx, blobs.Hash(rec.GetContentHash()))
	if errors.Is(err, blobs.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: the uploads lost the PDF of %s", service.ErrNotFound, rec.GetName())
	}
	return rc, err
}

// Parts is the parts store, which a host serves under PartsPath.
func (s *DatasheetStore) Parts() service.PartStore { return s.parts }
