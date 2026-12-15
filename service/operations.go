package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// An OperationStore keeps the server's operations (agni issue 2318). A host with --store keeps them
// there, so every replica answers for one, and a host without keeps them in memory.
type OperationStore interface {
	// Put writes op, under its name, replacing what the store held.
	Put(ctx context.Context, op *webapi.Operation) error
	// Get answers the operation named, or an error wrapping ErrNotFound.
	Get(ctx context.Context, name string) (*webapi.Operation, error)
	// List answers every operation the store holds, in no order.
	List(ctx context.Context) ([]*webapi.Operation, error)
	// Delete removes the operation named. One the store doesn't hold is no error.
	Delete(ctx context.Context, name string) error
}

// MemoryOperations is an OperationStore in memory.
type MemoryOperations struct {
	mu  sync.Mutex
	ops map[string][]byte
}

// NewMemoryOperations returns an empty MemoryOperations.
func NewMemoryOperations() *MemoryOperations { return &MemoryOperations{ops: map[string][]byte{}} }

// Put implements OperationStore.
func (s *MemoryOperations) Put(_ context.Context, op *webapi.Operation) error {
	b, err := proto.Marshal(op)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.ops[op.GetName()] = b
	s.mu.Unlock()
	return nil
}

// Get implements OperationStore. It answers a copy, so a caller may change it.
func (s *MemoryOperations) Get(_ context.Context, name string) (*webapi.Operation, error) {
	s.mu.Lock()
	b, ok := s.ops[name]
	s.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("%w: no operation %q", ErrNotFound, name)
	}
	op := &webapi.Operation{}
	return op, proto.Unmarshal(b, op)
}

// List implements OperationStore.
func (s *MemoryOperations) List(_ context.Context) ([]*webapi.Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*webapi.Operation, 0, len(s.ops))
	for _, b := range s.ops {
		op := &webapi.Operation{}
		if err := proto.Unmarshal(b, op); err != nil {
			return nil, err
		}
		out = append(out, op)
	}
	return out, nil
}

// Delete implements OperationStore.
func (s *MemoryOperations) Delete(_ context.Context, name string) error {
	s.mu.Lock()
	delete(s.ops, name)
	s.mu.Unlock()
	return nil
}

// OperationRecords is the part of a records store that operations need, which --store's records
// store has (internal/records.Store), so this package names no host. Get and Delete of a key it
// doesn't hold answer an error wrapping ErrNotFound.
type OperationRecords interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Put(ctx context.Context, key string, body []byte) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context, dir string) ([]RecordEntry, error)
}

// RecordEntry is one name a records listing answers. A host adapts its own entries to it.
type RecordEntry struct {
	Name  string
	IsDir bool
}

// OperationsIn keeps operations in records, one record per operation under its id.
func OperationsIn(records OperationRecords) OperationStore { return recordOperations{records} }

type recordOperations struct{ r OperationRecords }

func (s recordOperations) Put(ctx context.Context, op *webapi.Operation) error {
	b, err := proto.Marshal(op)
	if err != nil {
		return err
	}
	return s.r.Put(ctx, operationID(op.GetName()), b)
}

func (s recordOperations) Get(ctx context.Context, name string) (*webapi.Operation, error) {
	b, err := s.r.Get(ctx, operationID(name))
	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%w: no operation %q", ErrNotFound, name)
	}
	if err != nil {
		return nil, err
	}
	op := &webapi.Operation{}
	return op, proto.Unmarshal(b, op)
}

func (s recordOperations) List(ctx context.Context) ([]*webapi.Operation, error) {
	es, err := s.r.List(ctx, "")
	if err != nil {
		return nil, err
	}
	var out []*webapi.Operation
	for _, e := range es {
		if e.IsDir {
			continue
		}
		op, err := s.Get(ctx, "operations/"+e.Name)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, op)
	}
	return out, nil
}

