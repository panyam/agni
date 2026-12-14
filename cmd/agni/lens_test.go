package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// The lens offers the keys with a closed set of values on rev 1, domain among them and volts not,
// and colours its 1.8 V and 3.3 V nets by two domains. On rev 2b PMIC_IO_1V8's claims disagree, so it
// is marked to hatch (agni issue 2425).
func TestTheLensColoursTheExerciseBoardByDomain(t *testing.T) {
	ctx := context.Background()
	svc, snap := propertyService(t, "rev-1")
	keys, err := svc.ListLensKeys(ctx, &webapi.ListLensKeysRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, k := range keys.GetKeys() {
		names = append(names, k.GetKey())
		if k.GetKey() == "domain" && (k.GetNets() < 2 || k.GetValues() < 2) {
			t.Errorf("domain = %v, want at least two nets and two values", k)
		}
	}
	if !slices.Contains(names, "domain") || !slices.Contains(names, "role") || slices.Contains(names, "volts") {
		t.Errorf("lens keys = %v, want domain and role, and no volts", names)
	}
	values := func(svc *service.PropertyService, snap string) map[string]*webapi.NetValue {
		t.Helper()
		r, err := svc.ListKeyValues(ctx, &webapi.ListKeyValuesRequest{Snapshot: snap, Key: "domain"})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]*webapi.NetValue{}
		for _, v := range r.GetNets() {
			out[v.GetNet()] = v
		}
		return out
	}
	rev1 := values(svc, snap)
	io, core := rev1["PMIC_IO_1V8"].GetValue(), rev1["PMIC_CORE_3V3"].GetValue()
	if io == "" || core == "" || io == core {
		t.Errorf("rev 1 domains: PMIC_IO_1V8 %q, PMIC_CORE_3V3 %q, want two values", io, core)
	}
	if v, ok := rev1["GND"]; !ok || v.GetValue() != "" {
		t.Errorf("GND = %v, want listed with no domain", v)
	}
	svc2b, snap2b := propertyService(t, "rev-2b")
	rev2b := values(svc2b, snap2b)
	if !rev2b["PMIC_IO_1V8"].GetDisagrees() || rev2b["PMIC_CORE_3V3"].GetDisagrees() {
		t.Errorf("rev 2b: PMIC_IO_1V8 disagrees %v, PMIC_CORE_3V3 %v, want true and false", rev2b["PMIC_IO_1V8"].GetDisagrees(), rev2b["PMIC_CORE_3V3"].GetDisagrees())
	}
	if _, err := svc.ListKeyValues(ctx, &webapi.ListKeyValuesRequest{Snapshot: snap, Key: "volts"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a volts lens = %v, want invalid argument", err)
	}
}
