package service

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/readers/formats"
)

// boardHost is sizedLoader with a board, read from a file in files so the cache can tell when it
// changes.
type boardHost struct {
	*sizedLoader
	files fstest.MapFS
	board *geom.BoardGeometry
}

func (l *boardHost) Board(ctx context.Context, _ mounts.URI) (*geom.BoardGeometry, error) {
	if _, err := LoaderIn(ctx, &formats.Loader{FS: l.files}).ReadFile("b"); err != nil {
		return nil, err
	}
	return proto.Clone(l.board).(*geom.BoardGeometry), nil
}

// copyCounter is a CachingLoader that counts the copies of the board it hands out.
type copyCounter struct {
	*CachingLoader
	copies int
}

func (c *copyCounter) Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	c.copies++
	return c.CachingLoader.Board(ctx, uri)
}

func newBoardHost() *boardHost {
	return &boardHost{
		sizedLoader: &sizedLoader{input: 1, design: sizedDesign(1 << 10)},
		files:       fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}},
		board:       &geom.BoardGeometry{DesignRef: strings.Repeat("b", 100<<10)},
	}
}

// A model reads the board the cache keeps, and no copy of it, so a server holds a board once (agni
// issue 2195). The budget then counts the model's indexes over the board and not a second board.
func TestAModelSharesTheBoardTheCacheKeeps(t *testing.T) {
	host := newBoardHost()
	l := &copyCounter{CachingLoader: NewCachingLoader(host, NewDesignCache(10).WithBudget(1<<30))}
	uri := mounts.URI{Mount: "m", Path: "d.kicad_sch"}
	b, err := buildModelEntry(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, ReadBoard, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !b.model.HasBoard() {
		t.Fatal("the model has no board, so nothing below was checked")
	}
	if l.copies != 0 {
		t.Errorf("building the model copied the board %d times, want none", l.copies)
	}
	if b.boardCopy != 0 {
		t.Errorf("the model's entry counts a %d byte board copy, want none", b.boardCopy)
	}
	for _, h := range l.Cache().HeldByKind() {
		if h.Kind == modelBoardCopy {
			t.Errorf("the cache holds %+v, want no copy of the board", h)
		}
	}
	shared, _ := modelSize{design: int64(proto.Size(host.design)), board: int64(proto.Size(host.board)), shared: true}.heap()
	if b.bytes != shared {
		t.Errorf("the model's entry holds %d bytes by estimate, want %d for the design and its indexes over the board", b.bytes, shared)
	}
}

// The model's entry still goes stale when its board file changes, though the model took the kept
// board rather than reading it.
func TestAModelOverTheKeptBoardGoesStaleWithIt(t *testing.T) {
	host := newBoardHost()
	l := NewCachingLoader(host, NewDesignCache(10).WithBudget(1<<30))
	uri := mounts.URI{Mount: "m", Path: "d.kicad_sch"}
	first, err := buildModelEntry(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, ReadBoard, nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := buildModelEntry(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, ReadBoard, nil)
	if err != nil {
		t.Fatal(err)
	}
	if again != first {
		t.Fatal("an unchanged design built its model again, so the check below proves nothing")
	}
	host.files["b"] = &fstest.MapFile{Data: []byte("bb"), ModTime: time.Unix(2, 0)}
	after, err := buildModelEntry(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, ReadBoard, nil)
	if err != nil {
		t.Fatal(err)
	}
	if after == first {
		t.Error("the board file changed and the cache answered the old model")
	}
}
