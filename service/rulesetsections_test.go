package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

const teamDraft = "rulesets/team/drafts/d"

// partsOver is the three rule set part services over rule set team, which declares edge class tvs-path
// and group kind usb with an assert over it.
func partsOver(t *testing.T) (*service.RuleSetEdgeClassService, *service.RuleSetGroupKindService, *service.RuleSetAssertService, *service.PackDraftService, *service.RuleSetService) {
	t.Helper()
	libs, sets := libraryAndRuleSets(t, blobs{})
	cfg := &webapi.RuleSetConfig{
		EdgeClasses: map[string]*configpb.EdgeClass{"tvs-path": {Part: &configpb.PartFilter{Class: []string{"tvs"}}, ThroughRails: true}},
		GroupKinds:  map[string]*configpb.GroupKind{"usb": {Key: "usb", Role: "signal", Roles: []string{"dp", "dn"}}},
		Asserts:     []*configpb.Assert{{Name: "usb-esd", Template: "esd-protected", Params: &configpb.AssertParams{Kind: "usb", Clamp: "tvs-path"}}},
	}
	if _, err := sets.CreateRuleSet(context.Background(), &webapi.CreateRuleSetRequest{RuleSetId: "team", RuleSet: &webapi.RuleSet{Config: cfg}}); err != nil {
		t.Fatal(err)
	}
	drafts := service.NewPackDraftService(nil, libs, sets)
	e, g, a := service.NewRuleSetPartServices(drafts)
	return e, g, a, drafts, sets
}

// A group kind and an assert over it go into one draft and leave the rule set alone until the draft
// commits. A read through the draft shows both.
func TestRuleSetPartWritesGoIntoADraftAndCommit(t *testing.T) {
	ctx := context.Background()
	_, kinds, asserts, drafts, sets := partsOver(t)
	if _, err := kinds.CreateRuleSetGroupKind(ctx, &webapi.CreateRuleSetGroupKindRequest{Parent: "rulesets/team", GroupKindId: "i2c",
		GroupKind: &webapi.RuleSetGroupKind{GroupKind: &configpb.GroupKind{Key: "bus", Role: "signal", Roles: []string{"scl", "sda"}}}, Draft: teamDraft}); err != nil {
		t.Fatal(err)
	}
	got, err := asserts.CreateRuleSetAssert(ctx, &webapi.CreateRuleSetAssertRequest{Parent: "rulesets/team", AssertId: "i2c-pulled-up",
		Assertion: &webapi.RuleSetAssert{Assertion: &configpb.Assert{Template: "pulled-up", Params: &configpb.AssertParams{Kind: "i2c", Roles: []string{"scl", "sda"}}}}, Draft: teamDraft})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetName() != "rulesets/team/asserts/i2c-pulled-up" || got.GetAssertion().GetName() != "i2c-pulled-up" {
		t.Errorf("created %s named %q, want rulesets/team/asserts/i2c-pulled-up named i2c-pulled-up", got.GetName(), got.GetAssertion().GetName())
	}
	rs, _ := sets.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/team"})
	if n := len(rs.GetConfig().GetAsserts()); n != 1 {
		t.Errorf("before the commit the rule set has %d asserts, want 1", n)
	}
	list, err := asserts.ListRuleSetAsserts(ctx, &webapi.ListRuleSetPartsRequest{Parent: "rulesets/team", Draft: teamDraft})
	if err != nil || len(list.GetAsserts()) != 2 || list.GetAsserts()[1].GetName() != "rulesets/team/asserts/i2c-pulled-up" {
		t.Fatalf("through the draft the asserts are %v (%v), want usb-esd then i2c-pulled-up", list.GetAsserts(), err)
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: teamDraft}); err != nil {
		t.Fatal(err)
	}
	k, err := kinds.GetRuleSetGroupKind(ctx, &webapi.GetRuleSetPartRequest{Name: "rulesets/team/group-kinds/i2c"})
	if err != nil || k.GetGroupKind().GetKey() != "bus" {
		t.Errorf("after the commit group kind i2c = %v (%v), want key bus", k, err)
	}
}

