package param

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// IndexFile is the corpus's listing of documents, one row per document (agni issue 2516). The corpus
// tooling writes it, and its keys are Datasheet's field names. LoadSet never reads it as a spec.
const IndexFile = "index.yaml"

// Listing answers which documents a corpus holds, and so which datasheet covers a part.
type Listing interface {
	// Datasheets returns every row, read fresh, so a new row needs no restart. A corpus with no
	// listing has no rows. A listing that cannot be read or parsed is an error.
	Datasheets(ctx context.Context) ([]*parampb.Datasheet, error)
}

// IndexListing is a Listing over a corpus's index.yaml. With a mount name it sets each row's document
// to the PDF's mount URI. Without one a row's document is its source_url, so a server that holds no
// PDFs still names where to read the sheet.
type IndexListing struct {
	fsys  fs.FS
	mount string
}

// NewIndexListing reads index.yaml from fsys on every call. mount names the mount that holds the
// corpus's PDFs, or is empty when the server mounts none.
func NewIndexListing(fsys fs.FS, mount string) *IndexListing {
	return &IndexListing{fsys: fsys, mount: mount}
}

// Datasheets parses index.yaml's documents. Keys Datasheet lacks, such as download_method, are
// skipped. A row with no pdf is an error, since pdf names the row.
func (l *IndexListing) Datasheets(context.Context) ([]*parampb.Datasheet, error) {
	data, err := fs.ReadFile(l.fsys, IndexFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", IndexFile, err)
	}
	out, err := ParseIndex(data)
	if err != nil {
		return nil, err
	}
	for _, d := range out {
		d.Document = d.GetSourceUrl()
		if l.mount != "" {
			d.Document = "mount://" + l.mount + "/" + path.Clean(d.GetPdf())
		}
	}
	return out, nil
}

// ParseIndex parses an index.yaml's documents, so a writer can refuse a listing the readers could
// not parse. A row with no pdf is an error. No row's document is set.
func ParseIndex(data []byte) ([]*parampb.Datasheet, error) {
	var doc struct {
		Documents []map[string]any `yaml:"documents"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", IndexFile, err)
	}
	read := protojson.UnmarshalOptions{DiscardUnknown: true}
	out := make([]*parampb.Datasheet, 0, len(doc.Documents))
	for i, row := range doc.Documents {
		js, err := json.Marshal(row)
		if err != nil {
			return nil, fmt.Errorf("%s: document %d: %w", IndexFile, i+1, err)
		}
		d := &parampb.Datasheet{}
		if err := read.Unmarshal(js, d); err != nil {
			return nil, fmt.Errorf("%s: document %d: %w", IndexFile, i+1, err)
		}
		if d.GetPdf() == "" {
			return nil, fmt.Errorf("%s: document %d has no pdf", IndexFile, i+1)
		}
		out = append(out, d)
	}
	return out, nil
}

// ListedFor returns the rows that list mpn among their variants, matched by MPNKey. A row's covers
// never match, since a near-miss part number is a different part.
func ListedFor(rows []*parampb.Datasheet, mpn string) []*parampb.Datasheet {
	k := MPNKey(mpn)
	if k == "" {
		return nil
	}
	var out []*parampb.Datasheet
	for _, d := range rows {
		for _, v := range d.GetVariants() {
			if MPNKey(v) == k {
				out = append(out, d)
				break
			}
		}
	}
	return out
}

// DocumentsFor returns the document to read for each MPN the listing has a row for, keyed by MPNKey.
// A row whose kind is datasheet comes before an erratum or an application note, then the listing's
// order. An MPN whose rows name no document is absent.
func DocumentsFor(ctx context.Context, l Listing, mpns []string) (map[string]string, error) {
	out := map[string]string{}
	if l == nil {
		return out, nil
	}
	rows, err := l.Datasheets(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range mpns {
		k := MPNKey(m)
		if _, done := out[k]; done || k == "" {
			continue
		}
		var first string
		for _, d := range ListedFor(rows, m) {
			if d.GetDocument() == "" {
				continue
			}
			if d.GetKind() == "datasheet" {
				first = d.GetDocument()
				break
			}
			if first == "" {
				first = d.GetDocument()
			}
		}
		if first != "" {
			out[k] = first
		}
	}
	return out, nil
}

// Listed is a Resolver over published specs and a listing (agni issue 2516). It derives nothing. A
// pair the specs answer is RESOLUTION_SOURCE_CACHE. A pair they do not answer, for a part the listing
// has a document for, needs a person and names that document. Every other pair is unresolved. So a
// read server that holds no doc-IR still tells a run which sheet a missing value is in.
type Listed struct {
	Fetcher
	Listing Listing
}

var _ Resolver = Listed{}

// Resolve answers from the published specs, then names the listed document for each pair they miss.
func (l Listed) Resolve(ctx context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
	specs, gen, res, err := ResolveStored(ctx, l.Fetcher, mpns, symbols)
	if err != nil {
		return nil, 0, nil, err
	}
	docs, err := DocumentsFor(ctx, l.Listing, mpns)
	if err != nil {
		return nil, 0, nil, err
	}
	for _, r := range res {
		if r.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED {
			continue
		}
		if doc := docs[MPNKey(r.GetMpn())]; doc != "" {
			r.Source, r.Document = parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, doc
		}
	}
	return specs, gen, res, nil
}

// CheckListing refuses rows a corpus could not key: a row with no pdf, or two rows naming the same
// pdf as cleaned paths.
func CheckListing(rows []*parampb.Datasheet) error {
	seen := map[string]bool{}
	for i, d := range rows {
		if d.GetPdf() == "" {
			return fmt.Errorf("row %d has no pdf", i+1)
		}
		k := path.Clean(d.GetPdf())
		if seen[k] {
			return fmt.Errorf("row %d: %s is listed twice", i+1, d.GetPdf())
		}
		seen[k] = true
	}
	return nil
}

// MarshalIndex writes rows as an index.yaml, the form IndexListing reads and the corpus tooling
// writes, so ParseIndex reads back the same rows. A row's document is left out, since a server sets
// it from its own mounts.
func MarshalIndex(rows []*parampb.Datasheet) ([]byte, error) {
	write := protojson.MarshalOptions{UseProtoNames: true}
	docs := make([]map[string]any, 0, len(rows))
	for i, d := range rows {
		bare := proto.Clone(d).(*parampb.Datasheet)
		bare.Document = ""
		js, err := write.Marshal(bare)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
		var row map[string]any
		if err := json.Unmarshal(js, &row); err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
		docs = append(docs, row)
	}
	return yaml.Marshal(struct {
		Version   int              `yaml:"version"`
		Documents []map[string]any `yaml:"documents"`
	}{Version: 1, Documents: docs})
}
