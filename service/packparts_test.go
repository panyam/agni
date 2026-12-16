package service_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// A lexicon's assignments and keys read one by one, by name, and a missing one is NOT_FOUND (agni
// 2421, 2677). A library holding the lexicon renders as a project.yaml that reads back to it.
func TestALexiconReadsPartByPart(t *testing.T) {
	ctx := context.Background()
	libs, _ := libraryAndRuleSets(t, blobs{})
	s := sectionsOver(t)
	assigns, keyService := s.lex, s.lex
	lex := &configpb.NamingLexicon{
		Keys: map[string]*configpb.KeySpec{"zone": {Type: "enum", Values: []string{"pmc", "io"}}, "bank": {Type: "string"}},
		Assign: []*configpb.Assignment{
			{Name: "zone", Match: []string{"^(?P<zone>PMC|IO)_"}},
			{Name: "bank", Match: []string{"^B(?P<bank>[0-9])_"}},
			{Name: "battery", NameIs: "VBAT", Sets: map[string]string{"volts": "3.7"}},
		},
	}
	if _, err := libs.CreateLibrary(ctx, &webapi.CreateLibraryRequest{LibraryId: "house", Library: &webapi.Library{Title: "House", Config: &webapi.LibraryConfig{Lexicon: lex}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.lex.CreateLexicon(ctx, &webapi.CreateLexiconRequest{LexiconId: "zones", Lexicon: &webapi.Lexicon{Lexicon: lex}}); err != nil {
		t.Fatal(err)
	}
	page, err := assigns.ListLexiconAssignments(ctx, &webapi.ListLexiconAssignmentsRequest{Parent: "lexicons/zones", PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.GetAssignments()) != 2 || page.GetAssignments()[0].GetName() != "lexicons/zones/assignments/zone" || page.GetNextPageToken() == "" {
		t.Fatalf("first page = %v", page)
	}
	rest, err := assigns.ListLexiconAssignments(ctx, &webapi.ListLexiconAssignmentsRequest{Parent: "lexicons/zones", PageSize: 2, PageToken: page.GetNextPageToken()})
	if err != nil || len(rest.GetAssignments()) != 1 || rest.GetAssignments()[0].GetAssignment().GetName() != "battery" || rest.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, %v; want battery alone", rest, err)
	}
	got, err := assigns.GetLexiconAssignment(ctx, &webapi.GetLexiconAssignmentRequest{Name: "lexicons/zones/assignments/battery"})
	if err != nil || got.GetAssignment().GetNameIs() != "VBAT" {
		t.Errorf("GetLexiconAssignment(battery) = %v, %v", got, err)
	}
	if _, err := assigns.GetLexiconAssignment(ctx, &webapi.GetLexiconAssignmentRequest{Name: "lexicons/zones/assignments/nope"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a missing assignment = %v, want not found", err)
	}
	if _, err := assigns.GetLexiconAssignment(ctx, &webapi.GetLexiconAssignmentRequest{Name: "lexicons/zones/keys/zone"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a key's name as an assignment = %v, want invalid argument", err)
	}
	keys, err := keyService.ListLexiconKeys(ctx, &webapi.ListLexiconKeysRequest{Parent: "lexicons/zones"})
	if err != nil || len(keys.GetKeys()) != 2 || keys.GetKeys()[0].GetName() != "lexicons/zones/keys/bank" {
		t.Errorf("ListLexiconKeys = %v, %v; want bank then zone", keys, err)
	}
	zone, err := keyService.GetLexiconKey(ctx, &webapi.GetLexiconKeyRequest{Name: "lexicons/zones/keys/zone"})
	if err != nil || zone.GetSpec().GetType() != "enum" {
		t.Errorf("GetLexiconKey(zone) = %v, %v", zone, err)
	}

	r, err := libs.RenderLibrary(ctx, &webapi.RenderLibraryRequest{Name: "libraries/house"})
	if err != nil {
		t.Fatal(err)
	}
	id, p, _, err := projects.ParseProject(bytes.NewReader(r.GetContent()))
	if err != nil {
		t.Fatalf("the rendered library does not read back: %v\n%s", err, r.GetContent())
	}
	if id != "house" || p.GetTitle() != "House" || !proto.Equal(p.GetConfig().GetConventions().GetLexicon(), lex) {
		t.Errorf("read back %s %q with lexicon %v, want house's\n%s", id, p.GetTitle(), p.GetConfig().GetConventions().GetLexicon(), r.GetContent())
	}
}

// A library's BOM mapping and approved parts render into its project.yaml and read back the same, so
// an export carries them (agni issue 2638).
func TestALibraryRendersItsBomMappingAndApprovedParts(t *testing.T) {
	ctx := context.Background()
	libs, _ := libraryAndRuleSets(t, blobs{})
	cfg := &webapi.LibraryConfig{
		Bom: &configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN", QuantityColumn: "Qty", PartNumberColumn: "PN"},
		ApprovedParts: []*ir.ApprovedPart{{PartNumber: "CAP-100N", Sources: []*ir.PartSource{
			{Mpn: "GRM155R61H104KE14D", Manufacturer: "Murata"}, {Mpn: "CL05B104KB5NNNC", Manufacturer: "Samsung"},
		}}},
	}
	if _, err := libs.CreateLibrary(ctx, &webapi.CreateLibraryRequest{LibraryId: "lab", Library: &webapi.Library{Config: cfg}}); err != nil {
		t.Fatal(err)
	}
	r, err := libs.RenderLibrary(ctx, &webapi.RenderLibraryRequest{Name: "libraries/lab"})
	if err != nil {
		t.Fatal(err)
	}
	_, p, _, err := projects.ParseProject(bytes.NewReader(r.GetContent()))
	if err != nil {
		t.Fatalf("the rendered library does not read back: %v\n%s", err, r.GetContent())
	}
	if !proto.Equal(p.GetConfig().GetBom(), cfg.GetBom()) {
		t.Errorf("bom_mapping read back as %v, want %v\n%s", p.GetConfig().GetBom(), cfg.GetBom(), r.GetContent())
	}
	got := p.GetConfig().GetApprovedParts()
	if len(got) != 1 || !proto.Equal(got[0], cfg.GetApprovedParts()[0]) {
		t.Errorf("approved_parts read back as %v, want CAP-100N with Murata and Samsung\n%s", got, r.GetContent())
	}
}

// An approved part's id goes into project.yaml only when its part number doesn't already give it, so
// an export of a part created over the RPC reads as one written by hand (agni issue 2645).
func TestARenderedApprovedPartNamesOnlyAnIDOfItsOwn(t *testing.T) {
	ctx := context.Background()
	libs, _ := libraryAndRuleSets(t, blobs{})
	cfg := &webapi.LibraryConfig{ApprovedParts: []*ir.ApprovedPart{
		{Id: "SST26VF064B-104I%2FSM", PartNumber: "SST26VF064B-104I/SM", Sources: []*ir.PartSource{{Mpn: "SST26VF064B-104I/SM"}}},
		{Id: "cap-100n", PartNumber: "CAP-100N", Sources: []*ir.PartSource{{Mpn: "GRM155R61H104KE14D"}}},
	}}
	if _, err := libs.CreateLibrary(ctx, &webapi.CreateLibraryRequest{LibraryId: "lab", Library: &webapi.Library{Config: cfg}}); err != nil {
		t.Fatal(err)
	}
	r, err := libs.RenderLibrary(ctx, &webapi.RenderLibraryRequest{Name: "libraries/lab"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(r.GetContent(), []byte("%2F")) || !bytes.Contains(r.GetContent(), []byte("cap-100n")) {
		t.Errorf("rendered yaml should leave out the flash's default id and keep cap-100n's:\n%s", r.GetContent())
	}
	_, p, _, err := projects.ParseProject(bytes.NewReader(r.GetContent()))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.GetConfig().GetApprovedParts(); len(got) != 2 || got[0].GetId() != "" || got[1].GetId() != "cap-100n" {
		t.Errorf("read back as %v, want the flash with no id and cap-100n's kept", got)
	}
}

// A rule set's edge classes, group kinds and asserts read one by one, and the rule set renders as a
// project.yaml that reads back to the same parts.
func TestARuleSetReadsPartByPart(t *testing.T) {
	ctx := context.Background()
	libs, sets := libraryAndRuleSets(t, blobs{})
	edgeClasses, groupKinds, asserts := service.NewRuleSetPartServices(service.NewPackDraftService(nil, libs, sets))
	cfg := &webapi.RuleSetConfig{
		EdgeClasses: map[string]*configpb.EdgeClass{"tvs": {Part: &configpb.PartFilter{Class: []string{"tvs"}}}},
		GroupKinds:  map[string]*configpb.GroupKind{"can-line": {Key: "bus", Role: "signal", Roles: []string{"CANH", "CANL"}}},
		Asserts: []*configpb.Assert{
			{Name: "roles", Template: "roles-present", Params: &configpb.AssertParams{Kind: "can-line", Roles: []string{"CANH", "CANL"}}},
			{Name: "protected", Template: "esd-protected", Params: &configpb.AssertParams{Kind: "can-line", Clamp: "tvs"}},
		},
	}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "can", RuleSet: &webapi.RuleSet{Config: cfg}}); err != nil {
		t.Fatal(err)
	}
	ec, err := edgeClasses.ListRuleSetEdgeClasses(ctx, &webapi.ListRuleSetPartsRequest{Parent: "rulesets/can"})
	if err != nil || len(ec.GetEdgeClasses()) != 1 || ec.GetEdgeClasses()[0].GetName() != "rulesets/can/edge-classes/tvs" {
		t.Errorf("edge classes = %v, %v", ec, err)
	}
	gk, err := groupKinds.GetRuleSetGroupKind(ctx, &webapi.GetRuleSetPartRequest{Name: "rulesets/can/group-kinds/can-line"})
	if err != nil || gk.GetGroupKind().GetKey() != "bus" {
		t.Errorf("group kind = %v, %v", gk, err)
	}
	as, err := asserts.ListRuleSetAsserts(ctx, &webapi.ListRuleSetPartsRequest{Parent: "rulesets/can"})
	if err != nil || len(as.GetAsserts()) != 2 || as.GetAsserts()[1].GetName() != "rulesets/can/asserts/protected" {
		t.Errorf("asserts = %v, %v; want roles then protected, in the rule set's order", as, err)
	}
	if _, err := asserts.GetRuleSetAssert(ctx, &webapi.GetRuleSetPartRequest{Name: "rulesets/can/asserts/nope"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a missing assert = %v, want not found", err)
	}
	r, err := sets.RenderRuleSet(ctx, &webapi.RenderRuleSetRequest{Name: "rulesets/can"})
	if err != nil {
		t.Fatal(err)
	}
	_, p, _, err := projects.ParseProject(bytes.NewReader(r.GetContent()))
	if err != nil {
		t.Fatalf("the rendered rule set does not read back: %v\n%s", err, r.GetContent())
	}
	back := p.GetConfig()
	if !proto.Equal(&webapi.AnalysisConfig{EdgeClasses: back.GetEdgeClasses(), GroupKinds: back.GetGroupKinds(), Asserts: back.GetAsserts()},
		&webapi.AnalysisConfig{EdgeClasses: cfg.GetEdgeClasses(), GroupKinds: cfg.GetGroupKinds(), Asserts: cfg.GetAsserts()}) {
		t.Errorf("read back %v, want the rule set's parts\n%s", back, r.GetContent())
	}
}
