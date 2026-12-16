package service_test

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

func approvedOver(t *testing.T) (*service.ApprovedPartService, *service.PackDraftService, *service.LibraryService) {
	t.Helper()
	drafts, libs, _ := draftsOver(t)
	_, _, _, approved := service.NewLibrarySectionServices(drafts)
	return approved, drafts, libs
}

func cap100n() *ir.ApprovedPart {
	return &ir.ApprovedPart{PartNumber: "GRM155R61H104KE14D", Sources: []*ir.PartSource{
		{Mpn: "GRM155R61H104KE14D", Manufacturer: "Murata"},
		{Mpn: "CL05B104KB5NNNC", Manufacturer: "Samsung"},
	}}
}

// A created part is read through the draft, leaves the library alone until the draft commits, and is
// the library's after it does.
func TestApprovedPartGoesIntoADraftAndCommits(t *testing.T) {
	ctx := context.Background()
	approved, drafts, libs := approvedOver(t)
	got, err := approved.CreateApprovedPart(ctx, &webapi.CreateApprovedPartRequest{Parent: "libraries/house", ApprovedPart: &webapi.LibraryApprovedPart{Part: cap100n()}, Draft: houseDraft})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetName() != "libraries/house/approvedParts/GRM155R61H104KE14D" || len(got.GetPart().GetSources()) != 2 {
		t.Errorf("created %s with %d sources, want libraries/house/approvedParts/GRM155R61H104KE14D with 2", got.GetName(), len(got.GetPart().GetSources()))
	}
	if n := len(mustLibrary(t, libs).GetConfig().GetApprovedParts()); n != 0 {
		t.Errorf("before the commit the library approves %d parts, want 0", n)
	}
	read, err := approved.GetApprovedPart(ctx, &webapi.GetApprovedPartRequest{Name: got.GetName(), Draft: houseDraft})
	if err != nil || len(read.GetPart().GetSources()) != 2 || read.GetPart().GetSources()[1].GetMpn() != "CL05B104KB5NNNC" {
		t.Fatalf("read through the draft = %v (%v), want the Samsung source second", read, err)
	}
	if _, err := approved.GetApprovedPart(ctx, &webapi.GetApprovedPartRequest{Name: got.GetName()}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("read without the draft = %v, want NOT_FOUND", err)
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: houseDraft}); err != nil {
		t.Fatal(err)
	}
	parts := mustLibrary(t, libs).GetConfig().GetApprovedParts()
	if len(parts) != 1 || parts[0].GetPartNumber() != "GRM155R61H104KE14D" {
		t.Errorf("after the commit the library approves %v, want GRM155R61H104KE14D", parts)
	}
}

// A part number with a / is named with it escaped, and a caller may name a part's id itself. The id
// stays when the part number changes.
func TestApprovedPartIDs(t *testing.T) {
	ctx := context.Background()
	approved, _, _ := approvedOver(t)
	flash := &ir.ApprovedPart{PartNumber: "SST26VF064B-104I/SM", Sources: []*ir.PartSource{{Mpn: "SST26VF064B-104I/SM"}}}
	got, err := approved.CreateApprovedPart(ctx, &webapi.CreateApprovedPartRequest{Parent: "libraries/house", ApprovedPart: &webapi.LibraryApprovedPart{Part: flash}, Draft: houseDraft})
	if err != nil || got.GetName() != "libraries/house/approvedParts/SST26VF064B-104I%2FSM" {
		t.Fatalf("created %s (%v), want libraries/house/approvedParts/SST26VF064B-104I%%2FSM", got.GetName(), err)
	}
	if _, err := approved.GetApprovedPart(ctx, &webapi.GetApprovedPartRequest{Name: got.GetName(), Draft: houseDraft}); err != nil {
		t.Errorf("reading %s back: %v", got.GetName(), err)
	}
	slug, err := approved.CreateApprovedPart(ctx, &webapi.CreateApprovedPartRequest{Parent: "libraries/house", ApprovedPartId: "cap-100n", ApprovedPart: &webapi.LibraryApprovedPart{Part: cap100n()}, Draft: houseDraft})
	if err != nil || slug.GetName() != "libraries/house/approvedParts/cap-100n" {
		t.Fatalf("created %s (%v), want libraries/house/approvedParts/cap-100n", slug.GetName(), err)
	}
	moved, err := approved.UpdateApprovedPart(ctx, &webapi.UpdateApprovedPartRequest{
		ApprovedPart: &webapi.LibraryApprovedPart{Name: slug.GetName(), Part: &ir.ApprovedPart{PartNumber: "CAP-100N"}},
		UpdateMask:   &fieldmaskpb.FieldMask{Paths: []string{"part.part_number"}}, Draft: houseDraft,
	})
	if err != nil || moved.GetName() != slug.GetName() || moved.GetPart().GetPartNumber() != "CAP-100N" || len(moved.GetPart().GetSources()) != 2 {
		t.Errorf("after renumbering, %v (%v), want cap-100n numbered CAP-100N with both sources", moved, err)
	}
	if _, err := approved.CreateApprovedPart(ctx, &webapi.CreateApprovedPartRequest{Parent: "libraries/house", ApprovedPartId: "a/b", ApprovedPart: &webapi.LibraryApprovedPart{Part: cap100n()}, Draft: houseDraft}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("an id with a / = %v, want INVALID_ARGUMENT", err)
	}
}

