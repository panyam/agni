package agni_test

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The packages an embedder is documented to import. A path under internal/ cannot be named from
// another module, so this list is the embedding surface and its location IS the contract.
var embeddingSurface = []string{
	"github.com/panyam/agni",
	"github.com/panyam/agni/service",
	"github.com/panyam/goapplib/storage/mounts",
	"github.com/panyam/agni/mountset",
	// The fs.FS backend, which an embedder holding designs in memory or in a zip serves from.
	"github.com/panyam/agni/fshost",
}

// TestEmbeddingSurfaceIsImportable is C13's "importable" clause as a test rather than a command in a
// document.
//
// PR #543 moved the service tier out of internal/ and left the check behind as a `go list` line in
// CONSTRAINTS.md. C29's own Verify was written that way. Nothing ran it, and it went stale within
// three PRs. #542 fixed that by turning it into core/facts/deps_test.go. Repeating the mistake in the
// PR that cites it would be a poor showing.
//
// The failure this catches is quiet in a specific way. Moving one of these back under internal/
// breaks no build in this repo, since every package here is allowed to import it, and every example
// module keeps compiling too because their module paths are nested under github.com/panyam/agni/.
// Only a real third-party consumer would notice, and there is none in CI to notice for us.
func TestEmbeddingSurfaceIsImportable(t *testing.T) {
	for _, pkg := range embeddingSurface {
		if strings.Contains(pkg, "/internal/") || strings.HasSuffix(pkg, "/internal") {
			t.Errorf("%s is under internal/, so no embedder can import it (C13)", pkg)
		}
		if !packageExists(t, pkg) {
			t.Errorf("%s does not resolve; the embedding surface names a package that is not there", pkg)
		}
	}
}

const (
	rulePrimitive = "github.com/panyam/agni/core/check"
	queryEngine   = "github.com/panyam/agni/core/query"
)

// authoringShapes are the ways a rule can be written. Each compiles to []*check.Rule and reaches a
// catalog as a check.RuleSource; none of them is the primitive.
var authoringShapes = []string{
	"github.com/panyam/agni/stdlib/profiles",     // an interface profile
	"github.com/panyam/agni/stdlib/rules/intent", // a design-intent declaration
	"github.com/panyam/agni/stdlib/rules/datalog",
	queryEngine,
}

// TestRulePrimitiveNamesNoAuthoringShape is the rule-side twin of C29 (C30).
//
// C29 says the fact layer is the primitive and no query engine owns it. The same holds one layer
// over, where check.Rule is the rule primitive, and Go, datalog, an interface profile and an intent
// declaration are four ways of AUTHORING one. They meet the catalog at check.RuleSource, so adding
// an interface is a data value rather than new code.
//
// The direction matters, and only one way round is checkable. An authoring shape depending
// on core/check is correct and every one of them does. core/check depending on an authoring shape is
// the violation, and a quiet one, since it compiles, it passes, and it makes that shape's
// limits everyone's limits. Datalog cannot express a path question at all (#374, #518), so a catalog
// that assumed datalog would foreclose the rules that need one.
func TestRulePrimitiveNamesNoAuthoringShape(t *testing.T) {
	for _, dep := range deps(t, rulePrimitive) {
		for _, shape := range authoringShapes {
			if dep == shape {
				t.Errorf("%s depends on %s; the rule primitive must not name an authoring shape (C30)",
					rulePrimitive, shape)
			}
		}
	}
}

// TestAuthoringShapesReachTheCatalogAsRuleSources is the positive half. A shape that stopped
// compiling to rules would not fail the test above, since that one only watches the arrow's
// direction. An authoring shape reaching the catalog some other way would erode the boundary.
func TestAuthoringShapesReachTheCatalogAsRuleSources(t *testing.T) {
	for _, shape := range authoringShapes {
		if shape == queryEngine {
			continue // the engine compiles queries; it does not itself author rules
		}
		var found bool
		for _, dep := range deps(t, shape) {
			if dep == rulePrimitive {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s does not depend on %s, so it no longer compiles to rules", shape, rulePrimitive)
		}
	}
}

func deps(t *testing.T, pkg string) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", pkg).Output()
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}
	return strings.Fields(string(out))
}

func packageExists(t *testing.T, pkg string) bool {
	t.Helper()
	return exec.Command("go", "list", pkg).Run() == nil
}

// The two tiers C17 layers below the application tail, plus what each must not reach.
const (
	readerTier = "github.com/panyam/agni/readers/..."
	contract   = "github.com/panyam/agni/gen/..."
)

// aboveTheReaderTier is the presentation tier and the application tail. A reader produces IR and
// geom; it never reaches up into either.
var aboveTheReaderTier = []string{
	"servicekit",
	"connectrpc",
	"github.com/panyam/agni/core/render",
	"github.com/panyam/agni/core/svg",
	"github.com/panyam/agni/serve",
	"github.com/panyam/agni/service",
	"github.com/panyam/agni/internal/server",
	"github.com/panyam/agni/internal/mcpserver",
	"github.com/panyam/agni/internal/viewerrooms",
	"github.com/panyam/mcpkit",
	"github.com/panyam/massrelay",
}

