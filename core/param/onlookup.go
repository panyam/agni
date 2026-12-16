package param

import (
	"context"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// OnLookup is a Remote over a corpus that answers at once, such as a datasheet service agni started
// over a folder on this machine, or a corpus snapshot already in memory (agni issues 2523, 2542). Its
// Lookup fetches a part it was not told to prefetch. So a read can class a part before any model
// prefetches, as it did when agni read the folder itself.
type OnLookup struct{ *Remote }

// AnswersOnLookup marks OnLookup as Immediate.
func (l OnLookup) AnswersOnLookup() {}

// Lookup fetches mpn when it was not prefetched, then answers as Remote does. A failed fetch answers
// nil here, and the model's own Prefetch asks again and reports it.
func (l OnLookup) Lookup(mpn string) *parampb.PartSpec {
	_ = l.Prefetch(context.Background(), []string{mpn})
	return l.Remote.Lookup(mpn)
}

// Candidates fetches as Lookup does, then answers every maker's entry for the part number (agni issue
// 2503). Without it the embedded Remote's would answer only what was prefetched, and a read would
// find no entry for a part Lookup finds.
func (l OnLookup) Candidates(mpn string) []*parampb.PartSpec {
	_ = l.Prefetch(context.Background(), []string{mpn})
	return l.Remote.Candidates(mpn)
}

var _ Immediate = OnLookup{}