// A second part with the same id or part number is refused, and a delete or update of a part the
// library doesn't approve is NOT_FOUND.
func TestApprovedPartRefusals(t *testing.T) {
	ctx := context.Background()
	approved, _, _ := approvedOver(t)
	create := func(id string) error {
		_, err := approved.CreateApprovedPart(ctx, &webapi.CreateApprovedPartRequest{Parent: "libraries/house", ApprovedPartId: id, ApprovedPart: &webapi.LibraryApprovedPart{Part: cap100n()}, Draft: houseDraft})
		return err
	}
	if err := create(""); err != nil {
		t.Fatal(err)
	}
	if err := create(""); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("the same id again = %v, want ALREADY_EXISTS", err)
	}
	if err := create("other"); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("the same part number under another id = %v, want ALREADY_EXISTS", err)
	}
	if _, err := approved.DeleteApprovedPart(ctx, &webapi.DeleteApprovedPartRequest{Name: "libraries/house/approvedParts/zz", Draft: houseDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("deleting an unapproved part = %v, want NOT_FOUND", err)
	}
	if _, err := approved.UpdateApprovedPart(ctx, &webapi.UpdateApprovedPartRequest{ApprovedPart: &webapi.LibraryApprovedPart{Name: "libraries/house/approvedParts/zz", Part: cap100n()}, Draft: houseDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("updating an unapproved part = %v, want NOT_FOUND", err)
	}
	if _, err := approved.CreateApprovedPart(ctx, &webapi.CreateApprovedPartRequest{Parent: "libraries/house", ApprovedPart: &webapi.LibraryApprovedPart{Part: cap100n()}, Draft: "libraries/other/drafts/d"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a write naming another library's draft = %v, want INVALID_ARGUMENT", err)
	}
}

// A batch either writes every request or none: a request that fails leaves the draft as it was. The
// delete then removes one of the two.
func TestApprovedPartBatchIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	approved, _, _ := approvedOver(t)
	flash := &ir.ApprovedPart{PartNumber: "SST26VF064B-104I/SM", Sources: []*ir.PartSource{{Mpn: "SST26VF064B-104I/SM"}}}
	capName, flashName := "libraries/house/approvedParts/GRM155R61H104KE14D", "libraries/house/approvedParts/SST26VF064B-104I%2FSM"
	_, err := approved.BatchUpdateApprovedParts(ctx, &webapi.BatchUpdateApprovedPartsRequest{Parent: "libraries/house", Draft: houseDraft, Requests: []*webapi.UpdateApprovedPartRequest{
		{ApprovedPart: &webapi.LibraryApprovedPart{Name: capName, Part: cap100n()}, AllowMissing: true},
		{ApprovedPart: &webapi.LibraryApprovedPart{Name: flashName, Part: flash}},
	}})
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("a batch whose second request names a missing part = %v, want NOT_FOUND", err)
	}
	if list, err := approved.ListApprovedParts(ctx, &webapi.ListApprovedPartsRequest{Parent: "libraries/house", Draft: houseDraft}); err == nil && len(list.GetApprovedParts()) != 0 {
		t.Errorf("after the failed batch the draft approves %d parts, want 0", len(list.GetApprovedParts()))
	}
	resp, err := approved.BatchUpdateApprovedParts(ctx, &webapi.BatchUpdateApprovedPartsRequest{Parent: "libraries/house", Draft: houseDraft, Requests: []*webapi.UpdateApprovedPartRequest{
		{ApprovedPart: &webapi.LibraryApprovedPart{Name: capName, Part: cap100n()}, AllowMissing: true},
		{ApprovedPart: &webapi.LibraryApprovedPart{Name: flashName, Part: flash}, AllowMissing: true},
	}})
	if err != nil || len(resp.GetApprovedParts()) != 2 {
		t.Fatalf("batch of two = %v (%v), want both written", resp, err)
	}
	list, err := approved.ListApprovedParts(ctx, &webapi.ListApprovedPartsRequest{Parent: "libraries/house", Draft: houseDraft})
	if err != nil || len(list.GetApprovedParts()) != 2 || list.GetApprovedParts()[1].GetName() != flashName {
		t.Fatalf("list = %v (%v), want both, the flash second", list, err)
	}
	if _, err := approved.DeleteApprovedPart(ctx, &webapi.DeleteApprovedPartRequest{Name: capName, Draft: houseDraft}); err != nil {
		t.Fatal(err)
	}
	list, err = approved.ListApprovedParts(ctx, &webapi.ListApprovedPartsRequest{Parent: "libraries/house", Draft: houseDraft})
	if err != nil || len(list.GetApprovedParts()) != 1 || list.GetApprovedParts()[0].GetName() != flashName {
		t.Errorf("after the delete, list = %v (%v), want the flash alone", list, err)
	}
}
