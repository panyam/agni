package dsservice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/docparts"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// DatasheetsKind is the --store kind a pushed datasheet's record sits under, keyed by its id.
const DatasheetsKind = "datasheets"

// PartsPath is where a host serves the datasheets' parts by hash, "/datasheets/parts/{hash}".
const PartsPath = "/datasheets/parts/"

// PushedPath starts the paths a host serves a pushed datasheet's bytes at: its PDF at
// PushedPath+"{datasheet}/pdf", and each page at PushedPath+"{datasheet}/pages/{page}/raw". The
// workbench's /datasheets/raw/ and /datasheets/files/ take every path one segment under
// /datasheets/, so these sit under a literal segment of their own.
const PushedPath = "/datasheets/pushed/"

// ErrNoDatasheetStore is a call on a server with nowhere to keep pushed datasheets.
var ErrNoDatasheetStore = errors.New("this server keeps no pushed datasheets")

// MissingError names the blobs an UpdateDatasheet needs sent first. A transport sends it as a
// webapi.BlobsMissing detail, as a design's write does.
type MissingError struct{ Hashes []string }

func (e *MissingError) Error() string {
	return fmt.Sprintf("%d of the datasheet's blobs have not been sent; send them with UploadDatasheetBlobs and ask again", len(e.Hashes))
}

func (e *MissingError) Unwrap() error { return service.ErrFailedPrecondition }

// Detail is the error as the wire carries it.
func (e *MissingError) Detail() *webapi.BlobsMissing { return &webapi.BlobsMissing{Sha256: e.Hashes} }

// DatasheetStore is DatasheetStoreService over injected ports (C13, agni issue 2577). parts is the
// parts store designs use, uploads the --uploads blob store a PDF goes in, records the datasheets'
// kind of --store, and refs the blob references the server's sweeps read. It does no file I/O.
type DatasheetStore struct {
	parts         service.PartStore
	uploads       blobs.Store
	records       service.OperationRecords
	refs          *service.BlobRefStore
	copies        *compress.Stage
	copyEncoding  string
	requireCaller bool
	now           func() time.Time
}

// NewDatasheetStore returns the service over its ports. A nil parts or records answers every call
// ErrNoDatasheetStore, and a nil uploads refuses a PDF.
func NewDatasheetStore(parts service.PartStore, uploads blobs.Store, records service.OperationRecords, refs *service.BlobRefStore) *DatasheetStore {
	return &DatasheetStore{parts: parts, uploads: uploads, records: records, refs: refs, now: time.Now}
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
		return "", fmt.Errorf("%w: pushing a datasheet needs a signed-in caller, as publishing a spec does", service.ErrPermissionDenied)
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
			return nil, fmt.Errorf("%w: this server keeps no PDFs; start agnids serve with --uploads, or push with --no-pdf", service.ErrFailedPrecondition)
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
		if s.uploads == nil {
			return nil, fmt.Errorf("%w: this server keeps no PDFs; start agnids serve with --uploads, or push with --no-pdf", service.ErrFailedPrecondition)
		}
		if h := string(blobs.HashOf(pdf)); h != req.GetContentHash() {
			return nil, fmt.Errorf("%w: the PDF hashes to %s, not %q", service.ErrInvalidArgument, h, req.GetContentHash())
		}
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
			return nil, fmt.Errorf("%w: the PDF does not start as a PDF does", service.ErrInvalidArgument)
		}
		if _, err := s.uploads.Put(ctx, bytes.NewReader(pdf)); err != nil {
			return nil, err
		}
	}
	return out, nil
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

