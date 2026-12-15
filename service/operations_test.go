package service

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// fakeRecords is a records store in memory, standing in for --store's.
type fakeRecords struct {
	mu sync.Mutex
	m  map[string][]byte
}

func (f *fakeRecords) Get(_ context.Context, key string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.m[key]
	if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

func (f *fakeRecords) Put(_ context.Context, key string, b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.m[key] = b
	return nil
}

func (f *fakeRecords) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.m[key]; !ok {
		return ErrNotFound
	}
	delete(f.m, key)
	return nil
}

func (f *fakeRecords) List(_ context.Context, _ string) ([]RecordEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []RecordEntry
	for k := range f.m {
		out = append(out, RecordEntry{Name: k})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// An operation store keeps operations by name, in memory or in --store's records, and the service
// lists them newest first, filtered by design and state, a page at a time (agni issue 2318).
func TestOperationsListAndFilter(t *testing.T) {
	for name, store := range map[string]OperationStore{"memory": NewMemoryOperations(), "records": OperationsIn(&fakeRecords{m: map[string][]byte{}})} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			now := time.Unix(1000, 0)
			var names []string
			for i, c := range []struct {
				design string
				state  webapi.OperationState
			}{{"designs/a", webapi.OperationState_OPERATION_STATE_DONE}, {"designs/b", webapi.OperationState_OPERATION_STATE_FAILED}, {"designs/a", webapi.OperationState_OPERATION_STATE_RUNNING}} {
				op := &webapi.Operation{Name: newOperationName(now.Add(time.Duration(i) * time.Second)), Design: c.design, State: c.state}
				if err := store.Put(ctx, op); err != nil {
					t.Fatal(err)
				}
				names = append(names, op.GetName())
			}
			svc := NewOperationService(store)
			got, err := svc.GetOperation(ctx, &webapi.GetOperationRequest{Name: names[1]})
			if err != nil || got.GetDesign() != "designs/b" {
				t.Fatalf("GetOperation = %v, %v; want designs/b's", got, err)
			}
			if _, err := svc.GetOperation(ctx, &webapi.GetOperationRequest{Name: "operations/nope"}); !errors.Is(err, ErrNotFound) {
				t.Errorf("an unknown operation = %v; want ErrNotFound", err)
			}
			list := func(filter string, size int32) []string {
				t.Helper()
				var out []string
				token := ""
				for {
					resp, err := svc.ListOperations(ctx, &webapi.ListOperationsRequest{Filter: filter, PageSize: size, PageToken: token})
					if err != nil {
						t.Fatal(err)
					}
					for _, op := range resp.GetOperations() {
						out = append(out, op.GetName())
					}
					if token = resp.GetNextPageToken(); token == "" {
						return out
					}
				}
			}
			if got := list("", 1); len(got) != 3 || got[0] != names[2] || got[2] != names[0] {
				t.Errorf("every operation, a page of one at a time = %v; want all three newest first", got)
			}
			if got := list(`design = "designs/a"`, 0); len(got) != 2 {
				t.Errorf("designs/a's = %v; want two", got)
			}
			if got := list(`design = "designs/a" AND state = RUNNING`, 0); len(got) != 1 || got[0] != names[2] {
				t.Errorf("designs/a's running = %v; want the last", got)
			}
			sheet := &webapi.Operation{Name: newOperationName(now.Add(time.Hour)), Kind: "prepare-datasheet", Datasheet: "datasheets/ab12", State: webapi.OperationState_OPERATION_STATE_RUNNING}
			if err := store.Put(ctx, sheet); err != nil {
				t.Fatal(err)
			}
			if got := list(`datasheet = "datasheets/ab12" AND state = RUNNING`, 0); len(got) != 1 || got[0] != sheet.GetName() {
				t.Errorf("datasheets/ab12's running = %v; want the datasheet's operation alone", got)
			}
			if got := list(`datasheet = "datasheets/cd34"`, 0); len(got) != 0 {
				t.Errorf("another datasheet's = %v; want none", got)
			}
			if _, err := svc.ListOperations(ctx, &webapi.ListOperationsRequest{Filter: "owner = me"}); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("a filter it can't read = %v; want ErrInvalidArgument", err)
			}
		})
	}
}

// WaitOperation answers once another writer finishes the operation, and as it stands when its
// timeout passes first.
func TestWaitOperationAnswersWhenTheOperationFinishes(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryOperations()
	op := &webapi.Operation{Name: newOperationName(time.Now()), Design: "designs/a", State: webapi.OperationState_OPERATION_STATE_RUNNING}
	if err := store.Put(ctx, op); err != nil {
		t.Fatal(err)
	}
	svc := NewOperationService(store)
	svc.poll = 10 * time.Millisecond
	got, err := svc.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName(), TimeoutMs: 50})
	if err != nil || got.GetState() != webapi.OperationState_OPERATION_STATE_RUNNING {
		t.Fatalf("a wait that times out = %v, %v; want the running operation", got, err)
	}
	go func() {
		time.Sleep(30 * time.Millisecond)
		done := &webapi.Operation{Name: op.GetName(), Design: "designs/a", State: webapi.OperationState_OPERATION_STATE_DONE}
		_ = store.Put(ctx, done)
	}()
	got, err = svc.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName(), TimeoutMs: 5000})
	if err != nil || got.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Errorf("a wait another writer finished = %v, %v; want it done", got, err)
	}
}

// ExpireOperations removes finished operations past their retention, and keeps running ones and
// recent ones.
func TestExpireOperationsKeepsWhatIsRecentOrRunning(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryOperations()
	now := time.Unix(10_000_000, 0)
	put := func(name string, state webapi.OperationState, doneAgo time.Duration) {
		op := &webapi.Operation{Name: name, State: state}
		if doneAgo > 0 {
			op.DoneTime = timestamppb.New(now.Add(-doneAgo))
		}
		if err := store.Put(ctx, op); err != nil {
			t.Fatal(err)
		}
	}
	put("operations/old", webapi.OperationState_OPERATION_STATE_DONE, 8*24*time.Hour)
	put("operations/recent", webapi.OperationState_OPERATION_STATE_FAILED, time.Hour)
	put("operations/running", webapi.OperationState_OPERATION_STATE_RUNNING, 0)
	n, err := ExpireOperations(ctx, store, now, OperationRetention)
	if err != nil || n != 1 {
		t.Fatalf("ExpireOperations = %d, %v; want one removed", n, err)
	}
	ops, _ := store.List(ctx)
	if len(ops) != 2 {
		t.Errorf("left %d operations; want the recent and the running", len(ops))
	}
}
