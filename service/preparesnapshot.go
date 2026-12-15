package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A --role serve replica builds no parts, so a view of something ingest never prepared, such as an
// older saved revision or a file opened from a mount, refuses with a PartsUnprepared detail (agni
// issue 2628). The viewer then asks PrepareSnapshot with the snapshot's definition. The serve replica
// passes the call on to ingest, and ingest ingests the definition, which builds its parts into the
// answers store the replicas share. Parts are found by the snapshot's content, so the serve replica
// finds them for its own snapshot of the same definition.

// snapshotPrep runs PrepareSnapshot's work, one definition at a time, and records each as an
// operation.
type snapshotPrep struct {
	life context.Context
	ops  OperationStore
	log  func(format string, args ...any)
	slot chan struct{}

	mu sync.Mutex
	// running maps a definition's key to the operation preparing it, while it is queued or running.
	running map[string]string
}

// PreparesOnRequest has PrepareSnapshot prepare a definition in the background, recording each in
// ops, until life ends (agni issue 2628). It needs PreparesWith, since that is what makes the parts.
// A host without it answers PrepareSnapshot Unimplemented. log hears a preparation that failed.
func (s *SnapshotService) PreparesOnRequest(life context.Context, ops OperationStore, log func(format string, args ...any)) *SnapshotService {
	if log == nil {
		log = func(string, ...any) {}
	}
	s.onRequest = &snapshotPrep{life: life, ops: ops, log: log, slot: make(chan struct{}, 1), running: map[string]string{}}
	return s
}

// PrepareSnapshot makes the parts a viewer reads for a snapshot definition, in the background, and
// answers the operation doing it, of kind "prepare-snapshot" (agni issue 2628). A definition already
// queued or being prepared answers that operation. The operation's snapshot names this host's ingest
// of the definition once it has one. A definition that does not read is the operation's error, since
// the call answers before it is read. A host that prepares nothing on request answers Unimplemented.
func (s *SnapshotService) PrepareSnapshot(ctx context.Context, req *webapi.PrepareSnapshotRequest) (*webapi.Operation, error) {
	p := s.onRequest
	if p == nil || s.prepare == nil || p.ops == nil {
		return nil, fmt.Errorf("%w: this server prepares no snapshot on request", ErrUnimplemented)
	}
	if req.GetSnapshot() == nil {
		return nil, fmt.Errorf("%w: name the snapshot definition to prepare", ErrInvalidArgument)
	}
	def := definitionOf(req.GetSnapshot())
	if err := s.projects.allowed(ctx, def); err != nil {
		return nil, err
	}
	raw, err := protojson.MarshalOptions{}.Marshal(def)
	if err != nil {
		return nil, err
	}
	key := string(raw)

	p.mu.Lock()
	defer p.mu.Unlock()
	if name, ok := p.running[key]; ok {
		if op, err := p.ops.Get(ctx, name); err == nil {
			return op, nil
		}
	}
	now := time.Now()
	op := &webapi.Operation{Name: newOperationName(now), Design: def.GetDesign(), Kind: "prepare-snapshot", State: webapi.OperationState_OPERATION_STATE_QUEUED, CreateTime: timestamppb.New(now)}
	stamp(op, now)
	if err := p.ops.Put(ctx, op); err != nil {
		return nil, err
	}
	p.running[key] = op.GetName()
	// The work keeps the caller's values, so its reads pass the access checks the call passed, and
	// stops when the server does rather than when the call returns.
	work, cancel := context.WithCancel(context.WithoutCancel(ctx))
	stop := context.AfterFunc(p.life, cancel)
	go func() {
		defer stop()
		defer cancel()
		s.prepareInBackground(work, key, op.GetName(), def)
	}()
	return op, nil
}

// prepareInBackground ingests def and makes its parts when the slot is free, and moves op to DONE or
// FAILED.
func (s *SnapshotService) prepareInBackground(work context.Context, key, op string, def *webapi.Snapshot) {
	p := s.onRequest
	defer func() {
		p.mu.Lock()
		delete(p.running, key)
		p.mu.Unlock()
	}()
	select {
	case p.slot <- struct{}{}:
	case <-work.Done():
		p.setOp(op, webapi.OperationState_OPERATION_STATE_FAILED, func(o *webapi.Operation) { o.Error = "the server stopped before preparing it" })
		return
	}
	defer func() { <-p.slot }()
	p.setOp(op, webapi.OperationState_OPERATION_STATE_RUNNING, nil)
	// Ingest's own call to prepare swallows its error, so the call is marked as the Preparer's and
	// made here, where its error goes on the operation.
	ctx := preparing(work)
	snap, err := s.Ingest(ctx, &webapi.IngestRequest{Snapshot: def})
	if err == nil {
		err = s.prepare(ctx, snap.GetName())
	}
	if err != nil {
		p.log("note: preparing a snapshot on request: %v", err)
		p.setOp(op, webapi.OperationState_OPERATION_STATE_FAILED, func(o *webapi.Operation) {
			o.Error = err.Error()
			o.Snapshot = snap.GetName()
		})
		return
	}
	p.setOp(op, webapi.OperationState_OPERATION_STATE_DONE, func(o *webapi.Operation) { o.Snapshot = snap.GetName() })
}

// setOp moves the operation named to state, with change applied first, and stamps it.
func (p *snapshotPrep) setOp(name string, state webapi.OperationState, change func(*webapi.Operation)) {
	ctx := context.WithoutCancel(p.life)
	o, err := p.ops.Get(ctx, name)
	if err != nil {
		p.log("note: updating %s: %v", name, err)
		return
	}
	o.State = state
	if change != nil {
		change(o)
	}
	stamp(o, time.Now())
	if err := p.ops.Put(ctx, o); err != nil {
		p.log("note: updating %s: %v", name, err)
	}
}
