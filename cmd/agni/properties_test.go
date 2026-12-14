package main

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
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

// On rev 2b the only net whose voltage claims disagree is PMIC_IO_1V8, so the mission's filter lists
// its four volts claims and nothing else. Pages of one row walk the same four, and a token is refused
// under another filter (agni issue 2420).
func TestListClaimsFiltersAndPages(t *testing.T) {
	svc, snap := propertyService(t, "rev-2b")
	ctx := context.Background()
	const filter = `key = "volts" AND disagrees`
	r, err := svc.ListClaims(ctx, &webapi.ListClaimsRequest{Snapshot: snap, Filter: filter})
	if err != nil {
		t.Fatal(err)
	}
	var producers []string
	for _, row := range r.GetClaims().GetRows() {
		c := row.GetCells()
		if c[0] != "net" || c[1] != "PMIC_IO_1V8" || c[3] != "volts" || c[15] != "disagrees" {
			t.Errorf("row %v; want a PMIC_IO_1V8 volts claim that disagrees", c)
		}
		if row.GetCellKinds()[1] != "net" {
			t.Errorf("row %v names its subject's kind as %q", c, row.GetCellKinds()[1])
		}
		producers = append(producers, c[9])
	}
	if got := strings.Join(producers, ","); got != "assign:voltage,assign:rail-volts,datasheet:SYN-LDO-3V0,intent:io_rail" || r.GetTotalSize() != 4 || r.GetNextPageToken() != "" {
		t.Errorf("producers %s, total %d, next %q; want the four volts claims on one page", got, r.GetTotalSize(), r.GetNextPageToken())
	}

	var paged []string
	token := ""
	for page := 0; page < 10; page++ {
		r, err := svc.ListClaims(ctx, &webapi.ListClaimsRequest{Snapshot: snap, Filter: filter, PageSize: 1, PageToken: token})
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range r.GetClaims().GetRows() {
			paged = append(paged, row.GetCells()[9])
		}
		if token = r.GetNextPageToken(); token == "" {
			break
		}
		if page == 0 {
			if _, err := svc.ListClaims(ctx, &webapi.ListClaimsRequest{Snapshot: snap, Filter: "disagrees", PageToken: token}); !errors.Is(err, service.ErrInvalidArgument) {
				t.Errorf("a token under another filter: err = %v; want INVALID_ARGUMENT", err)
			}
		}
	}
	if strings.Join(paged, ",") != strings.Join(producers, ",") {
		t.Errorf("pages of one row gave %v; want %v", paged, producers)
	}

	r, err = svc.ListClaims(ctx, &webapi.ListClaimsRequest{Snapshot: snap, Filter: `subject_kind = pin AND source = datasheet AND subject = U3`})
	if err != nil {
		t.Fatal(err)
	}
	if r.GetTotalSize() != 3 || r.GetClaims().GetRows()[2].GetCells()[4] != "power_out" {
		t.Errorf("U3's datasheet pin claims: %d rows %v; want three, ending at pin 5's power_out", r.GetTotalSize(), r.GetClaims().GetRows())
	}
	if _, err := svc.ListClaims(ctx, &webapi.ListClaimsRequest{Snapshot: snap, Filter: `volt = 3`}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a field claims lack: err = %v; want INVALID_ARGUMENT", err)
	}
}

