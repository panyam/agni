package relations

import (
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// TestNetRoleStampedIsAuthoritative (WS3-072) checks that the core reads the STAMPED net.role fact,
// not the name, when a net has one. No naming pattern matches a net named "MYSTERY". Stamped
// with the ground role, it still projects a net.ground fact. That proves the read comes from the
// field, not a re-run of the name lexicon, and so makes the left-shift observable. Had the
// projector still called IsGroundName, MYSTERY would yield nothing.
func TestNetRoleStampedIsAuthoritative(t *testing.T) {
	d := &ir.Design{Nets: []*ir.Net{
		{Name: "MYSTERY", Roles: classify.ConventionRoles(ir.Role_ROLE_GROUND), Prov: &ir.Provenance{SourceFile: "t"}},
	}}
	gf := factsByRelation(mustFacts(check.NewModel(d)))[RelNetGround]
	if len(gf) != 1 || gf[0].Subject != "MYSTERY" {
		t.Errorf("stamped ground role must drive net.ground regardless of name, got %+v", gf)
	}
}

// TestNetRoleFallsBackToName (WS3-072) checks that a net with NO stamped roles re-derives its role
// from the name. A hand-authored test IR that skipped the ingestion pass has such nets, so behavior
// is unchanged for every existing fixture. A plain GND net still grounds; a signal net still does
// not.
func TestNetRoleFallsBackToName(t *testing.T) {
	d := &ir.Design{Nets: []*ir.Net{
		{Name: "GND", Prov: &ir.Provenance{SourceFile: "t"}},
		{Name: "SDA", Prov: &ir.Provenance{SourceFile: "t"}},
	}}
	gf := factsByRelation(mustFacts(check.NewModel(d)))[RelNetGround]
	if len(gf) != 1 || gf[0].Subject != "GND" {
		t.Errorf("unstamped GND must fall back to name match, got %+v", gf)
	}
}
