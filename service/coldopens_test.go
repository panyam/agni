package service

import (
	"context"
	"sync"
	"testing"
	"time"
)

// blockingBuild is a cache build that says when it starts and waits to be let go.
type blockingBuild struct {
	started chan string
	finish  chan struct{}
}

func newBlockingBuild() *blockingBuild {
	return &blockingBuild{started: make(chan string, 8), finish: make(chan struct{})}
}

func (b *blockingBuild) of(key string) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		b.started <- key
		select {
		case <-b.finish:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return key, nil
	}
}

// startedWithin collects the builds that start within d.
func (b *blockingBuild) startedWithin(d time.Duration) []string {
	var got []string
	deadline := time.After(d)
	for {
		select {
		case k := <-b.started:
			got = append(got, k)
		case <-deadline:
			return got
		}
	}
}

func readAll(t *testing.T, c *DesignCache, b *blockingBuild, keys ...string) *sync.WaitGroup {
	t.Helper()
	var wg sync.WaitGroup
	for _, k := range keys {
		wg.Go(func() {
			if _, err := c.get(t.Context(), k, b.of(k)); err != nil {
				t.Errorf("read %q: %v", k, err)
			}
		})
	}
	return &wg
}

func TestColdOpensReadOneDesignAtATime(t *testing.T) {
	for _, tc := range []struct {
		slots, want int
	}{{1, 1}, {2, 2}, {0, 2}} {
		c := NewDesignCache(10).WithColdOpens(tc.slots)
		b := newBlockingBuild()
		wg := readAll(t, c, b, "design\x00mount://a/a.net", "design\x00mount://b/b.net")
		if got := b.startedWithin(100 * time.Millisecond); len(got) != tc.want {
			t.Errorf("--cold-opens %d: %d reads started at once (%v), want %d", tc.slots, len(got), got, tc.want)
		}
		close(b.finish)
		wg.Wait()
	}
}

func TestReadsOfOneColdDesignShareItsSlot(t *testing.T) {
	c := NewDesignCache(10).WithColdOpens(1)
	b := newBlockingBuild()
	wg := readAll(t, c, b, "design\x00mount://a/a.net", "geometry\x00mount://a/a.net")
	if got := b.startedWithin(100 * time.Millisecond); len(got) != 2 {
		t.Errorf("%d of one design's reads started at once (%v), want both", len(got), got)
	}
	close(b.finish)
	wg.Wait()
}

func TestAReadInsideABuildTakesNoSecondSlot(t *testing.T) {
	c := NewDesignCache(10).WithColdOpens(1)
	done := make(chan error, 1)
	go func() {
		_, err := c.get(t.Context(), "model\x00mount://a/a.net", func(ctx context.Context) (any, error) {
			return c.get(ctx, "board\x00mount://a/a.kicad_pcb", func(context.Context) (any, error) { return "board", nil })
		})
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a model reading its board under --cold-opens 1 never finished")
	}
}

// A read holding a slot needs a design another read is queued for. If the queued read had claimed
// the design's entry before its slot, each would wait on the other.
func TestAQueuedReadClaimsNoDesignBeforeItsSlot(t *testing.T) {
	c := NewDesignCache(10).WithColdOpens(1)
	queued := make(chan struct{})
	done := make(chan error, 2)
	go func() {
		_, err := c.get(t.Context(), "model\x00mount://a/a.net", func(ctx context.Context) (any, error) {
			close(queued)
			time.Sleep(50 * time.Millisecond)
			return c.get(ctx, "design\x00mount://b/b.net", func(context.Context) (any, error) { return "b", nil })
		})
		done <- err
	}()
	go func() {
		<-queued
		_, err := c.get(t.Context(), "design\x00mount://b/b.net", func(context.Context) (any, error) { return "b", nil })
		done <- err
	}()
	for range 2 {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("two reads waited on each other under --cold-opens 1")
		}
	}
}

func TestAReadQueuedForASlotStopsWithItsRequest(t *testing.T) {
	c := NewDesignCache(10).WithColdOpens(1)
	b := newBlockingBuild()
	wg := readAll(t, c, b, "design\x00mount://a/a.net")
	<-b.started
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.get(ctx, "design\x00mount://b/b.net", b.of("b")); err == nil {
		t.Error("a read queued behind another design finished with no slot")
	}
	close(b.finish)
	wg.Wait()
}
