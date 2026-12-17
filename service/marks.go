package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/marks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MarkService keeps marks and acknowledgements on a design's series, and reads each against the
// revision a caller has open (agni issue 2397, docsite architecture/design-marks.md). Like
// PropertyService it is built from the host's CheckService, since recording an anchor reads the
// design as a rule does.
type MarkService struct {
	webapiconnect.UnimplementedMarkServiceHandler
	checks *CheckService
	store  MarkStore
	now    func() *timestamppb.Timestamp
}

// NewMarkService returns the mark resources over checks' loader and projects, kept in store. A nil
// store makes every method FAILED_PRECONDITION, as a server with no --store has nowhere to keep
// marks.
func NewMarkService(checks *CheckService, store MarkStore) *MarkService {
	return &MarkService{checks: checks, store: store, now: timestamppb.Now}
}

func (s *MarkService) marks() (MarkStore, error) {
	if s.store == nil {
		return nil, fmt.Errorf("%w: marks are kept under agni serve --store, and this server has none; start agni serve with --store <url>", ErrFailedPrecondition)
	}
	return s.store, nil
}

// opened is a snapshot's design as marks see it: its name, its series, and its model.
type opened struct {
	design, series string
	model          check.Model
}

// open reads a snapshot's design and finds its series. A stored design names its series. A folder
// served from a mount names a series label in its design.yaml, and the series is that label in that
// mount. A design in no series is its own series.
func (s *MarkService) open(ctx context.Context, snapshot string) (opened, error) {
	ctx, snap, err := s.checks.projects.Snapshot(ctx, snapshot)
	if err != nil {
		return opened{}, err
	}
	b, err := buildModelEntry(ctx, LoaderOr(snap, s.checks.loader), snap.Netlist, snap.Board, snap.Overlay, s.checks.specs, SkipBoard, nil)
	if err != nil {
		return opened{}, err
	}
	o := opened{design: snap.Design.String(), model: b.model}
	r := s.checks.projects
	if d := r.SnapshotDesign(ctx, snapshot); d != "" && r.Designs != nil {
		o.design = d
		if rec, err := r.Designs.Design(ctx, d); err == nil {
			o.series = rec.GetSeries()
		}
	} else if r.Store != nil {
		if d, _, err := r.Store.ResolveDesign(ctx, snap.Design); err == nil && d.GetSeries() != "" {
			o.series = "mount://" + snap.Design.Mount + "#" + d.GetSeries()
		}
	}
	if o.series == "" {
		o.series = o.design
	}
	return o, nil
}

// anchorFields records an anchor's fields in m, and reports false when m does not hold it.
func anchorFields(m check.Model, a *webapi.MarkAnchor) (map[string]string, bool, error) {
	switch k := a.GetKind().(type) {
	case *webapi.MarkAnchor_Component:
		f, ok := marks.Component(m, k.Component)
		return f, ok, nil
	case *webapi.MarkAnchor_Pin:
		f, ok := marks.Pin(m, k.Pin.GetRef(), k.Pin.GetPin())
		return f, ok, nil
	case *webapi.MarkAnchor_Net:
		f, ok := marks.Net(m, k.Net)
		return f, ok, nil
	case *webapi.MarkAnchor_Finding:
		sub := k.Finding.GetSubject()
		f, ok := marks.Subject(m, sub.GetKind(), sub.GetRef(), sub.GetPin())
		return f, ok, nil
	}
	return nil, false, fmt.Errorf("%w: a mark needs an anchor: a component, a pin, a net or a finding", ErrInvalidArgument)
}

// visible reports whether the caller may see m: they made it, or an entry of its visible_to names
// everyone, their subject or one of their claims (agni issue 2398).
func visible(ctx context.Context, m *webapi.Mark) bool {
	c := CallerFrom(ctx)
	if c.Subject != "" && m.GetAuthor() == c.Subject {
		return true
	}
	for _, v := range m.GetVisibleTo() {
		if v == "*" || (c.Subject != "" && v == c.Subject) || slices.Contains(c.Claims, v) {
			return true
		}
	}
	return false
}

// visibleTo is the visible_to CreateMark keeps for a mark the caller asked to show to want. An empty
// list is the author alone. A server with no sign-in keeps every mark as ["*"], and refuses any
// other entry, since it cannot tell its readers apart.
func visibleTo(caller Caller, want []string) ([]string, error) {
	for _, v := range want {
		if v == "" || (v != "*" && strings.Contains(v, "*")) {
			return nil, fmt.Errorf("%w: visible_to holds %q; an entry is \"*\", a user or a claim such as oidc:group:hw", ErrInvalidArgument, v)
		}
	}
	if caller.Subject == "" {
		if len(want) == 0 || (len(want) == 1 && want[0] == "*") {
			return []string{"*"}, nil
		}
		return nil, fmt.Errorf("%w: this server signs nobody in, so a mark shows to everyone; visible_to %q needs a server with sign-in", ErrInvalidArgument, want)
	}
	if len(want) == 0 {
		return []string{caller.Subject}, nil
	}
	if slices.Contains(want, "*") {
		return []string{"*"}, nil
	}
	out := slices.Clone(want)
	slices.Sort(out)
	return slices.Compact(out), nil
}

