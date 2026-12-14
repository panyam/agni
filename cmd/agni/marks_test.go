package main

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
)

// The markup walk's acknowledgement (agni issue 2397), through a server's store. A team acknowledges
// bulk-cap on the cut's /Power/USBPD1_HV. The cut's next revision changes C38, a capacitor on that
// rail, so there the acknowledgement reads changed and names the value. The cut itself still reads
// it unchanged after the server restarts on the same store.
func TestAnAcknowledgementCarriesToTheNextRevisionAndSurvivesARestart(t *testing.T) {
	dir := t.TempDir()
	store, uploads := filepath.Join(dir, "store"), filepath.Join(dir, "uploads")
	probe := mountset.Folder("probe", "../../examples/cross-probe-project")
	ctx := context.Background()
	open := func(base, folder string) string {
		t.Helper()
		snap, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, base).Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://probe/boards/" + folder}})
		if err != nil {
			t.Fatal(err)
		}
		return snap.GetName()
	}
	list := func(base, snap string) []*webapi.Mark {
		t.Helper()
		resp, err := webapiconnect.NewMarkServiceClient(http.DefaultClient, base).ListMarks(ctx, &webapi.ListMarksRequest{Snapshot: snap})
		if err != nil {
			t.Fatal(err)
		}
		return resp.GetMarks()
	}

	srv := designServer(t, store, uploads, probe)
	made, err := webapiconnect.NewMarkServiceClient(http.DefaultClient, srv.URL).CreateMark(ctx, &webapi.CreateMarkRequest{
		Snapshot: open(srv.URL, "jetson-cut"),
		Mark: &webapi.Mark{
			Anchor:          &webapi.MarkAnchor{Kind: &webapi.MarkAnchor_Finding{Finding: &webapi.MarkFinding{VerdictId: "bulk-cap:(net:/Power/USBPD1_HV)", Rule: "bulk-cap", Subject: &checkspb.Subject{Kind: "net", Ref: "/Power/USBPD1_HV"}}}},
			Acknowledgement: &webapi.Acknowledgement{Reason: "load cap fitted at assembly"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if made.GetSeries() != "mount://probe#jetson-cut" {
		t.Errorf("the mark is in series %q, want the cut's, mount://probe#jetson-cut", made.GetSeries())
	}
	marks := list(srv.URL, open(srv.URL, "jetson-cut-r2"))
	if len(marks) != 1 || marks[0].GetReading() != webapi.MarkReading_MARK_READING_CHANGED || !strings.Contains(marks[0].GetReadingReason(), "C38 value C_100n_0402 to C_220n_0402") {
		t.Fatalf("on the next revision the acknowledgement lists as %v, want changed, naming C38's value", marks)
	}
	srv.Close()

	again := designServer(t, store, uploads, probe)
	marks = list(again.URL, open(again.URL, "jetson-cut"))
	if len(marks) != 1 || marks[0].GetReading() != webapi.MarkReading_MARK_READING_UNCHANGED || marks[0].GetAcknowledgement().GetReason() != "load cap fitted at assembly" {
		t.Errorf("after a restart the cut lists %v, want the acknowledgement, unchanged", marks)
	}
}
