package param

import (
	"context"
	"errors"
	"strings"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Listing answers which documents a corpus holds, and so which datasheet covers a part.
type Listing interface {
	// Datasheets returns every row, read fresh, so a new row needs no restart. A corpus with no
	// listing has no rows. A listing that cannot be read or parsed is an error.
	Datasheets(ctx context.Context) ([]*parampb.Datasheet, error)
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
// List lists the Fetcher's corpus when it is a Lister.
func (l Listed) List(ctx context.Context) ([]*parampb.PartSpec, uint64, error) {
	lister, ok := l.Fetcher.(Lister)
	if !ok {
		return nil, 0, ErrNotListable
	}
	return lister.List(ctx)
}

// ErrNotListable is List's error for a corpus that cannot be listed whole.
var ErrNotListable = errors.New("this corpus cannot be listed whole")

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

// DocumentTitle is the citation a listed datasheet earns, SourceDoc.title as its field asks for: the
// vendor's literature number and the date the sheet says it was revised, then its title, such as
// "74589, revised 27-Aug-2018: SiC431 3 V to 24 V Input". A row that gives neither a number nor a
// date names no revision, so it gives "" and the citation says the revision is unrecorded rather
// than borrowing the title (agni issue 290).
func DocumentTitle(row *parampb.Datasheet) string {
	var id []string
	if n := strings.TrimSpace(row.GetDocNumber()); n != "" {
		id = append(id, n)
	}
	switch {
	case strings.TrimSpace(row.GetRevised()) != "":
		id = append(id, "revised "+strings.TrimSpace(row.GetRevised()))
	case strings.TrimSpace(row.GetPublished()) != "":
		id = append(id, "published "+strings.TrimSpace(row.GetPublished()))
	}
	if len(id) == 0 {
		return ""
	}
	out := strings.Join(id, ", ")
	if t := strings.TrimSpace(row.GetTitle()); t != "" {
		out += ": " + t
	}
	return out
}
