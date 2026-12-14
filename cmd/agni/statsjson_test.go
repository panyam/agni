package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/encoding/protojson"
)

func statsJSONOf(t *testing.T, args ...string) *webapi.GetSummaryResponse {
	t.Helper()
	out := runCLI(t, statsCmd(), append([]string{tutorialGateway + "gateway.edn", "--format", "json"}, args...)...)
	var resp webapi.GetSummaryResponse
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("not a GetSummaryResponse: %v\n%s", err, out)
	}
	return &resp
}

// TestStatsJSONIsGetDesign covers agni issue 836 from the CLI. `stats --format json` is the message
// GetSummary returns, the summary alone by default and the IR when --mask asks for it.
func TestStatsJSONIsGetDesign(t *testing.T) {
	sum := statsJSONOf(t)
	if sum.GetComponentCount() == 0 || sum.GetDesign() != nil {
		t.Errorf("default = %d components, design %v; want the summary and no IR", sum.GetComponentCount(), sum.GetDesign() != nil)
	}
	ir := statsJSONOf(t, "--mask", "design.nets", "--net", "PMIC_EN")
	nets := ir.GetDesign().GetNets()
	if len(nets) != 1 || nets[0].GetName() != "PMIC_EN" || len(nets[0].GetConnections()) == 0 {
		t.Errorf("--mask design.nets --net PMIC_EN gave %v, want that one net with its connections", nets)
	}
	if len(ir.GetDesign().GetComponents()) != 0 {
		t.Error("components came back for a mask that named only nets")
	}
}

func TestStatsRefusesAMaskOnText(t *testing.T) {
	cmd := statsCmd()
	cmd.SetArgs([]string{tutorialGateway + "gateway.edn", "--mask", "design"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--format json") {
		t.Errorf("err = %v, want the mask refused without --format json", err)
	}
}

// The Jetson baseboard's test points and mounting holes name no part number, and a stats summary
// lists them (agni issue 2503). A placement with one, such as U11, is not listed.
func TestStatsListsThePartsWithNoPartNumber(t *testing.T) {
	out := runCLI(t, statsCmd(), "../../tools/samples/boards/jetson-agx-thor-baseboard", "--format", "json")
	var sum webapi.GetSummaryResponse
	if err := protojson.Unmarshal([]byte(out), &sum); err != nil {
		t.Fatalf("not a GetSummaryResponse: %v", err)
	}
	none := sum.GetUnnumberedParts()
	if len(none) < 10 || !slices.Contains(none, "TP1") {
		t.Fatalf("unnumbered_parts = %v; want the test points among them", none)
	}
	if slices.Contains(none, "U11") {
		t.Error("U11 names its SiC431 and is listed as unnumbered (the control)")
	}
	text := runCLI(t, statsCmd(), "../../tools/samples/boards/jetson-agx-thor-baseboard")
	if !strings.Contains(text, "no part number:") {
		t.Errorf("the text summary has no part-number line:\n%s", text)
	}
}
