package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func markDesign() *ir.Design {
	c := func(ref, v string) *ir.Component {
		return &ir.Component{RefDes: ref, Attributes: map[string]string{"Value": v}}
	}
	return &ir.Design{
		Components: []*ir.Component{c("C1", "100n"), c("U1", "LDO")},
		Nets: []*ir.Net{
			{Name: "VBUS", Connections: []*ir.Connection{{ComponentRef: "C1", PinRef: "1"}, {ComponentRef: "U1", PinRef: "1"}}},
			{Name: "GND", Connections: []*ir.Connection{{ComponentRef: "C1", PinRef: "2"}}},
		},
	}
}

func markFixture(t *testing.T, store MarkStore) (*MarkService, string) {
	t.Helper()
	checks := NewCheckService(fakeLoader{design: markDesign()}, nil, nil, "", nil, nil)
	snap, err := checks.Snapshots().Ingest(context.Background(), &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://m/d/board.edn"}})
	if err != nil {
		t.Fatal(err)
	}
	return NewMarkService(checks, store), snap.GetName()
}

func ack(verdict, kind, ref, reason string) *webapi.Mark {
	return &webapi.Mark{
		Anchor:          &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Finding{Finding: &webapi.MarkFinding{VerdictId: verdict, Rule: "bulk-cap", Subject: &checkspb.Subject{Kind: kind, Ref: ref}}}},
		Acknowledgement: &webapi.Acknowledgement{Reason: reason},
	}
}

func TestAnAcknowledgementIsKeptWithItsAuthorAndWhatItJudged(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	ctx := WithCaller(context.Background(), Caller{Subject: "ana"})
	m, err := svc.CreateMark(ctx, &webapi.CreateMarkRequest{Snapshot: snap, Mark: ack("bulk-cap:(net:VBUS)", "net", "VBUS", "load cap fitted at assembly")})
	if err != nil {
		t.Fatal(err)
	}
	if m.GetAuthor() != "ana" || m.GetAcknowledgement().GetReason() != "load cap fitted at assembly" || m.GetStatus() != webapi.MarkStatus_MARK_STATUS_OPEN {
		t.Errorf("kept %v, want ana's open acknowledgement with its reason", m)
	}
	if got := m.GetRecorded()["C1 value"]; got != "100n" {
		t.Errorf("recorded C1 value %q on the net the check judged, want 100n (all %v)", got, m.GetRecorded())
	}
	if m.GetSeries() != "mount://m/d/board.edn" || m.GetDesign() != "mount://m/d/board.edn" {
		t.Errorf("design %q, series %q; a design in no series is its own series", m.GetDesign(), m.GetSeries())
	}
	list, err := svc.ListMarks(ctx, &webapi.ListMarksRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.GetMarks()) != 1 || list.GetMarks()[0].GetReading() != webapi.MarkReading_MARK_READING_UNCHANGED {
		t.Errorf("listed %v, want the one mark reading unchanged on the design it was made on", list.GetMarks())
	}
}

func TestAMarkOnNothingOrOfTheWrongShapeIsRefused(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	ctx := context.Background()
	for _, c := range []struct {
		name string
		mark *webapi.Mark
		want error
	}{
		{"a part the design lacks", &webapi.Mark{Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Component{Component: "C9"}}}, ErrNotFound},
		{"no anchor", &webapi.Mark{Note: "x"}, ErrInvalidArgument},
		{"a mark for one user on a server with no sign-in", &webapi.Mark{VisibleTo: []string{"alice"}, Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Net{Net: "GND"}}}, ErrInvalidArgument},
		{"a pattern in visible_to", &webapi.Mark{VisibleTo: []string{"oidc:*"}, Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Net{Net: "GND"}}}, ErrInvalidArgument},
		{"an acknowledgement of a net", &webapi.Mark{Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Net{Net: "GND"}}, Acknowledgement: &webapi.Acknowledgement{Reason: "r"}}, ErrInvalidArgument},
		{"a finding with no verdict id", ack("", "net", "VBUS", "r"), ErrInvalidArgument},
	} {
		if _, err := svc.CreateMark(ctx, &webapi.CreateMarkRequest{Snapshot: snap, Mark: c.mark}); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}

