package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const (
	rpcTablePage = "content/architecture/web-services.md"
	webapiProtos = "../protos/agni/v1/webapi"
)

// shorthandVerbs may stand alone in a row's RPC cell for a resource service. "Get" on the
// BomMapping row covers GetBomMapping, and "per symbol Get" on the SymbolPack row covers
// GetSymbol.
var shorthandVerbs = map[string]bool{
	"Get": true, "List": true, "BatchGet": true, "Create": true, "Update": true, "Delete": true,
	"BatchUpdate": true,
}

var (
	protoService = regexp.MustCompile(`(?m)^service (\w+) \{`)
	protoRPC     = regexp.MustCompile(`(?m)^\s*rpc (\w+)\s*\(`)
	cellWord     = regexp.MustCompile(`\b[A-Z][A-Za-z0-9]*\b`)
)

// protoRPCs maps each service in protos/agni/v1/webapi, without its "Service" suffix, to its
// rpcs.
func protoRPCs(t *testing.T) map[string][]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(webapiProtos, "*.proto"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		locs := protoService.FindAllStringSubmatchIndex(src, -1)
		for i, loc := range locs {
			end := len(src)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			name := strings.TrimSuffix(src[loc[2]:loc[3]], "Service")
			for _, m := range protoRPC.FindAllStringSubmatch(src[loc[1]:end], -1) {
				out[name] = append(out[name], m[1])
			}
		}
	}
	return out
}

// tableRows reads the "### The rpcs" table as service name to the words in its RPC cells. A row
// may name several services, and a service may have several rows.
func tableRows(t *testing.T) map[string]map[string]bool {
	t.Helper()
	b, err := os.ReadFile(rpcTablePage)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "### The rpcs" {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("%s has no \"### The rpcs\" heading", rpcTablePage)
	}
	rows := map[string]map[string]bool{}
	inTable := false
	for _, l := range lines[start+1:] {
		if !strings.HasPrefix(l, "|") {
			if inTable {
				break
			}
			continue
		}
		inTable = true
		cells := strings.Split(l, "|")
		if len(cells) < 4 || strings.HasPrefix(strings.TrimSpace(cells[1]), "---") ||
			strings.TrimSpace(cells[1]) == "Service" {
			continue
		}
		words := map[string]bool{}
		for _, w := range cellWord.FindAllString(cells[2], -1) {
			words[w] = true
		}
		for _, svc := range strings.Split(cells[1], ",") {
			svc = strings.TrimSpace(svc)
			if rows[svc] == nil {
				rows[svc] = map[string]bool{}
			}
			for w := range words {
				rows[svc][w] = true
			}
		}
	}
	return rows
}

func covered(words map[string]bool, rpc string) bool {
	if words[rpc] {
		return true
	}
	for v := range shorthandVerbs {
		if words[v] && strings.HasPrefix(rpc, v) && len(rpc) > len(v) &&
			rpc[len(v)] >= 'A' && rpc[len(v)] <= 'Z' {
			return true
		}
	}
	return false
}

// TestRPCTableMatchesTheProtos fails when web-services.md's rpc table and the webapi protos
// disagree: an rpc the table leaves out, or a name the table lists that no service has (agni
// issue 2641). Only protos/agni/v1/webapi is held; the viewer and param services have pages of
// their own.
func TestRPCTableMatchesTheProtos(t *testing.T) {
	protos := protoRPCs(t)
	rows := tableRows(t)
	if len(protos) < 20 || len(rows) < 20 {
		t.Fatalf("read %d proto services and %d table services, want 20 or more of each", len(protos), len(rows))
	}
	var missing []string
	for svc, rpcs := range protos {
		for _, r := range rpcs {
			if !covered(rows[svc], r) {
				missing = append(missing, svc+"."+r)
			}
		}
	}
	var stale []string
	for svc, words := range rows {
		known := map[string]bool{}
		for _, r := range protos[svc] {
			known[r] = true
		}
		if protos[svc] == nil {
			stale = append(stale, svc+" (no such service)")
			continue
		}
		for w := range words {
			if !known[w] && !shorthandVerbs[w] {
				stale = append(stale, svc+"."+w)
			}
		}
	}
	sort.Strings(missing)
	sort.Strings(stale)
	if len(missing) > 0 {
		t.Errorf("%s leaves out %d rpcs:\n  %s", rpcTablePage, len(missing), strings.Join(missing, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("%s lists %d names no webapi service has:\n  %s", rpcTablePage, len(stale), strings.Join(stale, "\n  "))
	}
}
