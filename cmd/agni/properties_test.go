package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

const propertiesRev = "../../examples/properties-project/boards/"

// propertyService reads one design of the properties example into an in-process PropertyService, as
// agni explain does, and returns the service and the snapshot's name.
func propertyService(t *testing.T, design string) (*service.PropertyService, string) {
	t.Helper()
	ll := &localLoader{loader: newLoader()}
	checks := service.NewCheckService(ll, check.DefaultCatalog(), nil, "", nil, cliProjects())
	uri, err := cliArgURI(propertiesRev + design)
	if err != nil {
		t.Fatal(err)
	}
	snap, drop, err := ingest(context.Background(), checks.Snapshots(), &webapi.Snapshot{Uri: uri})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(drop)
	return service.NewPropertyService(checks), snap
}

// PMIC_IO_1V8 on rev 2b keeps its 1.8 V name and intent on a 3.0 V LDO. ExplainEntity lists each
// claim with the layer that made it, and its agreement names the intent against the datasheet, as
// volts-agreement's finding does (agni 2420).
func TestExplainEntityGivesEachClaimItsLayerAndTheDisagreement(t *testing.T) {
	svc, snap := propertyService(t, "rev-2b")
	r, err := svc.ExplainEntity(context.Background(), &webapi.ExplainEntityRequest{Snapshot: snap, Subject: &checkspb.Subject{Kind: "net", Ref: "PMIC_IO_1V8"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.GetSubject().GetRef() != "PMIC_IO_1V8" || len(r.GetRoles()) == 0 {
		t.Errorf("subject %v with %d roles; want PMIC_IO_1V8 with its roles", r.GetSubject(), len(r.GetRoles()))
	}
	want := map[string][2]string{
		"assign:rail-volts":     {"CLAIM_LAYER_PROJECT", "properties"},
		"assign:voltage":        {"CLAIM_LAYER_BUILTIN", ""},
		"intent:io_rail":        {"CLAIM_LAYER_INTENT", ""},
		"datasheet:SYN-LDO-3V0": {"CLAIM_LAYER_DATASHEET", "SYN-LDO-3V0"},
	}
	seen := map[string]bool{}
	for _, c := range r.GetClaims() {
		p := c.GetProperty().GetSource().GetProducer()
		w, ok := want[p]
		if !ok {
			continue
		}
		seen[p] = true
		if got := [2]string{c.GetLayer().String(), c.GetLayerName()}; got != w || !c.GetCounts() {
			t.Errorf("%s %s: layer %v, counts %v; want %v and counting", p, c.GetProperty().GetKey(), got, c.GetCounts(), w)
		}
	}
	if len(seen) != len(want) {
		t.Errorf("saw claims from %v; want every one of %v", seen, want)
	}
	if len(r.GetAgreements()) != 1 {
		t.Fatalf("agreements = %v; want one, on volts", r.GetAgreements())
	}
	a := r.GetAgreements()[0]
	if a.GetKey() != "volts" || a.GetAgrees() || a.GetKinds() != 3 || a.GetFirst() != "intent:io_rail" || a.GetSecond() != "datasheet:SYN-LDO-3V0" ||
		!strings.HasPrefix(a.GetStatement(), "the design declares 1.8 V (intent:io_rail), and the datasheet says 2.94 to 3.06 V") {
		t.Errorf("volts agreement = %v; want the intent against the datasheet, disagreeing, over 3 kinds", a)
	}
}

// A pin resolves by its datasheet name as trace does, and a component's claims include its datasheet
// class.
func TestExplainEntityExplainsAPinAndAComponent(t *testing.T) {
	svc, snap := propertyService(t, "rev-1")
	ctx := context.Background()
	r, err := svc.ExplainEntity(ctx, &webapi.ExplainEntityRequest{Snapshot: snap, Subject: &checkspb.Subject{Kind: "pin", Ref: "U3", Pin: "VOUT"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.GetSubject().GetPin() != "5" || !hasClaim(r, "role", "power_out", "datasheet:SYN-LDO-1V8") {
		t.Errorf("U3 VOUT = %v; want pin 5 with the datasheet's power_out role", r)
	}
	r, err = svc.ExplainEntity(ctx, &webapi.ExplainEntityRequest{Snapshot: snap, Subject: &checkspb.Subject{Kind: "component", Ref: "U3"}})
	if err != nil {
		t.Fatal(err)
	}
	if !hasClaim(r, "class", "regulator", "datasheet:SYN-LDO-1V8") || len(r.GetRoles()) != 0 {
		t.Errorf("U3 = %v; want the datasheet's regulator class and no roles", r)
	}
	for _, c := range []struct {
		sub  *checkspb.Subject
		want error
	}{
		{&checkspb.Subject{Kind: "net", Ref: "NO_SUCH_NET"}, service.ErrNotFound},
		{&checkspb.Subject{Kind: "component", Ref: "U99"}, service.ErrNotFound},
		{&checkspb.Subject{Kind: "pin", Ref: "U3", Pin: "NOPE"}, service.ErrNotFound},
		{&checkspb.Subject{Kind: "pin", Ref: "U3"}, service.ErrInvalidArgument},
		{&checkspb.Subject{Kind: "bus", Ref: "D"}, service.ErrInvalidArgument},
	} {
		if _, err := svc.ExplainEntity(ctx, &webapi.ExplainEntityRequest{Snapshot: snap, Subject: c.sub}); !errors.Is(err, c.want) {
			t.Errorf("%v: err = %v; want %v", c.sub, err, c.want)
		}
	}
}

func hasClaim(r *webapi.ExplainEntityResponse, key, value, producer string) bool {
	for _, c := range r.GetClaims() {
		p := c.GetProperty()
		if p.GetKey() == key && p.GetValue() == value && p.GetSource().GetProducer() == producer {
			return true
		}
	}
	return false
}