func (s recordOperations) Delete(ctx context.Context, name string) error {
	err := s.r.Delete(ctx, operationID(name))
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// operationID is the id of an operation's name, "operations/{id}".
func operationID(name string) string { return strings.TrimPrefix(name, "operations/") }

// NewOperationName mints an operation's name as the server does, for a host that keeps operations
// of its own work in the same store, such as agnids preparing a datasheet (agni issue 2577).
func NewOperationName(now time.Time) string { return newOperationName(now) }

// newOperationName mints an operation's name: its creation time in nanoseconds, so names sort by
// age, and random letters, so two servers minting at once differ.
func newOperationName(now time.Time) string {
	return fmt.Sprintf("operations/%019d-%s", now.UnixNano(), strings.ToLower(rand.Text()[:8]))
}

// OperationRetention is how long a done or failed operation is kept before ExpireOperations removes
// it.
const OperationRetention = 7 * 24 * time.Hour

// ExpireOperations removes the operations in store that finished more than retention before now,
// and answers how many.
func ExpireOperations(ctx context.Context, store OperationStore, now time.Time, retention time.Duration) (int, error) {
	ops, err := store.List(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, op := range ops {
		if op.GetDoneTime() == nil || now.Sub(op.GetDoneTime().AsTime()) < retention {
			continue
		}
		if err := store.Delete(ctx, op.GetName()); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// OperationService answers the server's operations (agni issue 2318).
type OperationService struct {
	store OperationStore
	// poll is how often WaitOperation reads the operation again, and limit its longest wait.
	poll, limit time.Duration
}

// NewOperationService answers the operations in store.
func NewOperationService(store OperationStore) *OperationService {
	return &OperationService{store: store, poll: 200 * time.Millisecond, limit: time.Minute}
}

// GetOperation implements OperationService.GetOperation.
func (s *OperationService) GetOperation(ctx context.Context, req *webapi.GetOperationRequest) (*webapi.Operation, error) {
	if !strings.HasPrefix(req.GetName(), "operations/") || operationID(req.GetName()) == "" {
		return nil, fmt.Errorf("%w: %q is not an operation name, operations/{operation}", ErrInvalidArgument, req.GetName())
	}
	return s.store.Get(ctx, req.GetName())
}

// operationsPageSize is ListOperations' page when the request names none, and its most.
const operationsPageSize = 200

// operationFilter is the one filter grammar ListOperations reads: design, datasheet and state
// clauses joined by AND.
var operationClause = regexp.MustCompile(`^\s*(design|datasheet|state)\s*=\s*"?([A-Za-z0-9_./-]+)"?\s*$`)

// ListOperations implements OperationService.ListOperations, newest first.
func (s *OperationService) ListOperations(ctx context.Context, req *webapi.ListOperationsRequest) (*webapi.ListOperationsResponse, error) {
	var design, datasheet string
	var state webapi.OperationState
	if f := strings.TrimSpace(req.GetFilter()); f != "" {
		for _, clause := range strings.Split(f, " AND ") {
			m := operationClause.FindStringSubmatch(clause)
			if m == nil {
				return nil, fmt.Errorf("%w: filter %q: want design = \"designs/{design}\", datasheet = \"datasheets/{sha256}\", state = QUEUED, RUNNING, DONE or FAILED, joined by AND", ErrInvalidArgument, f)
			}
			switch m[1] {
			case "design":
				design = m[2]
				continue
			case "datasheet":
				datasheet = m[2]
				continue
			}
			v, ok := webapi.OperationState_value["OPERATION_STATE_"+strings.ToUpper(m[2])]
			if !ok || v == 0 {
				return nil, fmt.Errorf("%w: filter %q: no state %q", ErrInvalidArgument, f, m[2])
			}
			state = webapi.OperationState(v)
		}
	}
	all, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(op *webapi.Operation) bool {
		return (design != "" && op.GetDesign() != design) || (datasheet != "" && op.GetDatasheet() != datasheet) || (state != 0 && op.GetState() != state)
	})
	slices.SortFunc(all, func(a, b *webapi.Operation) int { return strings.Compare(b.GetName(), a.GetName()) })
	start := 0
	if t := req.GetPageToken(); t != "" {
		if start, err = strconv.Atoi(t); err != nil || start < 0 || start > len(all) {
			return nil, fmt.Errorf("%w: page_token %q is not one ListOperations gave", ErrInvalidArgument, t)
		}
	}
	size := int(req.GetPageSize())
	if size <= 0 || size > operationsPageSize {
		size = operationsPageSize
	}
	end := min(start+size, len(all))
	resp := &webapi.ListOperationsResponse{Operations: all[start:end]}
	if end < len(all) {
		resp.NextPageToken = strconv.Itoa(end)
	}
	return resp, nil
}

// WaitOperation implements OperationService.WaitOperation. It reads the operation again every poll,
// so it answers for one another replica runs as well as its own.
func (s *OperationService) WaitOperation(ctx context.Context, req *webapi.WaitOperationRequest) (*webapi.Operation, error) {
	wait := s.limit
	if t := time.Duration(req.GetTimeoutMs()) * time.Millisecond; t > 0 && t < wait {
		wait = t
	}
	deadline := time.Now().Add(wait)
	for {
		op, err := s.GetOperation(ctx, &webapi.GetOperationRequest{Name: req.GetName()})
		if err != nil {
			return nil, err
		}
		if finished(op) || !time.Now().Before(deadline) {
			return op, nil
		}
		select {
		case <-ctx.Done():
			return op, nil
		case <-time.After(min(s.poll, time.Until(deadline))):
		}
	}
}

// finished reports whether op is done or failed.
func finished(op *webapi.Operation) bool {
	return op.GetState() == webapi.OperationState_OPERATION_STATE_DONE || op.GetState() == webapi.OperationState_OPERATION_STATE_FAILED
}

// stamp sets op's update time to now, and its done time too once it is finished.
func stamp(op *webapi.Operation, now time.Time) {
	op.UpdateTime = timestamppb.New(now)
	if finished(op) && op.DoneTime == nil {
		op.DoneTime = op.UpdateTime
	}
}
