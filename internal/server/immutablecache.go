package server

import (
	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/immutable"
)

// newImmutableCache keeps the bytes of GET answers their handler marked immutable, through
// goapplib's immutable cache (agni issues 2044 and 2159). A board's layers are the large case. Their
// URL names their content, so the next browser asking for the same URL gets the same bytes with no
// work. The first browser gets the handler's own answer, gzip at its fastest level, and the cache
// compresses a brotli copy once in the background for the browsers after it. Neither copy keeps the
// first request's timing breakdown. The copies go through stage, or with a nil stage through one of
// the cache's own with one worker.
func newImmutableCache(max int64, stage *compress.Stage) *immutable.Cache {
	opts := immutable.Options{MaxBytes: max, Stage: stage, DropHeaders: []string{TimingHeader}}
	if stage == nil {
		opts.Encoders = []immutable.Encoder{AnswerEncoder()}
	} else {
		// Only "br": another encoder on a shared stage, such as the parts' at a slower level, never
		// reaches a browser as a Content-Encoding (agni issue 2279).
		opts.Encodings = []string{AnswerEncoder().Name}
	}
	return immutable.New(opts)
}

// NewAnswerCache is the cache API.Register wraps DesignViewService in when API.AnswerCache is nil. A
// host that reports what the cache holds (agni issue 2207) makes it here and hands it to the API.
// stage compresses the cache's brotli copies, so a host can share one with the parts' copies and
// bound every encoder the server holds (agni issue 2258). It needs AnswerEncoder, or an encoder
// named "br" like it, among its encoders. A nil stage gives the cache one of its own.
func NewAnswerCache(stage *compress.Stage) *immutable.Cache {
	return newImmutableCache(immutableCacheBytes, stage)
}

// AnswerEncoder is the brotli encoding the cache's copies are written in: brotliQuality over a
// 256 KiB window. At brotli's own window, 4 MiB, an encoder sets up about 150 MiB to compress a
// 4 MiB board layer, and over 256 KiB about 14 MiB (agni issue 2258).
func AnswerEncoder() compress.Encoder { return compress.Brotli(brotliQuality, brotliWindow) }

// AnswerQuality is the brotli quality of the answer cache's copies, for a host that writes other
// copies with AnswerEncoder when their quality matches.
const AnswerQuality = brotliQuality

// brotliWindow is the base-2 log of AnswerEncoder's window.
const brotliWindow = 18

// immutableCacheBytes is how much the cache holds, enough for Jetson's shown layers about a hundred
// times over at 2.7 MB each.
const immutableCacheBytes = 256 << 20

// brotliQuality is the quality the brotli copies are compressed at. On Jetson's shown layers, 7.5 MB
// raw and 3.3 MB at gzip's fastest level, quality 5 wrote 2.5 MB in 168 ms, and quality 9 wrote the
// same in 644 ms. On the synthetic ten-layer board from tools/pourboard, its inner layers went from
// 4.3 MB at gzip's fastest level to 0.46 MB in 56 ms.
const brotliQuality = 5
