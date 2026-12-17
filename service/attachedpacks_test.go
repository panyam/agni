package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A snapshot naming a design reads under the records the design's read config names, then its
// project's default rule sets, then the rule sets it names. Leaving out the defaults keeps the read
// config's records, and a lexicon named as a rule set is refused (agni issues 2433, 2451, 2678).
func TestASnapshotLayersTheAttachedPacksUnderItsOwn(t *testing.T) {
	ctx := context.Background()
	attached := func(_ context.Context, design string, defaults bool) ([]string, error) {
		if design != "designs/d" {
			t.Errorf("AttachedPacks asked about %s", design)
		}
		if !defaults {
			return []string{"lexicons/mb"}, nil
		}
		return []string{"lexicons/mb", "rulesets/team"}, nil
	}
	snaps := &SnapshotService{projects: &ProjectResolver{AttachedPacks: attached}}
	for _, tc := range []struct {
		def  *webapi.Snapshot
		want []string
	}{
		{&webapi.Snapshot{Design: "designs/d"}, []string{"lexicons/mb", "rulesets/team"}},
		{&webapi.Snapshot{Design: "designs/d", RuleSets: []string{"rulesets/trial", "rulesets/team"}}, []string{"lexicons/mb", "rulesets/team", "rulesets/trial"}},
		{&webapi.Snapshot{Design: "designs/d", RuleSets: []string{"rulesets/trial"}, IgnoreDefaultRuleSets: true}, []string{"lexicons/mb", "rulesets/trial"}},
		{&webapi.Snapshot{Uri: "mount://m/x.edn", RuleSets: []string{"rulesets/trial"}}, []string{"rulesets/trial"}},
	} {
		got, err := snaps.packNamesOf(ctx, tc.def)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("packNamesOf(%v) = %v, %v; want %v", tc.def, got, err, tc.want)
		}
	}
	if _, err := snaps.packNamesOf(ctx, &webapi.Snapshot{Design: "designs/d", RuleSets: []string{"lexicons/mb"}}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("a lexicon named as a rule set = %v; want INVALID_ARGUMENT", err)
	}
}