// TestReaderTierDependsDownwardOnly is C17, and it absorbs the retired C15.
//
// A stray import from a reader up into internal/server would pull servicekit and connect into every
// consumer of the reader tier. It would also foreclose extracting the tier as its own module. So the
// check is over the transitive graph rather than over anyone's import block. core/render and
// core/svg are two of the seven paths. So C15 (readers never import the presentation tier) is a
// strict subset of this one.
func TestReaderTierDependsDownwardOnly(t *testing.T) {
	for _, dep := range depsOfTier(t, readerTier, "github.com/panyam/agni/readers/") {
		for _, above := range aboveTheReaderTier {
			if strings.Contains(dep, above) {
				t.Errorf("the reader tier pulls %q (C17): readers depend downward on the contract "+
					"and shared parse/geom helpers only", dep)
			}
		}
	}
}

// TestContractImportsNoFirstPartyPackage is C17's other half. A consumer can take the generated
// contract on its own. A package under gen/ importing back into agni would make the contract pull in
// the whole tree.
func TestContractImportsNoFirstPartyPackage(t *testing.T) {
	const self = "github.com/panyam/agni/"
	for _, dep := range depsOfTier(t, contract, "github.com/panyam/agni/gen/") {
		if strings.HasPrefix(dep, self) && !strings.Contains(dep, "/gen/") {
			t.Errorf("the generated contract pulls the first-party package %q (C17)", dep)
		}
	}
}

// TestEngineModuleRequiresNoExtension is C18, under which dependencies point extension -> engine.
//
// The graph half of that rule cannot fail, so it is not tested. examples/extension is its
// own module, so `go list -deps ./...` from the engine can never name it whatever anyone writes in
// an engine package; an import would fail to compile first. That command sat in CONSTRAINTS.md as
// C18's headline Verify, reading as enforcement while proving nothing.
//
// The arrow could actually reverse only in go.mod, so this test reads go.mod. A `replace` counts as
// much as a `require`. A `replace` makes a local extension resolvable, and somebody adds one while
// debugging and forgets to remove it.
func TestEngineModuleRequiresNoExtension(t *testing.T) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	for i, line := range strings.Split(string(b), "\n") {
		code, _, _ := strings.Cut(line, "//")
		if !strings.Contains(code, "panyam/agni/") {
			continue
		}
		t.Errorf("go.mod:%d names a module inside this repo (C18): %q. The engine is composed BY an "+
			"extension through formats.Register and check.RegisterSource, never coupled to one.",
			i+1, strings.TrimSpace(line))
	}
}

// depsOfTier is deps over a PATTERN, with the positive control a pattern needs. A result naming no
// package under want fails rather than reading as clean. A mistyped pattern would make a graph check
// vacuous, and so would a pattern left behind when the tier was renamed.
func depsOfTier(t *testing.T, pattern, want string) []string {
	t.Helper()
	got := deps(t, pattern)
	if !slices.ContainsFunc(got, func(d string) bool { return strings.HasPrefix(d, want) }) {
		t.Fatalf("go list -deps %s named no package under %s, so this check proves nothing", pattern, want)
	}
	return got
}

// C34: the engine depends on the datasheet tier through its CONTRACT (core/param and
// param.proto) and never through the extraction pipeline, which is one producer of PartSpecs among
// several. Since agni issue 744 the producer is its own module, datasheet/, downstream of this one.
// So most of the rule is structural. A root package cannot import a module that go.mod does not
// require, and TestEngineModuleRequiresNoExtension (C18) fails if go.mod ever names one in this
// repo.
const self = "github.com/panyam/agni/"

// datasheetModule is the producer's module, and datasheetProducer its pipeline packages: a PDF's
// doc-IR, derivation from it, retrieval over it, and proposed facts.
const datasheetModule = self + "datasheet"

var datasheetProducer = []string{
	datasheetModule + "/doc",
	datasheetModule + "/derive",
	datasheetModule + "/docindex",
	datasheetModule + "/candidate",
}

// datasheetProducerProtos are the producer's generated messages and its API (dsapi, which carries
// doc-IR), generated into the datasheet module's own gen/ from datasheet/protos.
var datasheetProducerProtos = []string{
	datasheetModule + "/gen/go/agni/v1/doc",
	datasheetModule + "/gen/go/agni/v1/derive",
	datasheetModule + "/gen/go/agni/v1/candidate",
	datasheetModule + "/gen/go/agni/v1/dsapi",
	datasheetModule + "/gen/go/agni/v1/dsapi/dsapiconnect",
}

// producerProtoNames are the producer's proto packages by their last path element. A copy generated
// back into this module's gen/ would have these names.
var producerProtoNames = []string{"doc", "derive", "candidate", "dsapi"}

