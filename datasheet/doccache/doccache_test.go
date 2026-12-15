package doccache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"google.golang.org/protobuf/proto"

	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
)

func docOf(title string) *docpb.Document {
	return &docpb.Document{Title: title, Pages: []*docpb.Page{{Number: 1}}}
}

// Two editors asking for one document get one parse and the same copy.
func TestASecondGetSharesTheFirstParse(t *testing.T) {
	c := New(DefaultBytes)
	var fills int
	fill := func() (*docpb.Document, error) { fills++; return docOf("LM1117"), nil }
	a, err := c.Get("k", fill)
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.Get("k", fill)
	if err != nil {
		t.Fatal(err)
	}
	if fills != 1 || a != b {
		t.Errorf("two Gets: %d fills, same copy %v; want 1 fill and one copy", fills, a == b)
	}
	if h, m, _ := c.Stats(); h != 1 || m != 1 {
		t.Errorf("stats = %d hits, %d misses; want 1 and 1", h, m)
	}
}

// Editors who open a datasheet at once wait on one parse rather than each running their own.
func TestConcurrentGetsShareOneFill(t *testing.T) {
	c := New(DefaultBytes)
	var fills atomic.Int32
	release := make(chan struct{})
	fill := func() (*docpb.Document, error) { fills.Add(1); <-release; return docOf("x"), nil }
	var wg sync.WaitGroup
	got := make([]*docpb.Document, 8)
	for i := range got {
		wg.Add(1)
		go func() { defer wg.Done(); got[i], _ = c.Get("k", fill) }()
	}
	for fills.Load() == 0 {
	}
	close(release)
	wg.Wait()
	if n := fills.Load(); n != 1 {
		t.Errorf("%d fills for 8 concurrent Gets; want 1", n)
	}
	for i, d := range got {
		if d != got[0] {
			t.Errorf("Get %d returned another copy", i)
		}
	}
}

// A failed or empty load is not kept, so the next request tries again.
func TestAFailedFillIsNotKept(t *testing.T) {
	c := New(DefaultBytes)
	if _, err := c.Get("k", func() (*docpb.Document, error) { return nil, errors.New("parts store down") }); err == nil {
		t.Fatal("the fill's error was lost")
	}
	if d, _ := c.Get("none", func() (*docpb.Document, error) { return nil, nil }); d != nil {
		t.Fatal("an empty fill answered a document")
	}
	var fills int
	for range 2 {
		if _, err := c.Get("k", func() (*docpb.Document, error) { fills++; return docOf("x"), nil }); err != nil {
			t.Fatal(err)
		}
	}
	if fills != 1 {
		t.Errorf("after a failure, two Gets made %d fills; want 1", fills)
	}
	if _, _, b := c.Stats(); b != int64(proto.Size(docOf("x"))) {
		t.Errorf("kept %d bytes; want only the one good document", b)
	}
}

// The cache stays under its budget by dropping the document read longest ago.
func TestTheBudgetDropsTheLeastRecentlyRead(t *testing.T) {
	one := int64(proto.Size(docOf("doc-0")))
	c := New(2 * one)
	fills := map[string]int{}
	get := func(k string) {
		if _, err := c.Get(k, func() (*docpb.Document, error) { fills[k]++; return docOf(k), nil }); err != nil {
			t.Fatal(err)
		}
	}
	get("doc-0")
	get("doc-1")
	get("doc-0") // doc-1 is now the least recently read
	get("doc-2") // past the budget: doc-1 goes
	get("doc-0")
	get("doc-1")
	if fills["doc-0"] != 1 || fills["doc-1"] != 2 {
		t.Errorf("fills = %v; want doc-0 kept (1) and doc-1 dropped and read again (2)", fills)
	}
	if _, _, b := c.Stats(); b > 2*one {
		t.Errorf("kept %d bytes over a budget of %d", b, 2*one)
	}
}

// No cache, or a zero budget, loads every time.
func TestNoBudgetKeepsNothing(t *testing.T) {
	for _, c := range []*Cache{nil, New(0)} {
		var fills int
		for range 2 {
			if _, err := c.Get("k", func() (*docpb.Document, error) { fills++; return docOf("x"), nil }); err != nil {
				t.Fatal(err)
			}
		}
		if fills != 2 {
			t.Errorf("%v: %d fills for 2 Gets; want 2", c, fills)
		}
	}
}

// A page pushed or replaced changes a pushed datasheet's key, and two sources of one byte string
// never share one.
func TestKeysFollowTheContent(t *testing.T) {
	a := PartsKey("pushed", "ab12", []string{"p1", "p2"})
	for _, other := range []string{
		PartsKey("pushed", "ab12", []string{"p1", "p2", "p3"}),
		PartsKey("pushed", "ab12", []string{"p1", "p9"}),
		PartsKey("pushed", "ab12", []string{"p1p2"}),
		PartsKey("pushed", "cd34", []string{"p1", "p2"}),
	} {
		if other == a {
			t.Errorf("%s matches a different set of parts", other)
		}
	}
	if BytesKey("corpus", []byte("x")) == BytesKey("sibling", []byte("x")) {
		t.Error("two kinds of source share a key")
	}
	once, again := BytesKey("corpus", []byte("x")), BytesKey("corpus", append([]byte{}, 'x'))
	if once != again {
		t.Error("one content has two keys")
	}
}
