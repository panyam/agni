package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/goapplib/storage/mounts"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
)

// samplesMount mounts the samples corpus as "s", and fails when it is missing, as the other corpus
// tests do.
func samplesMount(t *testing.T, need ...string) []mounts.Mount {
	t.Helper()
	abs, err := filepath.Abs("../../tools/samples")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range need {
		if _, err := os.Stat(filepath.Join(abs, n)); err != nil {
			t.Fatalf("the samples corpus is missing (make samples samples-oracle): %v", err)
		}
	}
	return []mounts.Mount{mountset.Folder("s", abs)}
}

// Every sheet's part holds the bytes GetSheet answers for that sheet in PACKED, on a KiCad hierarchy
// and on an EDIF design (agni issue 2240). The reference server keeps the drawing and packs each
// sheet on request; the other serves from parts.
func TestSheetPartsHoldWhatGetSheetAnswers(t *testing.T) {
	designs := map[string]string{
		"jetson (KiCad, 15 sheets)": "mount://s/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch",
		"clay-r6 (EDIF)":            "mount://s/cadence/clay-r6",
	}
	ms := samplesMount(t, "boards/jetson-agx-thor-baseboard", "cadence/clay-r6")
	parts := serveAnswers(t, viewerOpts{extraMounts: ms, boardParts: true})
	plain := serveAnswers(t, viewerOpts{extraMounts: ms, boardParts: false})
	ctx := context.Background()
	for name, uri := range designs {
		t.Run(name, func(t *testing.T) {
			snapOf := func(url string) string {
				snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, url)
				s, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}}))
				if err != nil {
					t.Fatal(err)
				}
				return s.Msg.GetName()
			}
			pv := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, parts.url)
			rv := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, plain.url)
			psnap, rsnap := snapOf(parts.url), snapOf(plain.url)

			resp, err := pv.GetParts(ctx, connect.NewRequest(&webapi.GetPartsRequest{Snapshot: psnap, Kind: &webapi.GetPartsRequest_Sheets{Sheets: &webapi.SheetPartsKind{}}}))
			if err != nil {
				t.Fatal(err)
			}
			cat := resp.Msg.GetSheets()
			sum, err := rv.GetSummary(ctx, connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: rsnap}))
			if err != nil {
				t.Fatal(err)
			}
			var drawn []string
			for _, s := range sum.Msg.GetSheets() {
				if s.GetId() != "board" {
					drawn = append(drawn, s.GetId())
				}
			}
			if len(cat.GetSheets()) != len(drawn) || len(drawn) < 2 {
				t.Fatalf("the catalog lists %d sheets and GetSummary %d, want the same, and at least two", len(cat.GetSheets()), len(drawn))
			}
			for i, sp := range cat.GetSheets() {
				if sp.GetId() != drawn[i] {
					t.Errorf("sheet %d is %q in the catalog and %q in GetSummary", i, sp.GetId(), drawn[i])
				}
				r, err := http.Get(parts.url + "/parts/" + sp.GetPacked().GetHash() + "?t=" + resp.Msg.GetTokens()[sp.GetPacked().GetHash()])
				if err != nil {
					t.Fatal(err)
				}
				got, err := io.ReadAll(r.Body)
				r.Body.Close()
				if err != nil || r.StatusCode != http.StatusOK {
					t.Fatalf("fetch sheet %s's part: %s %v", sp.GetId(), r.Status, err)
				}
				ref, err := rv.GetSheet(ctx, connect.NewRequest(&webapi.GetSheetRequest{Snapshot: rsnap, Sheet: sp.GetId()}))
				if err != nil {
					t.Fatal(err)
				}
				want, err := proto.MarshalOptions{Deterministic: true}.Marshal(ref.Msg.GetPacked())
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != string(want) {
					back := &geom.PackedSheet{}
					_ = proto.Unmarshal(got, back)
					t.Errorf("sheet %s: the part is %d bytes, GetSheet answers %d (equal as messages: %v)", sp.GetId(), len(got), len(want), proto.Equal(back, ref.Msg.GetPacked()))
				}
			}
		})
	}
}

// A server that serves from parts opens a schematic and draws every sheet, and keeps no drawing
// afterwards: GetSummary reads the sheet catalog and each sheet comes from its part (agni issue
// 2240). Without parts the drawing stays, 19.7 MiB on Jetson.
func TestDrawingEverySheetFromPartsKeepsNoDrawing(t *testing.T) {
	ms := samplesMount(t, "boards/jetson-agx-thor-baseboard")
	for _, on := range []bool{true, false} {
		s := serveAnswers(t, viewerOpts{extraMounts: ms, boardParts: on})
		ctx := context.Background()
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
		view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://s/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch"}}))
		if err != nil {
			t.Fatal(err)
		}
		sum, err := view.GetSummary(ctx, connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: snap.Msg.GetName()}))
		if err != nil {
			t.Fatal(err)
		}
		drawn := 0
		for _, sh := range sum.Msg.GetSheets() {
			if sh.GetId() == "board" {
				continue
			}
			if _, err := view.GetSheet(ctx, connect.NewRequest(&webapi.GetSheetRequest{Snapshot: snap.Msg.GetName(), Sheet: sh.GetId()})); err != nil {
				t.Fatalf("sheet %s: %v", sh.GetId(), err)
			}
			drawn++
		}
		if drawn < 10 {
			t.Fatalf("drew %d sheets, want Jetson's fifteen", drawn)
		}
		kept := 0
		for _, k := range s.cache.HeldByKind() {
			if k.Kind == "geometry" {
				kept = k.Entries
			}
		}
		if on && kept != 0 {
			t.Errorf("with parts on, the cache keeps %d drawings after every sheet is drawn, want none", kept)
		}
		if !on && kept == 0 {
			t.Error("with parts off, the cache keeps no drawing, so this test checks nothing")
		}
	}
}