// Alice, bob and carol sign in to one server, and carol's sign-in carries the hw group. Alice
// acknowledges three findings: one for everyone, one for herself and one for the hw group.
func TestAMarkShowsToItsAuthorAndTheReadersItsVisibleToNames(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	as := func(who string, claims ...string) context.Context {
		return WithCaller(context.Background(), Caller{Subject: who, Claims: claims})
	}
	alice, bob, carol := as("alice"), as("bob"), as("carol", "oidc:group:hw")
	made := map[string]*webapi.Mark{}
	for _, c := range []struct {
		verdict string
		to      []string
		want    []string
	}{
		{"bulk-cap:(net:VBUS)", []string{"*"}, []string{"*"}},
		{"bulk-cap:(net:GND)", nil, []string{"alice"}},
		{"bulk-cap:(component:C1)", []string{"oidc:group:hw", "oidc:group:hw"}, []string{"oidc:group:hw"}},
	} {
		m := ack(c.verdict, "net", "VBUS", "r")
		m.VisibleTo = c.to
		kept, err := svc.CreateMark(alice, &webapi.CreateMarkRequest{Snapshot: snap, Mark: m})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(kept.GetVisibleTo(), c.want) {
			t.Errorf("%s asked for %q and kept %q, want %q", c.verdict, c.to, kept.GetVisibleTo(), c.want)
		}
		made[c.verdict] = kept
	}
	for _, c := range []struct {
		who  string
		ctx  context.Context
		sees []string
	}{
		{"alice", alice, []string{"bulk-cap:(component:C1)", "bulk-cap:(net:GND)", "bulk-cap:(net:VBUS)"}},
		{"bob", bob, []string{"bulk-cap:(net:VBUS)"}},
		{"carol", carol, []string{"bulk-cap:(component:C1)", "bulk-cap:(net:VBUS)"}},
	} {
		list, err := svc.ListMarks(c.ctx, &webapi.ListMarksRequest{Snapshot: snap})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range list.GetMarks() {
			got = append(got, m.GetAnchor().GetFinding().GetVerdictId())
		}
		slices.Sort(got)
		if !slices.Equal(got, c.sees) {
			t.Errorf("%s lists %q, want %q", c.who, got, c.sees)
		}
	}
	mine := made["bulk-cap:(net:GND)"].GetName()
	if _, err := svc.GetMark(bob, &webapi.GetMarkRequest{Name: mine}); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob got alice's own mark: %v, want NOT_FOUND", err)
	}
	if _, err := svc.UpdateMark(bob, &webapi.UpdateMarkRequest{Mark: &webapi.Mark{Name: mine, Note: "x"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"note"}}}); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob updated alice's own mark: %v, want NOT_FOUND", err)
	}
	if _, err := svc.DeleteMark(bob, &webapi.DeleteMarkRequest{Name: mine}); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob deleted alice's own mark: %v, want NOT_FOUND", err)
	}
}

// A server with no sign-in keeps every mark for everyone, so agni open's marks show to anyone who
// opens the design.
func TestAMarkOnAServerWithNoSignInShowsToEveryone(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	for _, to := range [][]string{nil, {"*"}} {
		m := ack("bulk-cap:(net:VBUS)", "net", "VBUS", "r")
		m.VisibleTo = to
		kept, err := svc.CreateMark(context.Background(), &webapi.CreateMarkRequest{Snapshot: snap, Mark: m})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(kept.GetVisibleTo(), []string{"*"}) {
			t.Errorf("visible_to %q kept as %q, want [*]", to, kept.GetVisibleTo())
		}
	}
	list, err := svc.ListMarks(WithCaller(context.Background(), Caller{Subject: "bob"}), &webapi.ListMarksRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.GetMarks()) != 2 {
		t.Errorf("a signed-in reader lists %d of the two marks, want both", len(list.GetMarks()))
	}
}