// UpdateDatasheet implements DatasheetStoreService.
func (s *DatasheetStore) UpdateDatasheet(ctx context.Context, req *dsapi.UpdateDatasheetRequest) (*dsapi.StoredDatasheet, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	who, err := s.writer(ctx)
	if err != nil {
		return nil, err
	}
	in := req.GetDatasheet()
	id, err := datasheetID(in.GetName())
	if err != nil {
		return nil, err
	}
	contentHash := "sha256:" + id
	cat, err := docparts.ParseCatalog(req.GetCatalog())
	if err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	if cat.GetContentHash() != contentHash {
		return nil, fmt.Errorf("%w: the catalog is of %q, not %s", service.ErrInvalidArgument, cat.GetContentHash(), in.GetName())
	}
	if err := docparts.CheckPages(cat); err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	if req.GetWithPdf() && s.uploads == nil {
		return nil, fmt.Errorf("%w: this server keeps no PDFs; start agnids serve with --uploads, or push with --no-pdf", service.ErrFailedPrecondition)
	}
	old, err := s.get(ctx, id)
	if errors.Is(err, service.ErrNotFound) {
		if !req.GetAllowMissing() {
			return nil, err
		}
		old = nil
	} else if err != nil {
		return nil, err
	}
	pdfStored := req.GetWithPdf() || old.GetPdfStored()
	var missing []string
	for _, h := range docparts.Hashes(cat) {
		ok, err := s.parts.Has(ctx, blobs.Hash(h))
		if err != nil {
			return nil, err
		}
		if !ok {
			missing = append(missing, h)
		}
	}
	if pdfStored && s.uploads != nil {
		ok, err := s.uploads.Has(ctx, blobs.Hash(contentHash))
		if err != nil {
			return nil, err
		}
		if !ok && req.GetWithPdf() {
			missing = append(missing, contentHash)
		}
		pdfStored = ok || req.GetWithPdf()
	}
	if len(missing) > 0 {
		return nil, &MissingError{Hashes: missing}
	}
	for _, p := range cat.GetPages() {
		b, err := s.read(ctx, p.GetPart().GetHash())
		if err != nil {
			return nil, err
		}
		if int64(len(b)) != p.GetPart().GetSize() {
			return nil, fmt.Errorf("%w: page %d's part holds %d bytes, and the catalog says %d", service.ErrInvalidArgument, p.GetNumber(), len(b), p.GetPart().GetSize())
		}
		pg, err := docparts.ParsePage(p.GetPart(), b)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
		}
		if pg.GetNumber() != p.GetNumber() {
			return nil, fmt.Errorf("%w: the catalog's page %d is a part of page %d", service.ErrInvalidArgument, p.GetNumber(), pg.GetNumber())
		}
	}
	catRef, catBytes, err := service.MakePart(cat)
	if err != nil {
		return nil, err
	}
	if err := service.PutPart(ctx, s.parts, s.copies, s.copyEncoding, catRef, catBytes); err != nil {
		return nil, err
	}
	now := timestamppb.New(s.now())
	rec := &dsapi.StoredDatasheet{
		Name:        in.GetName(),
		ContentHash: contentHash,
		Title:       orElse(in.GetTitle(), cat.GetTitle()),
		Maker:       in.GetMaker(),
		PageCount:   cat.GetPageCount(),
		Covers:      in.GetCovers(),
		Variants:    in.GetVariants(),
		SourceUrl:   orElse(in.GetSourceUrl(), old.GetSourceUrl()),
		Producer:    orElse(cat.GetProducer(), "an unnamed producer") + " via agnids push, by " + who,
		PdfStored:   pdfStored,
		Catalog:     catRef,
		CreateTime:  now,
		UpdateTime:  now,
	}
	if old != nil {
		rec.CreateTime = old.GetCreateTime()
	}
	// The references go first, so a sweep between the two writes keeps what the record will name.
	keep := &storepb.BlobRefs{Owner: in.GetName(), Parts: append([]string{catRef.GetHash()}, docparts.Hashes(cat)...)}
	if pdfStored {
		keep.Uploads = []string{contentHash}
	}
	if err := s.refs.Put(ctx, keep); err != nil {
		return nil, err
	}
	b, err := protojson.Marshal(rec)
	if err != nil {
		return nil, err
	}
	if err := s.records.Put(ctx, id, b); err != nil {
		return nil, err
	}
	return withURIs(rec), nil
}