// ListMarks returns the marks on the snapshot's series, each read against the snapshot's design.
func (s *MarkService) ListMarks(ctx context.Context, req *webapi.ListMarksRequest) (*webapi.ListMarksResponse, error) {
	store, err := s.marks()
	if err != nil {
		return nil, err
	}
	o, err := s.open(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	all, err := store.List(ctx, SeriesKey(o.series))
	if err != nil {
		return nil, err
	}
	resp := &webapi.ListMarksResponse{}
	for _, m := range all {
		if !visible(ctx, m) {
			continue
		}
		now, found, err := anchorFields(o.model, m.GetAnchor())
		if err != nil {
			continue
		}
		reading, reason := marks.Read(m.GetRecorded(), now, found)
		m.Reading = []webapi.MarkReading{webapi.MarkReading_MARK_READING_UNCHANGED, webapi.MarkReading_MARK_READING_CHANGED, webapi.MarkReading_MARK_READING_MISSING}[reading]
		m.ReadingReason = reason
		resp.Marks = append(resp.Marks, m)
	}
	return resp, nil
}

// GetMark returns one mark, unread. A personal mark of someone else's is NOT_FOUND, as if absent.
func (s *MarkService) GetMark(ctx context.Context, req *webapi.GetMarkRequest) (*webapi.Mark, error) {
	store, err := s.marks()
	if err != nil {
		return nil, err
	}
	m, err := s.get(ctx, store, req.GetName())
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MarkService) get(ctx context.Context, store MarkStore, name string) (*webapi.Mark, error) {
	if _, _, ok := SplitMarkName(name); !ok {
		return nil, fmt.Errorf("%w: %q is not a mark's name, marks/{mark}", ErrInvalidArgument, name)
	}
	m, err := store.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	if !visible(ctx, m) {
		return nil, fmt.Errorf("%w: no mark %s", ErrNotFound, name)
	}
	return m, nil
}

// CreateMark records the anchor on the snapshot's design and keeps the mark, shown to the visible_to
// that visibleTo settles.
func (s *MarkService) CreateMark(ctx context.Context, req *webapi.CreateMarkRequest) (*webapi.Mark, error) {
	store, err := s.marks()
	if err != nil {
		return nil, err
	}
	in := req.GetMark()
	audience, err := visibleTo(CallerFrom(ctx), in.GetVisibleTo())
	if err != nil {
		return nil, err
	}
	if in.GetAcknowledgement() != nil && in.GetAnchor().GetFinding() == nil {
		return nil, fmt.Errorf("%w: only a mark on a finding acknowledges it", ErrInvalidArgument)
	}
	if f := in.GetAnchor().GetFinding(); f != nil && (f.GetVerdictId() == "" || f.GetSubject().GetKind() == "") {
		return nil, fmt.Errorf("%w: a mark on a finding needs its verdict id and its subject", ErrInvalidArgument)
	}
	o, err := s.open(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	fields, found, err := anchorFields(o.model, in.GetAnchor())
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: %s holds nothing the mark's anchor names", ErrNotFound, o.design)
	}
	now := s.now()
	m := &webapi.Mark{
		Design:          o.design,
		Series:          o.series,
		Anchor:          in.GetAnchor(),
		Note:            in.GetNote(),
		Status:          webapi.MarkStatus_MARK_STATUS_OPEN,
		VisibleTo:       audience,
		Acknowledgement: in.GetAcknowledgement(),
		Author:          CallerFrom(ctx).Subject,
		CreateTime:      now,
		UpdateTime:      now,
		Recorded:        fields,
	}
	return store.Create(ctx, SeriesKey(o.series), m)
}

// UpdateMark changes the fields update_mask names: note, status or acknowledgement.reason.
func (s *MarkService) UpdateMark(ctx context.Context, req *webapi.UpdateMarkRequest) (*webapi.Mark, error) {
	store, err := s.marks()
	if err != nil {
		return nil, err
	}
	in := req.GetMark()
	paths := req.GetUpdateMask().GetPaths()
	if len(paths) == 0 {
		return nil, fmt.Errorf("%w: UpdateMark needs an update_mask naming note, status or acknowledgement.reason", ErrInvalidArgument)
	}
	if _, err := s.get(ctx, store, in.GetName()); err != nil {
		return nil, err
	}
	return store.Update(ctx, in.GetName(), func(m *webapi.Mark) error {
		for _, p := range paths {
			switch p {
			case "note":
				m.Note = in.GetNote()
			case "status":
				if in.GetStatus() == webapi.MarkStatus_MARK_STATUS_UNSPECIFIED {
					return fmt.Errorf("%w: a mark's status is open or resolved", ErrInvalidArgument)
				}
				m.Status = in.GetStatus()
			case "acknowledgement.reason":
				if m.GetAcknowledgement() == nil {
					return fmt.Errorf("%w: %s acknowledges nothing", ErrInvalidArgument, m.GetName())
				}
				m.Acknowledgement.Reason = in.GetAcknowledgement().GetReason()
			default:
				return fmt.Errorf("%w: UpdateMark changes note, status and acknowledgement.reason, not %q", ErrInvalidArgument, p)
			}
		}
		m.UpdateTime = s.now()
		return nil
	})
}

// DeleteMark removes a mark, which takes back an acknowledgement.
func (s *MarkService) DeleteMark(ctx context.Context, req *webapi.DeleteMarkRequest) (*emptypb.Empty, error) {
	store, err := s.marks()
	if err != nil {
		return nil, err
	}
	if _, err := s.get(ctx, store, req.GetName()); err != nil {
		return nil, err
	}
	if err := store.Delete(ctx, req.GetName()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
