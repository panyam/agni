package service

import (
	"context"
	"errors"
	"testing"
	"time"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/goapplib/storage/mounts"
)

// meetingLoader's netlist read waits for its board read to start, so it answers only when the two
// reads overlap.
type meetingLoader struct {
	boardStarted chan struct{}
	boardErr     error
}

func (l *meetingLoader) Design(ctx context.Context, _ mounts.URI, _ ...ReadOption) (*ir.Design, error) {
	select {
	case <-l.boardStarted:
		return &ir.Design{}, nil
	case <-time.After(5 * time.Second):
		return nil, errors.New("the board read never started while the netlist was read")
	}
}

func (l *meetingLoader) Board(context.Context, mounts.URI) (*geom.BoardGeometry, error) {
	close(l.boardStarted)
	return &geom.BoardGeometry{}, l.boardErr
}

// A model's netlist and board are read at the same time (agni issue 2040).
func TestAModelReadsItsNetlistAndBoardAtOnce(t *testing.T) {
	l := &meetingLoader{boardStarted: make(chan struct{})}
	m, err := BuildModelTier(context.Background(), l, mounts.URI{}, mounts.URI{}, nil, ReadBoard)
	if err != nil {
		t.Fatal(err)
	}
	if !m.HasBoard() {
		t.Error("the model has no board")
	}
}

// A board that fails to read fails the model, after the netlist read.
func TestAModelReportsItsBoardsReadError(t *testing.T) {
	l := &meetingLoader{boardStarted: make(chan struct{}), boardErr: errors.New("bad board")}
	if _, err := BuildModelTier(context.Background(), l, mounts.URI{}, mounts.URI{}, nil, ReadBoard); err == nil {
		t.Error("a board that failed to read built a model")
	}
}
