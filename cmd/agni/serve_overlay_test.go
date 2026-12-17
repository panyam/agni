package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

func writeFile(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// servedRuleNames lists the rule names the served CheckService advertises, built through the same
// serveRuleServices call serve's startup makes.
func servedRuleNames(t *testing.T) []string {
	t.Helper()
	svc, _, _, err := serveRuleServices(nil, service.NewMemReviewStore(), nil, nil, nil)
	if err != nil {
		t.Fatalf("serveRuleServices: %v", err)
	}
	resp, err := svc.ListRules(context.Background(), &webapi.ListRulesRequest{})
	if err != nil {
		t.Fatalf("ListRules: %v", err)
	}
	var out []string
	for _, r := range resp.GetRules() {
		out = append(out, r.GetName())
	}
	return out
}

// A server composes no conventions or profiles of its own (agni issue 456). A served request reads
// what its project and its read config name, so the catalog serve starts with is the built-ins alone.
func TestServeCatalogIsTheBuiltinsAlone(t *testing.T) {
	names := servedRuleNames(t)
	for _, n := range names {
		if strings.HasPrefix(n, "profile-overlay/") || strings.HasPrefix(n, "intent/") || strings.HasPrefix(n, "house/") {
			t.Errorf("serve's catalog holds %q, want the built-ins alone", n)
		}
	}
	if !slices.Contains(names, "single-pin-net") {
		t.Error("built-in rules should still be advertised")
	}
}

// serve and mcp no longer take the flags that installed a process-wide convention or profile set.
func TestServeTakesNoProcessWideAnalysisFlags(t *testing.T) {
	for _, flag := range []string{"conventions", "profile-path"} {
		if serveCmd().Flags().Lookup(flag) != nil {
			t.Errorf("agni serve takes --%s, want none", flag)
		}
		if mcpCmd().Flags().Lookup(flag) != nil {
			t.Errorf("agni mcp takes --%s, want none", flag)
		}
	}
}