func TestAMarkIsUpdatedByItsMaskAndTakenBack(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	ctx := context.Background()
	m, err := svc.CreateMark(ctx, &webapi.CreateMarkRequest{Snapshot: snap, Mark: ack("bulk-cap:(net:VBUS)", "net", "VBUS", "first")})
	if err != nil {
		t.Fatal(err)
	}
	up, err := svc.UpdateMark(ctx, &webapi.UpdateMarkRequest{
		Mark:       &webapi.Mark{Name: m.GetName(), Note: "ignored", Status: webapi.MarkStatus_MARK_STATUS_RESOLVED, Acknowledgement: &webapi.Acknowledgement{Reason: "second"}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status", "acknowledgement.reason"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if up.GetNote() != "" || up.GetStatus() != webapi.MarkStatus_MARK_STATUS_RESOLVED || up.GetAcknowledgement().GetReason() != "second" {
		t.Errorf("updated to %v, want status and reason changed and the note left alone", up)
	}
	if _, err := svc.UpdateMark(ctx, &webapi.UpdateMarkRequest{Mark: &webapi.Mark{Name: m.GetName()}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"anchor"}}}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("an update to the anchor answered %v, want INVALID_ARGUMENT", err)
	}
	if _, err := svc.DeleteMark(ctx, &webapi.DeleteMarkRequest{Name: m.GetName()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteMark(ctx, &webapi.DeleteMarkRequest{Name: m.GetName()}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a second delete answered %v, want NOT_FOUND", err)
	}
	if _, err := svc.GetMark(ctx, &webapi.GetMarkRequest{Name: "marks/../../etc"}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("a malformed name answered %v, want INVALID_ARGUMENT", err)
	}
}

func TestMarksWithNoStoreAreAFailedPrecondition(t *testing.T) {
	svc, snap := markFixture(t, nil)
	if _, err := svc.ListMarks(context.Background(), &webapi.ListMarksRequest{Snapshot: snap}); !errors.Is(err, ErrFailedPrecondition) {
		t.Errorf("ListMarks with no store answered %v, want FAILED_PRECONDITION", err)
	}
}

func TestAMarkKeepsItsList(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	ctx := context.Background()
	m, err := svc.CreateMark(ctx, &webapi.CreateMarkRequest{Snapshot: snap, Mark: &webapi.Mark{List: "bring-up", Note: "ran hot", Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Component{Component: "U1"}}}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetMark(ctx, &webapi.GetMarkRequest{Name: m.GetName()})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetList() != "bring-up" {
		t.Errorf("the mark reads back in list %q, want bring-up", got.GetList())
	}
	in := ack("bulk-cap:(net:VBUS)", "net", "VBUS", "r")
	in.List = "bring-up"
	if _, err := svc.CreateMark(ctx, &webapi.CreateMarkRequest{Snapshot: snap, Mark: in}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("an acknowledgement in a list gave %v, want ErrInvalidArgument", err)
	}
}

// A CSV import makes one CreateMark per row, so the caps keep a bad file from filling the store.
func TestMarksPastTheirCapsAreRefused(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	svc.listCap, svc.seriesCap = 2, 3
	ctx := context.Background()
	create := func(list string) error {
		_, err := svc.CreateMark(ctx, &webapi.CreateMarkRequest{Snapshot: snap, Mark: &webapi.Mark{List: list, Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Net{Net: "GND"}}}})
		return err
	}
	for i, c := range []struct {
		list string
		want error
	}{
		{"a", nil}, {"a", nil}, {"a", ErrResourceExhausted}, {"b", nil}, {"c", ErrResourceExhausted},
	} {
		if err := create(c.list); !errors.Is(err, c.want) {
			t.Errorf("create %d in list %q: %v, want %v", i+1, c.list, err, c.want)
		}
	}
}

// listCounter counts how often the service lists a series.
type listCounter struct {
	MarkStore
	lists int
}

func (c *listCounter) List(ctx context.Context, key string) ([]*webapi.Mark, error) {
	c.lists++
	return c.MarkStore.List(ctx, key)
}

func onPart(ref string) *webapi.MarkAnchor {
	return &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Component{Component: ref}}
}

// A CSV import sends its rows in one batch, and the server lists the series once for the caps, not
// once per row (agni issue 2720).
func TestABatchListsTheSeriesOnceAndNamesTheAnchorsItLacks(t *testing.T) {
	store := &listCounter{MarkStore: NewMemMarkStore()}
	svc, snap := markFixture(t, store)
	resp, err := svc.BatchCreateMarks(context.Background(), &webapi.BatchCreateMarksRequest{Snapshot: snap, Marks: []*webapi.Mark{
		{List: "bring-up", Anchor: onPart("C1"), Note: "check"},
		{List: "bring-up", Anchor: onPart("C9")},
		{List: "bring-up", Anchor: onPart("U1"), Status: webapi.MarkStatus_MARK_STATUS_RESOLVED},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if store.lists != 1 {
		t.Errorf("the batch listed the series %d times, want 1", store.lists)
	}
	if len(resp.GetNotFound()) != 1 || resp.GetNotFound()[0] != 1 {
		t.Errorf("not_found is %v, want [1]", resp.GetNotFound())
	}
	if len(resp.GetMarks()) != 2 || resp.GetMarks()[0].GetStatus() != webapi.MarkStatus_MARK_STATUS_OPEN || resp.GetMarks()[1].GetStatus() != webapi.MarkStatus_MARK_STATUS_RESOLVED {
		t.Errorf("made %v, want C1 open and U1 resolved", resp.GetMarks())
	}
}

func TestABatchPastACapMakesNothing(t *testing.T) {
	store := NewMemMarkStore()
	svc, snap := markFixture(t, store)
	svc.listCap = 2
	ctx := context.Background()
	_, err := svc.BatchCreateMarks(ctx, &webapi.BatchCreateMarksRequest{Snapshot: snap, Marks: []*webapi.Mark{{List: "a", Anchor: onPart("C1")}, {List: "a", Anchor: onPart("U1")}, {List: "a", Anchor: &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Net{Net: "GND"}}}}})
	if !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("three marks into a list of two gave %v, want ErrResourceExhausted", err)
	}
	if all, _ := svc.ListMarks(ctx, &webapi.ListMarksRequest{Snapshot: snap}); len(all.GetMarks()) != 0 {
		t.Errorf("the refused batch left %d marks", len(all.GetMarks()))
	}
}

// A list renames and deletes with its marks, and an acknowledgement, which is in no list, never
// moves with the default list (agni issue 2720).
func TestAListRenamesAndDeletesWithItsMarks(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	svc.listCap = 3
	ctx := context.Background()
	if _, err := svc.BatchCreateMarks(ctx, &webapi.BatchCreateMarksRequest{Snapshot: snap, Marks: []*webapi.Mark{
		{List: "a", Anchor: onPart("C1")}, {List: "a", Anchor: onPart("U1")}, {List: "b", Anchor: onPart("C1")}, {Anchor: onPart("U1")},
		ack("bulk-cap:(net:VBUS)", "net", "VBUS", "fitted"),
	}}); err != nil {
		t.Fatal(err)
	}
	lists := func() map[string]int {
		all, err := svc.ListMarks(ctx, &webapi.ListMarksRequest{Snapshot: snap})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for _, m := range all.GetMarks() {
			k := m.GetList()
			if m.GetAcknowledgement() != nil {
				k = "ack"
			}
			out[k]++
		}
		return out
	}
	moved, err := svc.RenameMarkList(ctx, &webapi.RenameMarkListRequest{Snapshot: snap, List: "a", NewList: "b"})
	if err != nil || moved.GetMoved() != 2 {
		t.Fatalf("renaming a into b moved %d, %v; want 2", moved.GetMoved(), err)
	}
	if _, err := svc.RenameMarkList(ctx, &webapi.RenameMarkListRequest{Snapshot: snap, List: "", NewList: "b"}); !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("a fourth mark into b, capped at 3, gave %v, want ErrResourceExhausted", err)
	}
	if _, err := svc.RenameMarkList(ctx, &webapi.RenameMarkListRequest{Snapshot: snap, List: "", NewList: "c"}); err != nil {
		t.Fatal(err)
	}
	if got := lists(); got["b"] != 3 || got["c"] != 1 || got[""] != 0 || got["ack"] != 1 {
		t.Errorf("after the renames the lists hold %v, want b 3, c 1 and the acknowledgement left alone", got)
	}
	deleted, err := svc.DeleteMarkList(ctx, &webapi.DeleteMarkListRequest{Snapshot: snap, List: "b"})
	if err != nil || deleted.GetDeleted() != 3 {
		t.Fatalf("deleting b deleted %d, %v; want 3", deleted.GetDeleted(), err)
	}
	if got := lists(); got["b"] != 0 || got["c"] != 1 || got["ack"] != 1 {
		t.Errorf("after deleting b the lists hold %v", got)
	}
}

// BatchCreateMarks keeps each mark's visible_to by CreateMark's rules (agni issue 2398).
func TestABatchKeepsEachMarksVisibleTo(t *testing.T) {
	svc, snap := markFixture(t, NewMemMarkStore())
	alice := WithCaller(context.Background(), Caller{Subject: "alice"})
	resp, err := svc.BatchCreateMarks(alice, &webapi.BatchCreateMarksRequest{Snapshot: snap, Marks: []*webapi.Mark{
		{Anchor: onPart("C1")},
		{Anchor: onPart("U1"), VisibleTo: []string{"*"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var got [][]string
	for _, m := range resp.GetMarks() {
		got = append(got, m.GetVisibleTo())
	}
	if len(got) != 2 || !slices.Equal(got[0], []string{"alice"}) || !slices.Equal(got[1], []string{"*"}) {
		t.Errorf("kept visible_to %q, want [alice] then [*]", got)
	}
	if _, err := svc.BatchCreateMarks(context.Background(), &webapi.BatchCreateMarksRequest{Snapshot: snap, Marks: []*webapi.Mark{{Anchor: onPart("C1"), VisibleTo: []string{"alice"}}}}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("a batch naming alice on a server with no sign-in answered %v, want INVALID_ARGUMENT", err)
	}
}
