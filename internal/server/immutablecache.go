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
// first request's timing breakdown.
func newImmutableCache(max int64) *immutable.Cache {
	return immutable.New(immutable.Options{
		MaxBytes:    max,
		Encoders:    []immutable.Encoder{immutable.Brotli(brotliQuality, 0)},
		DropHeaders: []string{TimingHeader},
	})
}

// NewAnswerCache is the cache API.Register wraps DesignViewService in when API.AnswerCache is nil. A
// host that reports what the cache holds (agni issue 2207) makes it here and hands it to the API.
func NewAnswerCache() *immutable.Cache { return newImmutableCache(immutableCacheBytes) }

// AnswerEncoder is the encoder the answer cache writes its brotli copies with: "br" at
// AnswerQuality. A host that shares a stage with the cache puts it on that stage.
func AnswerEncoder() compress.Encoder { return compress.Brotli(brotliQuality, 0) }

// AnswerQuality is the brotli quality of the answer cache's copies, for a host that would write
// other copies with the same encoder when their quality matches.
const AnswerQuality = brotliQuality

// NewAnswerCacheOn is NewAnswerCache compressing its brotli copies on stage, which the host shares
// with the parts' copies, so the two hold no more encoders between them than stage's workers
// (goapplib#314). stage must hold AnswerEncoder. The cache offers only that "br", so another
// encoder on the stage, such as the parts' at a slower level (agni issue 2279), never reaches a
// browser as a Content-Encoding.
func NewAnswerCacheOn(stage *compress.Stage) *immutable.Cache {
	return immutable.New(immutable.Options{MaxBytes: immutableCacheBytes, Stage: stage, Encodings: []string{AnswerEncoder().Name}, DropHeaders: []string{TimingHeader}})
}

// immutableCacheBytes is how much the cache holds, enough for Jetson's shown layers about a hundred
// times over at 2.7 MB each.
const immutableCacheBytes = 256 << 20

// brotliQuality is the quality the brotli copies are compressed at. On Jetson's shown layers, 7.5 MB
// raw and 3.3 MB at gzip's fastest level, quality 5 wrote 2.5 MB in 168 ms, and quality 9 wrote the
// same in 644 ms. On the synthetic ten-layer board from tools/pourboard, its inner layers went from
// 4.3 MB at gzip's fastest level to 0.46 MB in 56 ms.
const brotliQuality = 5