// orElse is a, or b when a is empty.
func orElse(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// withURIs fills a record's output-only URIs.
func withURIs(rec *dsapi.StoredDatasheet) *dsapi.StoredDatasheet {
	if rec.GetPdfStored() {
		rec.PdfUri = PushedPath + strings.TrimPrefix(rec.GetName(), "datasheets/") + "/pdf"
	}
	return rec
}

func (s *DatasheetStore) get(ctx context.Context, id string) (*dsapi.StoredDatasheet, error) {
	b, err := s.records.Get(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return nil, fmt.Errorf("%w: no datasheet datasheets/%s", service.ErrNotFound, id)
		}
		return nil, err
	}
	rec := &dsapi.StoredDatasheet{}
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
func (s *DatasheetStore) GetDatasheet(ctx context.Context, req *dsapi.GetDatasheetRequest) (*dsapi.StoredDatasheet, error) {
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
	return withURIs(rec), nil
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
		if e.IsDir || !idPattern.MatchString(e.Name) || "datasheets/"+e.Name <= req.GetPageToken() {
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
		out.Datasheets = append(out.Datasheets, withURIs(rec))
	}
	return out, nil
}

// names reports whether rec names part among its variants or covers.
func names(rec *dsapi.StoredDatasheet, part string) bool {
	return slices.ContainsFunc(append(slices.Clone(rec.GetVariants()), rec.GetCovers()...), func(v string) bool { return param.MPNKey(v) == part })
}

// DeleteDatasheet implements DatasheetStoreService. The references go after the record, so a sweep
// between the two writes still keeps what a record names.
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
	if err := s.records.Delete(ctx, id); err != nil {
		return nil, err
	}
	return &dsapi.DeleteDatasheetResponse{}, s.refs.Delete(ctx, req.GetName())
}

// Catalog answers the catalog of a stored datasheet by its id.
func (s *DatasheetStore) Catalog(ctx context.Context, id string) (*dsapi.StoredDatasheet, *dsapi.DocumentCatalog, error) {
	rec, err := s.get(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	b, err := s.read(ctx, rec.GetCatalog().GetHash())
	if err != nil {
		return nil, nil, err
	}
	cat, err := docparts.ParseCatalog(b)
	return rec, cat, err
}

// Document answers the doc-IR of the stored datasheet whose PDF hashes to id, joined from its
// parts, or nil when no datasheet of that id is stored. A server with no store answers nil.
func (s *DatasheetStore) Document(ctx context.Context, id string) (*docpb.Document, error) {
	if s.ready() != nil {
		return nil, nil
	}
	_, cat, err := s.Catalog(ctx, id)
	if errors.Is(err, service.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return docparts.Join(cat, func(h string) ([]byte, error) { return s.read(ctx, h) })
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
	_, cat, err := s.Catalog(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &dsapi.ListDatasheetPagesResponse{}
	for _, p := range cat.GetPages() {
		out.Pages = append(out.Pages, page(req.GetParent(), p))
	}
	return out, nil
}

func page(parent string, p *dsapi.DocumentPage) *dsapi.DatasheetPage {
	return &dsapi.DatasheetPage{
		Name:   fmt.Sprintf("%s/pages/%d", parent, p.GetNumber()),
		Number: p.GetNumber(),
		Part:   p.GetPart(),
		RawUri: PartsPath + p.GetPart().GetHash(),
	}
}

var pageName = regexp.MustCompile(`^(datasheets/[0-9a-f]{64})/pages/([1-9][0-9]*)$`)

// GetDatasheetPage implements DatasheetStoreService.
func (s *DatasheetStore) GetDatasheetPage(ctx context.Context, req *dsapi.GetDatasheetPageRequest) (*dsapi.DatasheetPage, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	m := pageName.FindStringSubmatch(req.GetName())
	if m == nil {
		return nil, fmt.Errorf("%w: %q is not datasheets/{datasheet}/pages/{page}", service.ErrInvalidArgument, req.GetName())
	}
	_, cat, err := s.Catalog(ctx, strings.TrimPrefix(m[1], "datasheets/"))
	if err != nil {
		return nil, err
	}
	for _, p := range cat.GetPages() {
		if fmt.Sprint(p.GetNumber()) == m[2] {
			return page(m[1], p), nil
		}
	}
	return nil, fmt.Errorf("%w: %s has %d pages", service.ErrNotFound, m[1], len(cat.GetPages()))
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
		return nil, fmt.Errorf("%w: %s was pushed without its PDF; its source is %s", service.ErrNotFound, rec.GetName(), orElse(rec.GetSourceUrl(), "not recorded"))
	}
	rc, err := s.uploads.Open(ctx, blobs.Hash(rec.GetContentHash()))
	if errors.Is(err, blobs.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: the uploads lost the PDF of %s", service.ErrNotFound, rec.GetName())
	}
	return rc, err
}

// Parts is the parts store, which a host serves under PartsPath.
func (s *DatasheetStore) Parts() service.PartStore { return s.parts }
