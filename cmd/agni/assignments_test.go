package main

import (
	"context"
	"errors"
	"testing"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// Each claim on rev 2b's PMIC_IO_1V8 names the assignment that made it, and GetAssignment on that
// name returns the assignment with the layer it is defined in and each pattern's layer (agni 2421).
func TestAClaimLinksToItsAssignment(t *testing.T) {
	svc, snap := propertyService(t, "rev-2b")
	ctx := context.Background()
	r, err := svc.ExplainEntity(ctx, &webapi.ExplainEntityRequest{Snapshot: snap, Subject: &checkspb.Subject{Kind: "net", Ref: "PMIC_IO_1V8"}})
	if err != nil {
		t.Fatal(err)
	}
	links := map[string]string{}
	for _, c := range r.GetClaims() {
		links[c.GetProperty().GetSource().GetProducer()] = c.GetAssignment()
	}
	for producer, want := range map[string]string{
		"assign:rail-volts": "rail-volts", "assign:voltage": "voltage", "assign:rail": "rail",
		"intent:io_rail": "", "datasheet:SYN-LDO-3V0": "",
	} {
		if got, ok := links[producer]; !ok || got != want {
			t.Errorf("claim by %s links to %q, want %q", producer, got, want)
		}
	}

	rv, err := svc.GetAssignment(ctx, &webapi.GetAssignmentRequest{Snapshot: snap, Assignment: "rail-volts"})
	if err != nil {
		t.Fatal(err)
	}
	if rv.GetLayer() != webapi.ClaimLayer_CLAIM_LAYER_PROJECT || rv.GetLayerName() != "properties" || len(rv.GetPatterns()) != 1 || rv.GetPatterns()[0].GetLayer() != webapi.ClaimLayer_CLAIM_LAYER_PROJECT {
		t.Errorf("rail-volts = %v, want the project's, its pattern the project's", rv)
	}
	// rail is the default pack's, and the properties project adds one pattern to it.
	rail, err := svc.GetAssignment(ctx, &webapi.GetAssignmentRequest{Snapshot: snap, Assignment: "rail"})
	if err != nil {
		t.Fatal(err)
	}
	pats := rail.GetPatterns()
	if rail.GetLayer() != webapi.ClaimLayer_CLAIM_LAYER_BUILTIN || len(pats) < 2 || pats[0].GetLayer() != webapi.ClaimLayer_CLAIM_LAYER_BUILTIN ||
		pats[len(pats)-1].GetPattern() != "_[0-9]+V[0-9]$" || pats[len(pats)-1].GetLayer() != webapi.ClaimLayer_CLAIM_LAYER_PROJECT {
		t.Errorf("rail = %v, want the default pack's with the project's pattern last", rail)
	}
	if _, err := svc.GetAssignment(ctx, &webapi.GetAssignmentRequest{Snapshot: snap, Assignment: "nope"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("an unknown assignment = %v, want not found", err)
	}
	all, err := svc.ListAssignments(ctx, &webapi.ListAssignmentsRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	n := len(all.GetAssignments())
	if n < 3 || all.GetAssignments()[0].GetLayer() != webapi.ClaimLayer_CLAIM_LAYER_BUILTIN || all.GetAssignments()[n-1].GetAssignment().GetName() != "elephant" {
		t.Errorf("ListAssignments gave %d, want the default pack's first and the project's elephant last", n)
	}
}
