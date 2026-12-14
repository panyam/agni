package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// A rule set keeps its edge classes, group kinds and asserts, and refuses a broken one by name
// (agni 2491).
func TestARuleSetKeepsItsGroupKinds(t *testing.T) {
	ctx := context.Background()
	_, sets := libraryAndRuleSets(t, blobs{})
	kinds := map[string]*configpb.GroupKind{
		"can-line": {Key: "bus", Role: "signal", Roles: []string{"CANH", "CANL"}},
	}
	asserts := []*configpb.Assert{{Name: "roles", Template: "roles-present", Params: &configpb.AssertParams{Kind: "can-line", Roles: []string{"CANH", "CANL"}}}}
	got, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "can", RuleSet: &webapi.RuleSet{
		Config: &webapi.RuleSetConfig{GroupKinds: kinds, Asserts: asserts},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetConfig().GetGroupKinds()["can-line"].GetKey() != "bus" || got.GetConfig().GetAsserts()[0].GetName() != "roles" {
		t.Errorf("created rule set config = %v, want its kind and its assert", got.GetConfig())
	}
	asserts[0].Params.Kind = "lin-line"
	_, err = sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "lin", RuleSet: &webapi.RuleSet{
		Config: &webapi.RuleSetConfig{GroupKinds: kinds, Asserts: asserts},
	}})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), `kind "lin-line"`) {
		t.Errorf("an assert on an undeclared kind = %v, want an invalid argument naming it", err)
	}
}