// A candidate assignment that selects PMIC_IO_1V8 by name and overrides rail-volts beats the four
// claims rail-volts makes there, and its own claim appears. It says 3.0 V where the default pack's
// voltage says 1.8 V, so those two conflict. On rev 1 and rev 2b alike, each row sits
// under its snapshot. An operation on the default pack's assignment, or on one the convention lacks,
// is refused (agni issue 2420).
func TestCompareAssignmentsBeatsTheClaimsAnOverrideNames(t *testing.T) {
	svc, rev2b := propertyService(t, "rev-2b")
	_, rev1 := propertyService(t, "rev-1")
	ctx := context.Background()
	put := &webapi.AssignmentOperation{Op: &webapi.AssignmentOperation_Put{Put: &configpb.Assignment{
		Name: "io-by-hand", NameIs: "PMIC_IO_1V8", Sets: map[string]string{"volts": "3.0V"}, Overrides: []string{"rail-volts"}}}}
	r, err := svc.CompareAssignments(ctx, &webapi.CompareAssignmentsRequest{Snapshots: []string{rev1, rev2b}, Operations: []*webapi.AssignmentOperation{put}})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(r.GetTables()); n != 3 || r.GetTables()[0].GetName() != "claim_changes" {
		t.Fatalf("tables = %d, first %q; want claim_changes, role_changes and finding_changes", n, r.GetTables()[0].GetName())
	}
	got := map[string][]string{}
	for _, row := range r.GetTables()[0].GetRows() {
		c := row.GetCells()
		if c[3] != "PMIC_IO_1V8" {
			t.Errorf("row %v; want only PMIC_IO_1V8 to change", c)
		}
		got[c[0]] = append(got[c[0]], c[1]+" "+c[5]+" "+c[7])
	}
	for _, snap := range []string{rev1, rev2b} {
		if w := "beaten domain assign:rail-volts,beaten role assign:rail-volts,beaten type assign:rail-volts,appeared volts assign:io-by-hand,beaten volts assign:rail-volts,conflicting volts assign:voltage"; strings.Join(got[snap], ",") != w {
			t.Errorf("%s: %v; want %s", snap, got[snap], w)
		}
	}
	overlaps := 0
	for _, row := range r.GetTables()[2].GetRows() {
		if c := row.GetCells(); c[1] == "appeared" && c[2] == "assignment-overlap" && c[4] == "PMIC_IO_1V8" {
			overlaps++
		}
	}
	if overlaps != 2 {
		t.Errorf("finding_changes %v; want an assignment-overlap finding on PMIC_IO_1V8 appearing in each snapshot", r.GetTables()[2].GetRows())
	}
	for _, op := range []*webapi.AssignmentOperation{
		{Op: &webapi.AssignmentOperation_Remove{Remove: "voltage"}},
		{Op: &webapi.AssignmentOperation_Remove{Remove: "no-such-assignment"}},
		{Op: &webapi.AssignmentOperation_Put{Put: &configpb.Assignment{NameIs: "VBAT"}}},
	} {
		if _, err := svc.CompareAssignments(ctx, &webapi.CompareAssignmentsRequest{Snapshots: []string{rev1}, Operations: []*webapi.AssignmentOperation{op}}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("%v: err = %v; want INVALID_ARGUMENT", op, err)
		}
	}
}

// agni explain prints each claim with its source, producer and layer, and the disagreement in words.
// --pin takes the datasheet's pin name, and --claims lists what a filter selects.
func TestExplainCLIPrintsClaimsAndTheirDisagreement(t *testing.T) {
	out, err := runAgni(t, "explain", propertiesRev+"rev-2b", "--net", "PMIC_IO_1V8")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`(?m)^PMIC_IO_1V8, a net$`),
		regexp.MustCompile(`(?m)^  volts +1\.8 \(1\.71 to 1\.89\) +name +assign:rail-volts +project \(properties\) +counts$`),
		regexp.MustCompile(`(?m)^  volts +3 \(2\.94 to 3\.06\) +datasheet +datasheet:SYN-LDO-3V0 +datasheet \(SYN-LDO-3V0\) +counts$`),
		regexp.MustCompile(`(?m)^  volts +1\.8 +declared +intent:io_rail +intent +counts$`),
		regexp.MustCompile(`(?m)^  volts disagrees: the design declares 1\.8 V \(intent:io_rail\), and the datasheet says 2\.94 to 3\.06 V`),
	} {
		if !want.MatchString(out) {
			t.Errorf("agni explain --net PMIC_IO_1V8 lacks %s:\n%s", want, out)
		}
	}
	out, err = runAgni(t, "explain", propertiesRev+"rev-1", "--pin", "U3.VOUT")
	if err != nil || !strings.Contains(out, "U3 pin 5\n") || !regexp.MustCompile(`(?m)^  role +power_out +datasheet +datasheet:SYN-LDO-1V8 `).MatchString(out) {
		t.Errorf("agni explain --pin U3.VOUT: %v\n%s", err, out)
	}
	out, err = runAgni(t, "explain", propertiesRev+"rev-2b", "--claims", `key = "volts" AND disagrees`)
	if err != nil || !strings.HasSuffix(out, "\n4 claims\n") || !strings.Contains(out, "3 (2.94 to 3.06)") {
		t.Errorf("agni explain --claims: %v\n%s", err, out)
	}
	out, err = runAgni(t, "explain", propertiesRev+"rev-2b", "--claims", `subject = U3 AND key = class`, "--format", "csv")
	if err != nil || !strings.HasPrefix(out, "subject_kind,subject,pin,key,value,") || !strings.Contains(out, "component,U3,,class,regulator,") {
		t.Errorf("agni explain --claims --format csv: %v\n%s", err, out)
	}
	for _, args := range [][]string{{"--net", "VBAT", "--component", "U3"}, {}, {"--pin", "U3"}, {"--net", "VBAT", "--format", "csv"}} {
		if _, err := runAgni(t, append([]string{"explain", propertiesRev + "rev-1"}, args...)...); err == nil {
			t.Errorf("agni explain %v ran; want it refused", args)
		}
	}
}
