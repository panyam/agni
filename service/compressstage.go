package service

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/andybalholm/brotli"
)

// A CompressStage writes brotli copies with a fixed number of workers, each reusing one encoder for
// every job it takes (agni issue 2258). A brotli encoder at quality 5 sets up about 40 MB for a large
// input, so a fresh encoder per copy, four at once, made the pour board's parts allocate 2.4 GB and
// lifted the server's peak from 443 to about 670 MiB. The stage holds at most its workers' encoders,
// however many builds send it copies, and a worker drops its encoder when the queue drains, so an
// idle stage holds none. A pool kept for the life of the process held them live between builds and
// raised the live heap instead (reverted in 7642a59ec).
//
// goapplib#314 asks for the same stage in goapplib, for immutable.Cache's copies too.
type CompressStage struct {
	quality int
	jobs    chan compressJob
	once    sync.Once
	workers int
	// idle is how long a worker keeps its encoder with no job waiting.
	idle time.Duration
	stop chan struct{}
	wg   sync.WaitGroup
	// made counts the encoders the stage has set up, and held those alive now.
	made, held atomic.Int64
}

type compressJob struct {
	data  []byte
	reply chan compressResult
}

type compressResult struct {
	out []byte
	err error
}

// stageIdle is how long a worker keeps its encoder after its last job. On the pour board a chunk
// takes at most a few hundred milliseconds to pack between two copies.
const stageIdle = time.Second

// errStageClosed answers a job sent to a stage that has stopped.
var errStageClosed = errors.New("the compression stage has stopped")

// NewCompressStage returns a stage of workers brotli workers at quality. Fewer than one worker means
// one. Its workers start on the first job and stop at Close.
func NewCompressStage(workers, quality int) *CompressStage {
	return &CompressStage{quality: quality, workers: max(1, workers), idle: stageIdle, jobs: make(chan compressJob), stop: make(chan struct{})}
}

// Workers is how many encoders the stage may hold at once.
func (s *CompressStage) Workers() int { return s.workers }

// Compress answers data's brotli copy, waiting for a worker. It answers ctx's error if ctx ends first,
// and errStageClosed after Close.
func (s *CompressStage) Compress(ctx context.Context, data []byte) ([]byte, error) {
	s.once.Do(s.start)
	job := compressJob{data: data, reply: make(chan compressResult, 1)}
	select {
	case s.jobs <- job:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.stop:
		return nil, errStageClosed
	}
	select {
	case r := <-job.reply:
		return r.out, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close stops the workers and waits for them. A Compress after it answers errStageClosed.
func (s *CompressStage) Close() {
	s.once.Do(func() {})
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
	s.wg.Wait()
}

func (s *CompressStage) start() {
	for range s.workers {
		s.wg.Add(1)
		go s.work()
	}
}

// work takes jobs until the stage stops. It sets up an encoder for the first job after an idle
// spell, reuses it while jobs keep coming, and drops it once none has come for s.idle. A build sends
// a copy, then packs its next chunk before the next copy, so the queue empties between jobs and a
// worker that dropped at once would never reuse.
func (s *CompressStage) work() {
	defer s.wg.Done()
	var enc *brotli.Writer
	var buf bytes.Buffer
	drop := func() {
		if enc != nil {
			enc = nil
			buf = bytes.Buffer{}
			s.held.Add(-1)
		}
	}
	defer drop()
	for {
		var job compressJob
		idle := time.NewTimer(s.idle)
		select {
		case job = <-s.jobs:
		case <-s.stop:
			idle.Stop()
			return
		case <-idle.C:
			drop()
			select {
			case job = <-s.jobs:
			case <-s.stop:
				return
			}
		}
		idle.Stop()
		buf.Reset()
		if enc == nil {
			enc = brotli.NewWriterLevel(&buf, s.quality)
			s.made.Add(1)
			s.held.Add(1)
		} else {
			enc.Reset(&buf)
		}
		_, err := enc.Write(job.data)
		if err == nil {
			err = enc.Close()
		}
		job.reply <- compressResult{out: bytes.Clone(buf.Bytes()), err: err}
	}
}