// A write the rule set would not load with is refused where it is made, naming the part: an assert
// over a kind nobody declares, a parameter its template does not read, and a removal of a kind or an
// edge class an assert still names.
func TestRuleSetPartWritesMustLoad(t *testing.T) {
	ctx := context.Background()
	classes, kinds, asserts, drafts, _ := partsOver(t)
	assert := func(id string, a *configpb.Assert) error {
		_, err := asserts.CreateRuleSetAssert(ctx, &webapi.CreateRuleSetAssertRequest{Parent: "rulesets/team", AssertId: id, Assertion: &webapi.RuleSetAssert{Assertion: a}, Draft: teamDraft})
		return err
	}
	for what, err := range map[string]error{
		"an assert over a kind nobody declares":  assert("can-term", &configpb.Assert{Template: "terminated", Params: &configpb.AssertParams{Kind: "can", High: "h", Low: "l"}}),
		"a parameter its template does not read": assert("usb-roles", &configpb.Assert{Template: "not-dangling", Params: &configpb.AssertParams{Kind: "usb", Roles: []string{"dp"}}}),
		"removing a kind an assert names": func() error {
			_, err := kinds.DeleteRuleSetGroupKind(ctx, &webapi.DeleteRuleSetPartRequest{Name: "rulesets/team/group-kinds/usb", Draft: teamDraft})
			return err
		}(),
		"removing an edge class an assert names": func() error {
			_, err := classes.DeleteRuleSetEdgeClass(ctx, &webapi.DeleteRuleSetPartRequest{Name: "rulesets/team/edge-classes/tvs-path", Draft: teamDraft})
			return err
		}(),
	} {
		if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "does not load") {
			t.Errorf("%s = %v, want invalid argument saying the rule set does not load", what, err)
		}
	}
	// Nothing was added, so the first write made the draft and left it empty.
	if d, err := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: teamDraft}); err == nil && len(d.GetOperations()) != 0 {
		t.Errorf("after four refused writes the draft has %d operations, want none", len(d.GetOperations()))
	}
	if err := assert("usb-esd", &configpb.Assert{Template: "not-dangling", Params: &configpb.AssertParams{Kind: "usb"}}); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("creating usb-esd again = %v, want already exists", err)
	}
	if _, err := kinds.UpdateRuleSetGroupKind(ctx, &webapi.UpdateRuleSetGroupKindRequest{GroupKind: &webapi.RuleSetGroupKind{Name: "rulesets/team/group-kinds/nope"}, Draft: teamDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("updating a missing kind = %v, want not found", err)
	}
}

// A masked update changes only the fields it names and keeps an assert's place, and a batch with one
// bad request adds nothing.
func TestRuleSetPartUpdatesAndBatches(t *testing.T) {
	ctx := context.Background()
	classes, _, asserts, drafts, _ := partsOver(t)
	up, err := classes.UpdateRuleSetEdgeClass(ctx, &webapi.UpdateRuleSetEdgeClassRequest{
		EdgeClass:  &webapi.RuleSetEdgeClass{Name: "rulesets/team/edge-classes/tvs-path", EdgeClass: &configpb.EdgeClass{PairedPins: true}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"edge_class.paired_pins"}}, Draft: teamDraft})
	if err != nil || !up.GetEdgeClass().GetPairedPins() || !up.GetEdgeClass().GetThroughRails() || len(up.GetEdgeClass().GetPart().GetClass()) != 1 {
		t.Errorf("a masked update of paired_pins = %v (%v), want it set with through_rails and the part filter kept", up, err)
	}
	_, err = asserts.BatchUpdateRuleSetAsserts(ctx, &webapi.BatchUpdateRuleSetAssertsRequest{Parent: "rulesets/team", Draft: teamDraft, Requests: []*webapi.UpdateRuleSetAssertRequest{
		{Assertion: &webapi.RuleSetAssert{Name: "rulesets/team/asserts/usb-live", Assertion: &configpb.Assert{Template: "not-dangling", Params: &configpb.AssertParams{Kind: "usb"}}}, AllowMissing: true},
		{Assertion: &webapi.RuleSetAssert{Name: "rulesets/team/asserts/missing", Assertion: &configpb.Assert{Template: "not-dangling", Params: &configpb.AssertParams{Kind: "usb"}}}},
	}})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a batch with a missing assert = %v, want not found", err)
	}
	d, _ := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: teamDraft})
	if n := len(d.GetOperations()); n != 1 {
		t.Errorf("after the refused batch the draft has %d operations, want the edge class's 1", n)
	}
	if _, err := asserts.GetRuleSetAssert(ctx, &webapi.GetRuleSetPartRequest{Name: "rulesets/team/asserts/usb-live", Draft: teamDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("the refused batch's first assert = %v, want not found", err)
	}
	if _, err := asserts.ListRuleSetAsserts(ctx, &webapi.ListRuleSetPartsRequest{Parent: "rulesets/team", Draft: "libraries/house/drafts/d"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a read through a library's draft = %v, want invalid argument", err)
	}
}
