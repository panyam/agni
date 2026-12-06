package records_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/records/recordstest"
)

// clock is a time a test moves by hand.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

// Two servers share one store, each through its own handle, as two replicas do.
func twoServers(t *testing.T, c *clock) (a, b *records.Lease) {
	dir := t.TempDir()
	a = records.NewLease(recordstest.At(t, dir), "leases/poll", "a", time.Minute)
	b = records.NewLease(recordstest.At(t, dir), "leases/poll", "b", time.Minute)
	records.SetLeaseClock(a, c.now)
	records.SetLeaseClock(b, c.now)
	return a, b
}

func hold(t *testing.T, l *records.Lease) bool {
	t.Helper()
	ok, err := l.Hold(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// One server holds the lease and renews it, and the other skips while it does (agni issue 1827).
// Once the holder stops renewing, its time runs out and the other takes the lease.
func TestALeaseHasOneHolderUntilItsTimeRunsOut(t *testing.T) {
	c := &clock{t: time.Unix(1_000_000, 0)}
	a, b := twoServers(t, c)
	if !hold(t, a) {
		t.Fatal("a didn't take a lease no one held")
	}
	if hold(t, b) {
		t.Fatal("b took the lease a holds")
	}
	c.add(50 * time.Second)
	if !hold(t, a) {
		t.Fatal("a couldn't renew the lease it holds")
	}
	c.add(50 * time.Second)
	if hold(t, b) {
		t.Fatal("b took the lease within a minute of a renewing it")
	}
	c.add(11 * time.Second)
	if !hold(t, b) {
		t.Fatal("b didn't take the lease once a's time ran out")
	}
	if hold(t, a) {
		t.Fatal("a took the lease back while b holds it")
	}
}

// A server that releases the lease as it stops lets the next one take it at once.
func TestAReleasedLeaseIsFreeAtOnce(t *testing.T) {
	c := &clock{t: time.Unix(1_000_000, 0)}
	a, b := twoServers(t, c)
	if !hold(t, a) {
		t.Fatal("a didn't take a lease no one held")
	}
	if err := b.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	if hold(t, b) {
		t.Fatal("b's release freed a lease a holds")
	}
	if err := a.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !hold(t, b) {
		t.Fatal("b didn't take the lease a released")
	}
}

// Servers asking for a free lease at the same moment get it once between them.
func TestServersAskingAtOnceGetALeaseOnce(t *testing.T) {
	dir := t.TempDir()
	const n = 8
	var wg sync.WaitGroup
	got := make(chan string, n)
	for i := range n {
		l := records.NewLease(recordstest.At(t, dir), "leases/poll", string(rune('a'+i)), time.Minute)
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := l.Hold(context.Background())
			if err != nil {
				t.Error(err)
			}
			if ok {
				got <- "held"
			}
		}()
	}
	wg.Wait()
	close(got)
	if held := len(got); held != 1 {
		t.Fatalf("%d of %d servers hold the lease, want 1", held, n)
	}
}