// TestDatasheetIsItsOwnModule is C34's structural half. datasheet/ declares the producer's module,
// and no package of this module lives under it. So nothing here can import the pipeline without a
// require line, and C18 refuses that line.
func TestDatasheetIsItsOwnModule(t *testing.T) {
	b, err := os.ReadFile("datasheet/go.mod")
	if err != nil {
		t.Fatalf("datasheet/go.mod: %v; the producer must be its own module (C34)", err)
	}
	if first, _, _ := strings.Cut(string(b), "\n"); strings.TrimSpace(first) != "module "+datasheetModule {
		t.Errorf("datasheet/go.mod declares %q, want module %s", first, datasheetModule)
	}
	out, err := exec.Command("go", "list", "./...").Output()
	if err != nil {
		t.Fatalf("go list ./...: %v", err)
	}
	pkgs := strings.Fields(string(out))
	if !slices.Contains(pkgs, self+"core/param") {
		t.Fatalf("go list ./... does not name core/param, so this check proves nothing: %v", pkgs)
	}
	for _, p := range pkgs {
		if strings.HasPrefix(p, datasheetModule+"/") {
			t.Errorf("%s is a package of the engine module; the datasheet producer belongs to %s (C34)", p, datasheetModule)
		}
	}
}

// TestEngineImportsNoProducerProto is C34's proto half. The producer's protos live in
// datasheet/protos and generate into the datasheet module, so this module's gen/ holds none of them,
// and no package here imports one.
func TestEngineImportsNoProducerProto(t *testing.T) {
	for _, n := range producerProtoNames {
		if _, err := os.Stat("gen/go/agni/v1/" + n); err == nil {
			t.Errorf("gen/go/agni/v1/%s exists: the producer's protos generate into datasheet/gen (C34)", n)
		}
		if _, err := os.Stat("protos/agni/v1/" + n); err == nil {
			t.Errorf("protos/agni/v1/%s exists: the producer's protos live in datasheet/protos (C34)", n)
		}
	}
	out, err := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./...").Output()
	if err != nil {
		t.Fatalf("go list -f: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 20 {
		t.Fatalf("go list named %d packages, so this check proves nothing", len(lines))
	}
	for _, line := range lines {
		f := strings.Fields(line)
		if slices.Contains(datasheetProducerProtos, f[0]) {
			continue // a producer proto may import another
		}
		for _, imp := range f[1:] {
			if slices.Contains(datasheetProducerProtos, imp) {
				t.Errorf("%s imports the producer message %s (C34). The engine reads param.proto only", f[0], imp)
			}
		}
	}
}

// TestDatasheetProducerIsVisibleFromItsHost is the positive control for both. Inside the datasheet
// module agnids must depend on the pipeline and on a producer proto. That proves the two checks look
// for real names, and not for paths nothing could import anyway.
func TestDatasheetProducerIsVisibleFromItsHost(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "./cmd/agnids")
	cmd.Dir = "datasheet"
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps ./cmd/agnids in datasheet/: %v", err)
	}
	got := strings.Fields(string(out))
	for _, p := range []string{datasheetModule + "/derive", datasheetModule + "/doc", datasheetModule + "/gen/go/agni/v1/doc"} {
		if !slices.Contains(got, p) {
			t.Errorf("agnids does not depend on %s, so C34 checks for a name nothing uses", p)
		}
	}
	for _, p := range datasheetProducer {
		c := exec.Command("go", "list", p)
		c.Dir = "datasheet"
		if c.Run() != nil {
			t.Errorf("%s does not exist in the datasheet module", p)
		}
	}
}

// serverOnly are the package prefixes the browser engine must not link (C38). The OpenTelemetry API
// packages are allowed, since a dependency of the engine already brings them and they are small;
// the SDK, its exporters, the OTLP protobufs and agni's exporter are not.
var serverOnly = []string{
	"go.opentelemetry.io/otel/sdk",
	"go.opentelemetry.io/otel/exporters/",
	"go.opentelemetry.io/proto/otlp",
	"github.com/panyam/agni/internal/otelexport",
	// goapplib's telemetry module, which carries no build tag of its own (agni issue 2356).
	"github.com/panyam/goapplib/telemetry",
}

// TestC38TheBrowserEngineLinksNoTelemetrySDK lists what cmd/agni-wasm links when built for the
// browser, and fails on any server-only telemetry package, naming the package that imports it (agni
// issue 2357). Every browser that opens a design downloads that binary. otelexport's build tag stops
// a direct import from compiling; this also catches the SDK arriving through another dependency.
func TestC38TheBrowserEngineLinksNoTelemetrySDK(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./cmd/agni-wasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	out, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = ee.Stderr
		}
		t.Fatalf("go list -deps ./cmd/agni-wasm for js/wasm: %v\n%s", err, stderr)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 100 || !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "github.com/panyam/agni/internal/wasmengine ") }) {
		t.Fatalf("go list named %d packages and no wasmengine, so this check proves nothing", len(lines))
	}
	banned := func(p string) bool {
		return slices.ContainsFunc(serverOnly, func(s string) bool { return strings.HasPrefix(p, s) })
	}
	for _, l := range lines {
		fields := strings.Fields(l)
		for _, imp := range fields[1:] {
			if banned(imp) && !banned(fields[0]) {
				t.Errorf("%s imports %s, which puts a server-only telemetry package into the browser engine (C38)", fields[0], imp)
			}
		}
	}
}
