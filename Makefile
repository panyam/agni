GO ?= go

.PHONY: ci ci-changes prepush tag-next exercises-checktest-weights go-test-check test-stores testall-stores exercise-design-store exercise-series exercise-team exercise-corpus exercise-mounts exercise-linked-sources exercise-enterprise exercise-enterprise-bundle exercise-enterprise-helm exercise-multi-replica exercise-platform-chart kind-up image-present binaries-check fetch-remote-check nul-check pipefail-grep-check exercise-formats-check exercise-formats samples-clean samples-revisions hooks dist dist-check testall-core testall-test testall-go testall-web testall-dist testall-scan testall-docs lint vulncheck seccheck secrets audit compose-release compose-smoke all proto proto-web proto-py proto-check python-venv python-test python-dist python-dist-check exercise-revision-audit exercise-odb exercise-allegro exercise-altium odb-fixtures exercise-public-demo exercise-browser-review exercise-cross-probe exercise-clients wire-fixtures exercise-walk try exercise-webgl exercise-board-open exercise-board-slowlink exercise-viewer-review measure-board-parts exercise-board-analysis exercise-mcp-ask exercise-pin-functions exercise-checks exercise-rules exercise-naming exercise-viewer-page exercise-viewer-rooms agnids dsserve datasheet-test tidy tidyall tidyall-check build agni install vet ir-model-check fixture-copies-check samples samples-oracle oracle odb-oracle test web-test browser-test web-install testall wasm wasm-test wasm-bench wasm-layers seed-triage demo-site docs-site docs-deploy examples-test docsite-test cli-docs catalog-docs catalog-docs-check tutorial-runs tutorial-runs-check docsite-images-check serve demo ghserve ghbuild ui natimage natup natdown natlogs natrender natopen image dsimage dockserve dockstop tag tag-push tutorial-runs setup datasheet-models pdf2doc pdf2doc-all datasheets-status

all: proto build

# CLIENT_PROTO_SKIP leaves the server's own records out of every client (agni issue 2451). The
# store package holds what a server keeps on disk, which no RPC carries. Each client generator runs
# from a folder two below the root, so the path is relative to it.
CLIENT_PROTO_SKIP := --exclude-path ../../protos/agni/v1/store

# Regenerate Go from the proto IR. Two buf modules share one workspace (the root buf.yaml): the
# engine's protos/, generated from inside protos/ into gen/go, and the datasheet producer's
# datasheet/protos (agni issue 744), generated into datasheet/gen/go from the repo ROOT so its
# `go tool` plugins resolve against the root go.mod that pins them (see datasheet/buf.gen.yaml).
#
# Both Go generations run under the Go go.mod names, as gosec does, because protoc-gen-go formats
# comments with the Go running it and 1.27 rewrote comments in files no proto change touched (agni
# 994). Under a newer local Go, proto-check then failed a branch CI passed.
proto:
	cd protos && GOTOOLCHAIN=go$(GO_MOD_VERSION) buf generate
	cd protos && GOTOOLCHAIN=go$(GO_MOD_VERSION) buf generate --template buf.gen.lean.yaml
	GOTOOLCHAIN=go$(GO_MOD_VERSION) buf generate datasheet/protos --template datasheet/buf.gen.yaml

# Regenerate the TypeScript half. Separate command, separate config, and the half people forget:
# additive proto changes leave stale TS building green, so the drift only surfaces on the next
# regen. proto-check below is what makes forgetting it fail instead.
# Two TS outputs. The TypeScript client's (clients/ts/src/gen, since agni issue 1630) is also the
# viewer's, which imports it from @panyam/agni-client (agni issue 1651). The datasheets workbench's
# (datasheet/web/src/gen) comes from the whole buf workspace, because its API imports engine messages.
proto-web:
	cd datasheet/web && pnpm run gen
	cd clients/ts && pnpm run gen

# Regenerate the Python half (agni issue 728) into the client package. Its template writes into the
# package's own src/, which also holds hand-written code, so it cannot use buf's `clean` and removes
# the generated subtree itself instead.
proto-py:
	rm -rf clients/python/src/agni/v1 clients/python/src/protokit
	cd clients/python && buf generate ../../protos --template buf.gen.py.yaml $(CLIENT_PROTO_SKIP)

# Regenerate the Rust half (agni issue 1631) into clients/rust/src/gen. The template sets `clean`,
# since src/gen holds generated code alone. proto-check-rust generates it again into a temp tree and
# diffs, the way proto-check below does for the other languages.
.PHONY: proto-rust proto-check-rust
proto-rust:
	cd clients/rust && buf generate ../../protos --template buf.gen.rust.yaml $(CLIENT_PROTO_SKIP)

proto-check-rust:
	@tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	(cd clients/rust && buf generate ../../protos --template buf.gen.rust.yaml $(CLIENT_PROTO_SKIP) -o "$$tmp") || exit 1; \
	if ! diff -r clients/rust/src/gen "$$tmp/src/gen" >/dev/null 2>&1; then \
		echo "generated Rust is stale; run 'make proto-rust' and commit the result:"; \
		diff -rq clients/rust/src/gen "$$tmp/src/gen" 2>&1 | sed 's/^/  /'; \
		exit 1; \
	fi

# Regenerate the Java client's messages and gRPC stubs (agni issue 1632) into
# clients/java/src/generated/java. That directory holds generated code alone, so its template cleans it.
.PHONY: proto-java
proto-java:
	cd clients/java && buf generate ../../protos --template buf.gen.java.yaml $(CLIENT_PROTO_SKIP)

# Freshness gate: fail when the committed generated code does not match the protos it came from.
#
# WHY THIS IS NOT GIT-STATUS-BASED like catalog-docs-check. That target regenerates IN PLACE and
# inspects `git status`, which forces a regenerate -> COMMIT -> gate ordering: freshly regenerated
# but uncommitted output reads as stale. Proto edits are far more frequent than catalog edits and
# the natural workflow is to regenerate and run the gate before committing, so inheriting that
# ordering would make the gate a tax. Generating into a throwaway tree and diffing has no such
# constraint, and it cannot leave the working tree dirty on failure.
#
# THE TEMP TREE MIRRORS THE REPO LAYOUT ON PURPOSE. The buf templates write to RELATIVE paths that
# climb out of their config directory (`out: ../gen/go` from protos/, `out: src/gen` from clients/ts/), and
# `-o` resolves those relative to whatever it is given. Pointing `-o` straight at a bare temp dir
# makes `../gen/go` escape it and land beside the temp dir instead. So `-o $$tmp/protos`,
# `-o $$tmp/ts` and `-o $$tmp/py` reproduce the config directories' positions and the outputs land
# inside. The Go and TS templates also set `clean: true`, which is another reason never to aim this at
# the real tree. The Python diff skips __pycache__, which importing the package writes beside the
# generated modules.
#
# It also runs `buf breaking` against the latest release tag, with buf.yaml's FILE rules, so a change
# that would break a client built against that release fails here (agni issue 1629). It needs the
# tags, so CI's checkout fetches them.
# buf breaking runs with --exclude-imports so each proto is checked once, in its own module. Without
# it, the datasheet module checks the engine's protos it imports again, where the protos module's
# breaking ignores do not apply (agni 1660).
proto-check: proto-check-rust
	@tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	mkdir -p "$$tmp/protos" "$$tmp/root" "$$tmp/dsweb" "$$tmp/py" "$$tmp/ts"; \
	(cd protos && GOTOOLCHAIN=go$(GO_MOD_VERSION) buf generate -o "$$tmp/protos") || exit 1; \
	(cd protos && GOTOOLCHAIN=go$(GO_MOD_VERSION) buf generate --template buf.gen.lean.yaml -o "$$tmp/protos") || exit 1; \
	GOTOOLCHAIN=go$(GO_MOD_VERSION) buf generate datasheet/protos --template datasheet/buf.gen.yaml -o "$$tmp/root" || exit 1; \
	(cd datasheet/web && buf generate ../.. --template buf.gen.web.yaml $(CLIENT_PROTO_SKIP) -o "$$tmp/dsweb") || exit 1; \
	(cd clients/python && buf generate ../../protos --template buf.gen.py.yaml $(CLIENT_PROTO_SKIP) -o "$$tmp/py") || exit 1; \
	(cd clients/ts && buf generate ../../protos --template buf.gen.ts.yaml $(CLIENT_PROTO_SKIP) -o "$$tmp/ts") || exit 1; \
	(mkdir -p "$$tmp/java" && cd clients/java && buf generate ../../protos --template buf.gen.java.yaml $(CLIENT_PROTO_SKIP) -o "$$tmp/java") || exit 1; \
	fail=0; \
	if ! diff -r gen/go "$$tmp/gen/go" >/dev/null 2>&1; then \
		echo "generated Go is stale — run 'make proto' and commit the result:"; \
		diff -rq gen/go "$$tmp/gen/go" 2>&1 | sed 's/^/  /'; \
		fail=1; \
	fi; \
	if ! diff -r datasheet/gen/go "$$tmp/root/datasheet/gen/go" >/dev/null 2>&1; then \
		echo "generated Go for the datasheet module is stale — run 'make proto' and commit the result:"; \
		diff -rq datasheet/gen/go "$$tmp/root/datasheet/gen/go" 2>&1 | sed 's/^/  /'; \
		fail=1; \
	fi; \
	if ! diff -r datasheet/web/src/gen "$$tmp/dsweb/src/gen" >/dev/null 2>&1; then \
		echo "generated TypeScript for the datasheets workbench is stale — run 'make proto-web' and commit the result:"; \
		diff -rq datasheet/web/src/gen "$$tmp/dsweb/src/gen" 2>&1 | sed 's/^/  /'; \
		fail=1; \
	fi; \
	for d in agni/v1 protokit; do \
		if ! diff -r -x __pycache__ clients/python/src/$$d "$$tmp/py/src/$$d" >/dev/null 2>&1; then \
			echo "generated Python is stale — run 'make proto-py' and commit the result:"; \
			diff -rq -x __pycache__ clients/python/src/$$d "$$tmp/py/src/$$d" 2>&1 | sed 's/^/  /'; \
			fail=1; \
		fi; \
	done; \
	if ! diff -r clients/ts/src/gen "$$tmp/ts/src/gen" >/dev/null 2>&1; then \
		echo "generated TypeScript for the TypeScript client is stale; run 'make proto-web' and commit the result:"; \
		diff -rq clients/ts/src/gen "$$tmp/ts/src/gen" 2>&1 | sed 's/^/  /'; \
		fail=1; \
	fi; \
	if ! diff -r clients/java/src/generated/java "$$tmp/java/src/generated/java" >/dev/null 2>&1; then \
		echo "generated Java is stale. Run 'make proto-java' and commit the result:"; \
		diff -rq clients/java/src/generated/java "$$tmp/java/src/generated/java" 2>&1 | sed 's/^/  /'; \
		fail=1; \
	fi; \
	tag=$$(git describe --tags --abbrev=0 --match 'v[0-9]*' 2>/dev/null); \
	if [ -z "$$tag" ]; then \
		echo "proto-check: this checkout has no release tag to compare the protos with; fetch the tags (git fetch --tags)"; \
		fail=1; \
	elif ! buf breaking --against ".git#tag=$$tag" --exclude-imports; then \
		echo "the protos break $$tag's wire contract (above). A released client relies on it, so keep the old field or rpc, deprecate it, and add the new one beside it (docsite/content/build/compatibility.md)"; \
		fail=1; \
	fi; \
	exit $$fail

# Fetch and prune module dependencies (engine module only).
tidy:
	$(GO) mod tidy

# Tidy every module in the repo, found the way hack/tidy_check.sh finds them, so the module the check
# fails on is always one this target tidies. It walked a hand-kept list (the root and examples/*)
# until datasheet/ became its own module (agni issue 744), when the check's advice to run
# `make tidyall` stopped fixing what it reported. Run after changing imports or a shared dependency.
# Freshness gate: fail when any module's go.mod/go.sum disagrees with a fresh `go mod tidy`.
#
# The gate BUILT every module and never asked whether one was tidy, and those are different
# questions: an untidy module keeps building until some later change happens to need a requirement it
# never recorded. Eleven example modules had drifted before anyone looked, and it took an unrelated
# root dependency change to surface them all at once.
#
# It snapshots and restores rather than reading `git status`, for the reason tutorial-runs-check
# gives. ~5s, and it runs near the FRONT of testall so "updates to go.mod needed" is diagnosed here
# rather than surfacing later as a confusing examples-test failure (proto-check's placement argument).
tidyall-check:
	./hack/tidy_check.sh

tidyall:
	@find . -name go.mod -not -path './.git/*' | sort | while read -r m; do \
		d=$$(dirname "$$m"); \
		echo "== tidy $$d =="; \
		( cd "$$d" && $(GO) mod tidy ) || exit 1; \
	done
	@echo "tidy: all modules tidied"

# Build all packages.
build: ui
	mkdir -p bin
	$(GO) build -o bin ./...

# Build the agni CLI into bin/.
# agni carries the same build id as agni.wasm, so a dev server and its page agree on the store
# version a seed is built under (agni issue 1525).
agni:
	$(GO) build -ldflags "-X github.com/panyam/agni/internal/wasmengine.buildID=$(WASM_BUILD_ID)" -o bin/agni ./cmd/agni
	cd datasheet && $(GO) build -o $(CURDIR)/bin/agnids ./cmd/agnids

# Install the agni CLI into GOBIN (falls back to GOPATH/bin). agnids goes beside agni, where agni
# finds it for a project's datasheets folder (agni issue 2523).
install:
	$(GO) install -ldflags "-X github.com/panyam/agni/internal/wasmengine.buildID=$(WASM_BUILD_ID)" ./cmd/agni
	cd datasheet && $(GO) install ./cmd/agnids

# Static analysis over the engine module (the examples-test loop builds the example modules).
vet:
	$(GO) vet ./...

# Security and lint scanners. Each runs through `go run` at the version pinned here, so CI and a
# developer's machine run the same one with nothing installed. Bump a version here, never to @latest.
# They cover the two modules agni ships, the root and datasheet (the agnids binary and image); the
# examples are not shipped and stay out of scope.
STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.8.0
GOSEC := github.com/securego/gosec/v2/cmd/gosec@v2.30.0
GITLEAKS := github.com/zricethezav/gitleaks/v8@v8.30.1
SHIPPED_MODULES := . datasheet

# staticcheck over each shipped module.
lint:
	@for m in $(SHIPPED_MODULES); do echo "==> staticcheck $$m"; (cd $$m && $(GO) run $(STATICCHECK) ./...) || exit 1; done

# Known vulnerabilities reachable from each shipped module. It is time-sensitive rather than
# change-sensitive, because the advisory database moves on its own, so it runs weekly and on each
# release tag (.github/workflows/vulncheck.yml) and in `make audit`, not in the gate.
vulncheck:
	@GOVULNCHECK=$(GOVULNCHECK) MODULES="$(SHIPPED_MODULES)" hack/vulncheck.sh

# gosec at medium severity and above over each shipped module. A finding is fixed, or annotated on its
# line as `// #nosec G<n> -- <why>`, so the reason travels with the code to any scanner that reads it.
#
# It runs under the Go that go.mod names, as CI does. Under a newer Go than gosec's analysis library
# reads, its SSA-based rules (G115 integer overflow, G703 and G710 taint, G112, G122) skip without a
# word. A developer on Go 1.27 saw a clean run where CI on 1.26.4 found 100 more, and gosec v2.29.0
# under go1.27.4 missed a planted G115 that v2.30.0 reports (agni issue 1790). A Go move checks the
# pinned gosec against a planted finding first.
#
# Each module's own package folders go to gosec by name, from go list. gosec v2.30.0 reads ./... across
# nested module boundaries into docsite/ and examples/, which agni doesn't ship, and its -exclude-dir
# doesn't stop it (agni issue 1790).
GO_MOD_VERSION := $(shell awk '/^go /{print $$2; exit}' go.mod)
seccheck:
	@for m in $(SHIPPED_MODULES); do echo "==> gosec $$m (go$(GO_MOD_VERSION))"; (cd $$m && GOTOOLCHAIN=go$(GO_MOD_VERSION) $(GO) run $(GOSEC) -quiet -severity=medium $$(GOTOOLCHAIN=go$(GO_MOD_VERSION) $(GO) list -f '{{.Dir}}' ./...)) || exit 1; done

# Committed secrets, over the whole history. A known-fake value is allowlisted by exact value in
# .gitleaks.toml, so a real secret of the same shape is still reported.
secrets:
	$(GO) run $(GITLEAKS) detect --source . --config .gitleaks.toml --redact

# binaries-check fails on a tracked compiled executable or a file over 5 MB, after its own self-test.
binaries-check:
	hack/check_no_binaries_test.sh
	hack/check_no_binaries.sh

# The remote-board fetcher against a file:// upstream, so it needs no network.
fetch-remote-check:
	hack/fetch_remote_test.sh

# nul-check fails on a tracked text file that holds a NUL byte, after its own self-test. grep reads
# such a file as binary and finds nothing in it (agni issue 360).
nul-check:
	hack/check_no_nul_test.sh
	hack/check_no_nul.sh

# A script under pipefail that pipes into grep -q can fail a check whose match was there, since the
# writer dies of SIGPIPE when grep exits at the match (agni issue 2085).
pipefail-grep-check:
	hack/check_pipefail_grep_test.sh
	hack/check_pipefail_grep.sh

# Every scanner, vulncheck included. lint, seccheck and secrets also run in the gate (testall).
audit: lint seccheck secrets vulncheck

# CONSTRAINT C19 ratchet (WS1-042): fail on a NEW `func ... *ir.Design` outside the allowed
# producer/entry paths — engine processing reads through check.Model. Run --dump to rebaseline.
ir-model-check:
	./hack/ir_model_check.sh

# Fail when two files declared to be copies of each other have drifted, or when a copy exists that
# hack/fixture_copies.txt does not declare. It reads the working tree including new unstaged files,
# so it does not have catalog-docs-check's commit-first ordering.
fixture-copies-check:
	./hack/fixture_copies_check.sh

# Fetch the pinned board corpora from https://github.com/panyam/agni-samples into tools/samples/.
#
# Those boards are real, publicly-licensed designs that are NOT ours: each carries its own licence,
# and keeping them out of this tree is what lets this repo stay uniformly Apache-2.0. hack/samples.pin
# names the release and the checksum; see it for how to bump.
#
# There is no offline escape hatch, deliberately. A corpus that silently fails to arrive turns every
# test reading it into a test that passes over an empty set, which is the exact failure shape
# docsite/content/build/the-gate.md exists to warn about. The fetch is a no-op once the stamp matches,
# so it costs one 3MB download per pin bump rather than one per run.
samples:
	./hack/fetch_samples.sh tutorial-board

# The oracle corpus adds every board's copper, for the KiCad reader cross-check and for the test that
# compares a design's schematic and board views against each other. The gate takes THIS one rather
# than `samples` alone, because a test whose corpus is absent skips, and a skipped test is a test that
# proves nothing (agni issue 591). 19MB against tutorial-board's 3MB, fetched once per pin bump.
#
# remote-boards adds the boards the corpus may not redistribute, fetched from their publishers' repos
# through a cache in ~/.cache/agni/samples, so each file is downloaded once per machine (agni 1446).
# kicad-models carries the KiCad library models the sample boards name, so a KiCad board's parts read
# their heights (agni 1652), in one download rather than 132 from gitlab.com, which rate-limited the
# docs build (agni 2625). remote/kicad-models.pin then finds each model in place.
samples-oracle:
	./hack/fetch_samples.sh tutorial-board oracle-corpus odb-altium allegro cadence-exports altium kicad-models remote-boards

# The later revisions of the corpus's boards, such as Jetson rev 1.1.2 (agni issue 1559). Not in the
# gate: each revision is about the size of its board's entry in the oracle corpus, and only the demo
# and examples/jetson-project's `revision` target read one.
samples-revisions:
	./hack/fetch_samples.sh revisions

# Lists the cached remote boards unused for 30 days and deletes them only when you answer y. Without a
# terminal it deletes nothing.
samples-clean:
	./hack/clean_remote.sh

# The KiCad reader cross-check against real boards: read a design's schematic our way, read the same
# design's .kicad_pcb for the netlist KiCad itself resolved, and require the two to agree on which
# pins share a net. NOT in the gate, because it needs the 19MB both-views corpus; a separate suite
# like browser-test. AGNI_ORACLE_UPDATE=1 rewrites the baseline instead of asserting it.
oracle: samples-oracle odb-oracle
	AGNI_ORACLE=1 $(GO) test ./readers/kicad/ -run TestOracleCorpus -count=1 -v

# The ODB++ reader cross-check against real boards (agni issue 1268): each samples board read from its
# .kicad_pcb and from kicad-cli's ODB++ export of it, held to readers/formats/testdata/odb_oracle.baseline,
# the exporter's known differences. Its own target so it runs alone or beside the KiCad one, and out
# of the gate for the 15 MB export corpus. AGNI_ODB_ORACLE_UPDATE=1 rewrites the baseline.
odb-oracle: samples-oracle
	./hack/fetch_samples.sh odb-kicad
	AGNI_ODB_ORACLE=1 $(GO) test ./readers/formats/ -run TestODBOracleCorpus -count=1 -v
	AGNI_ODB_ORACLE=1 $(GO) test ./stdlib/rules/builtin/ -run TestPourClearanceFindsKiCadsZonePairs -count=1 -v

# Engine (Go) tests. The example modules have their own go.mod; see examples-test. cmd/agni's tests
# run as TEST_SHARDS processes beside the other packages (agni issue 2049). It defaults to one per 4
# cores, from 1 to 4 (agni issue 2058), and TEST_SHARDS=1 runs one `go test ./...`.
test:
	GO=$(GO) hack/go_test.sh

# test-weights rewrites the slow-test list go_test.sh packs cmd/agni's shards by. Run it when a slow
# test is added or removed and the shards' times drift apart.
test-weights:
	$(GO) test -count=1 -json ./cmd/agni | hack/go_test.sh --weigh > hack/cmd_agni_test_weights.txt

# The shard plan of go_test.sh, over made-up names, so it needs no build.
go-test-check:
	hack/go_test_test.sh

# The store tests again on each backend --store takes besides a folder: sqlite, postgres and
# Datastore (agni issue 1733). recordstest.BackendEnv picks the backend. The script starts postgres
# and the Datastore emulator in Docker unless AGNI_TEST_POSTGRES or DATASTORE_EMULATOR_HOST names one.
# BACKENDS="postgres" runs one. Each backend shards cmd/agni as `make test` does, and on 12 cores or
# more the backends run at once. TEST_STORE_JOBS=1 runs them one at a time (agni issue 2054).
BACKENDS ?=
test-stores:
	GO=$(GO) ./hack/test_stores.sh $(BACKENDS)

# testall-stores is test-stores as a gate job of its own, since it needs Docker and two services.
testall-stores: samples-oracle ui test-stores

# The Python client (agni issue 728) against a real binary and a real server. Its venv is its own and
# small (protobuf, openpyxl, pytest), separate from the docling one `make setup` builds, and is rebuilt
# when pyproject.toml or its lock changes. The test dependencies come from requirements-test.txt with
# hashes (C37), and the client itself installs with --no-deps and --no-build-isolation, so nothing is
# fetched without a hash check. `make python-client-lock` regenerates the lock. Its server runs with no web dir, the API-only path an installed binary
# takes (agni issue 735), so it needs no viewer bundle. PYTHONDONTWRITEBYTECODE keeps __pycache__ out
# of the generated tree that proto-check diffs.
PY_CLIENT := clients/python
PY_VENV := $(PY_CLIENT)/.venv

$(PY_VENV)/.installed: $(PY_CLIENT)/pyproject.toml $(PY_CLIENT)/requirements-test.txt
	python3 -m venv $(PY_VENV)
	$(PY_VENV)/bin/pip install -q --require-hashes -r $(PY_CLIENT)/requirements-test.txt
	$(PY_VENV)/bin/pip install -q --no-deps --no-build-isolation -e '$(PY_CLIENT)'
	touch $@

python-venv: $(PY_VENV)/.installed

# Recompile the Python client's hashed locks (C37) after changing a dependency in pyproject.toml or a
# .in file. The test lock covers every Python the client supports, so it is universal.
.PHONY: python-client-lock
python-client-lock:
	cd $(PY_CLIENT) && uv pip compile pyproject.toml requirements-test.in --extra test --universal \
		--python-version 3.10 --generate-hashes --quiet -o requirements-test.txt
	cd $(PY_CLIENT) && uv pip compile requirements-build.in --universal --python-version 3.10 \
		--generate-hashes --quiet -o requirements-build.txt

python-test: agni python-venv
	cd $(PY_CLIENT) && AGNI_BIN=$(CURDIR)/bin/agni PYTHONDONTWRITEBYTECODE=1 .venv/bin/pytest -q

# The Python client as PyPI publishes it, `agni-eda`: an sdist and a wheel with V's version stamped in,
# written to PY_DIST, then installed into a fresh venv outside the checkout and checked
# (hack/python_dist_smoke.sh). The release workflow runs this before it publishes. The build works on
# a copy, since the tree's pyproject.toml carries a placeholder version and the licence lives at the
# repo root, outside the package directory setuptools reads.
#   make python-dist V=v0.3.12
PY_DIST ?= dist/python

python-dist:
	@$(check_semver)
	@set -e; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	rsync -a --exclude .venv --exclude __pycache__ --exclude .pytest_cache --exclude '*.egg-info' \
		$(PY_CLIENT)/ "$$tmp/src/"; \
	cp LICENSE "$$tmp/src/LICENSE"; \
	ver=$$(echo "$(V)" | sed 's/^v//'); \
	case "$$ver" in *-*) echo "python-dist publishes release tags only, not $(V)"; exit 1;; esac; \
	sed -i.orig "s/^version = \"0.0.0\"$$/version = \"$$ver\"/" "$$tmp/src/pyproject.toml"; \
	grep -q "^version = \"$$ver\"$$" "$$tmp/src/pyproject.toml" || { echo "pyproject.toml was not stamped with $$ver"; exit 1; }; \
	rm "$$tmp/src/pyproject.toml.orig"; \
	python3 -m venv "$$tmp/build-venv"; \
	PIP_DISABLE_PIP_VERSION_CHECK=1 "$$tmp/build-venv/bin/pip" install -q --require-hashes -r $(PY_CLIENT)/requirements-build.txt; \
	rm -rf "$(PY_DIST)"; mkdir -p "$(PY_DIST)"; out=$$(cd "$(PY_DIST)" && pwd); \
	"$$tmp/build-venv/bin/python" -m build -q --no-isolation --outdir "$$out" "$$tmp/src"; \
	hack/python_dist_smoke.sh $(PY_DIST) "$$ver"

# The gate's run of python-dist, so a packaging break shows on the PR rather than on the release.
python-dist-check:
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	$(MAKE) --no-print-directory python-dist V=v0.0.1 PY_DIST="$$tmp/dist"

# The release's binaries (WS16-003): one archive per platform holding an agni that embeds the viewer,
# the viewer alone as agni-web-<tag>.tar.gz for a `go install` binary to download, and checksums.txt
# over all of them. macOS and Linux get a tarball. Windows gets agni.exe in a zip, which Windows opens
# without another tool (agni issue 1595). It needs the built bundle, so it runs `make ui`'s viewer
# build first. The release workflow runs this and attaches dist/release; hack/dist_smoke.sh checks
# every archive and runs the host's binary at the end.
#   make dist V=v0.3.13
DIST_DIR ?= dist/release
DIST_PLATFORMS ?= darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/amd64 windows/arm64

dist:
	@$(check_semver)
	cd web && pnpm build
	@# COPYFILE_DISABLE keeps macOS tar from adding a ._name shadow beside every file, which the
	@# viewer's template loader would read as a template.
	@set -e; export COPYFILE_DISABLE=1; rm -rf "$(DIST_DIR)"; mkdir -p "$(DIST_DIR)"; out=$$(cd "$(DIST_DIR)" && pwd); \
	(cd web && tar --no-xattrs -czf "$$out/agni-web-$(V).tar.gz" templates static/*.js static/*.css); \
	for p in $(DIST_PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; name=agni_$(V)_$${os}_$${arch}; exe=agni; ds=agnids; \
		if [ "$$os" = windows ]; then exe=agni.exe; ds=agnids.exe; fi; \
		echo "building $$name"; \
		mkdir -p "$$out/$$name"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -tags embedweb \
			-ldflags "-s -w -X github.com/panyam/agni/internal/version.stamped=$(V)" \
			-o "$$out/$$name/$$exe" ./cmd/agni; \
		(cd datasheet && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "-s -w" \
			-o "$$out/$$name/$$ds" ./cmd/agnids); \
		cp LICENSE README.md "$$out/$$name/"; \
		if [ "$$os" = windows ]; then (cd "$$out" && zip -qrX "$$name.zip" "$$name"); \
		else tar --no-xattrs -C "$$out" -czf "$$out/$$name.tar.gz" "$$name"; fi; \
		rm -rf "$$out/$$name"; \
	done; \
	cd "$$out" && shasum -a 256 $$(ls *.tar.gz *.zip 2>/dev/null) > checksums.txt
	hack/dist_smoke.sh $(DIST_DIR) $(V)

# The gate's run of dist for this machine's platform, so a packaging or smoke break shows on the PR
# rather than on the release, as v0.3.13's did. windows/amd64 is built too, so the zip's layout is
# checked on every PR (agni issue 1595).
dist-check:
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	$(MAKE) --no-print-directory dist V=v0.0.1 DIST_DIR="$$tmp/dist" DIST_PLATFORMS="$$($(GO) env GOOS)/$$($(GO) env GOARCH) windows/amd64"

# Fails when the root Makefile defines an exercise, since they go in exercises/exercises.mk (agni
# issue 2284).
exercises-check:
	@! grep -n '^exercise-[a-z0-9-]*:' Makefile || { echo "exercises-check: move the rule above into exercises/exercises.mk" >&2; exit 1; }

# The exercises, one per mission, live in exercises/ (agni issue 2284). `make -C exercises <name>`
# runs `make exercise-<name>` here. They are included at this point so their variables keep the
# order they had in this file: STORE ?= file still comes before the dev server's STORE below.
include exercises/exercises.mk

# A kind cluster named $(KIND_CLUSTER) with ingress-nginx on this machine's ports 80 and 443, as
# ci-actions' kind-ingress makes one, and $(IMAGE) loaded into it. It builds the image when it is
# missing, and keeps a cluster that is already up. `kind delete cluster --name agni` removes it.
KIND_CLUSTER ?= agni
kind-up: image-present
	KIND_CLUSTER=$(KIND_CLUSTER) ./hack/kind_up.sh $(IMAGE)

# A team's install on this machine (agni issue 2467): make team-up, team-seed, team-reload,
# team-watch, team-down, team-reset, team-delete, team-status, team-ca and team-help. Each runs
# that target in deploy/team, whose README is the guide.
team-%:
	$(MAKE) -C deploy/team $*

# image-present pulls $(IMAGE) when this machine has no image by that name, and builds it when no
# registry has one either, as with the default dev tag.
image-present:
	@docker image inspect $(IMAGE) >/dev/null 2>&1 || docker pull -q $(IMAGE) 2>/dev/null || $(MAKE) image

# Regenerates the ODB++ fixtures from the synthetic KiCad boards with kicad-cli (KiCad 9 or later).
odb-fixtures:
	hack/odb_fixtures.sh

# Web unit tests: TypeScript typecheck + the vitest suite, in each of the three workspace packages
# (the viewer, the datasheets workbench, and what they share). No browser, no server.
web-test:
	cd web-shared && pnpm run typecheck && pnpm test
	cd web && pnpm run typecheck && pnpm test
	cd datasheet/web && pnpm run typecheck && pnpm test

# Browser tests (agni issue 323): the handful of assertions that need real layout, run against a
# real Chromium driving a real server. Part of testall since PR 629, so a machine running the gate
# needs a Chromium (cd web && pnpm exec playwright-core install chromium).
#
# jsdom has no layout engine, so the unit suite can prove what a panel renders and nothing about
# what a reader can see; a CSS bug once shipped through a fully green run.
#
# IN THE GATE since PR 629, having been deliberately outside it before. The argument for keeping
# it out was that a machine without a browser would go red for a reason unrelated to the change. What
# settled it was v0.2.0 shipping a viewer whose query surface booted hidden behind the Trace tab: the
# textarea was in the DOM the whole time, so every jsdom assertion passed, and the browser suite that
# would have caught it only ran after the tag was pushed. A suite that runs when somebody remembers
# is a suite that runs after the release.
#
# The suite has grown since then. On 2026-11-11 it took about five minutes run serially on a laptop
# and eight on one CI runner, so CI runs it as five shards (agni issue 1147). The browser download is a cached CI step and a one-time cost for a developer.
#
# Needs a browser once per machine:  cd web && pnpm exec playwright-core install chromium
# The suite starts and stops its own agni server on a port the kernel picks, so it does not collide
# with a dev server you already have running.
# HEADED=1 shows the browser instead of running it headless, SLOWMO=<ms> paces it (agni issue 1118).
# samples-oracle because site.spec.ts seeds the static demo with the RoyalBlue Feather board, which
# testall used to fetch before this ran; run on its own, or as its own CI job, it fetches it itself.
# SHARD=i/n runs one slice of the spec files, e.g. `make browser-test SHARD=2/5`. CI runs five shards
# on five runners. Each shard has its own server and Chromium, so the specs inside a shard still run
# one at a time and never compete for a CPU (agni issue 1147).
browser-test: ui wasm samples-oracle
	cd web && HEADED=$(HEADED) SLOWMO=$(SLOWMO) pnpm run test:browser $(if $(SHARD),--shard=$(SHARD))

# hooks installs local-ci's pre-push hook. It runs make ci when the repo's CI_MODE is local, and make
# prepush otherwise. prepush is the browser suite, about five minutes locally, which is why the hook
# is opt-in. `git push --no-verify` skips it once, AGNI_SKIP_PREPUSH=1 for a while.
hooks:
	scripts/local-ci install-hook

prepush:
	@hack/pre-push.sh

# Records clients/wirefixtures/fixtures.json again, the calls every client replays (agni issue 1633).
# Run it after a change that alters what the server answers on purpose, and read the diff, since the
# gate's TestWireFixtures holds the server to the file.
wire-fixtures:
	WIRE_FIXTURES_RECORD=1 $(GO) test ./cmd/agni/ -run TestWireFixtures -count=1

# demo-design-ready copies in what DEMO_DESIGN=jetson needs when it is missing: Jetson's board, and
# for compare-revisions its rev 1.1.3. try uses it.
define demo-design-ready
	@if [ "$(DEMO_DESIGN)" = jetson ]; then \
		test -f examples/jetson-project/boards/jetson/jetson-agx-thor-baseboard.kicad_pcb || \
			{ $(MAKE) samples-oracle && $(MAKE) -C examples/jetson-project board; }; \
		if [ "$(JOURNEY)" = compare-revisions ]; then \
			test -f examples/jetson-project/boards/jetson-1.1.3/jetson-agx-thor-baseboard.kicad_sch || \
				{ $(MAKE) samples-revisions && $(MAKE) -C examples/jetson-project revision; }; \
		fi; \
	fi
endef

# Where make try writes its recordings, and the design it plays on.
DEMO_OUT ?= /tmp/agni-demo
DEMO_DESIGN ?= jetson

# Try or record a demo journey (agni issues 1545 and 1600). One journey from web/browser/journeys.ts
# plays at a pace a viewer can follow, with a caption before each step. With no JOURNEY it lists the
# journeys. A step that breaks fails the run and names the step.
#
# Headed, the default, the browser is then yours until you close its window. UNTIL=<number or caption
# words> stops before that step, so you take it yourself, and each run lists the steps first. STEP=1
# waits for the Next button on the caption before each step. RECORD=1 records the window, your own
# clicks included, as $(DEMO_OUT)/<name>-try.mp4 once you close it, and HANDOVER=0 closes the browser
# when the journey ends.
#
# HEADED=0 records the journey headless as $(DEMO_OUT)/<name>.mp4 at 1080p after a title card, for the
# docsite and release notes, and fails on a page error.
#
# DEMO_DESIGN=cut plays on the committed cut of Jetson, which needs no samples. It rebuilds the viewer
# bundle and the wasm only when their sources changed (hack/try.mk).
#   make try
#   make try JOURNEY=find-a-part
#   make try JOURNEY=find-a-part UNTIL=4 RECORD=1
#   make try JOURNEY=find-a-part HEADED=0 DEMO_OUT=~/Movies/agni
try: HEADED ?= 1
try:
ifeq ($(JOURNEY),)
	@echo "make try JOURNEY=<name> plays one of these journeys in a browser you can take over:"
	@awk -F'"' '/^    name: "/ { n = $$2 } /^    title: "/ { printf "  %-20s %s\n", n, $$2 }' web/browser/journeys.ts
	@echo "UNTIL=<number or caption words> stops before that step, STEP=1 waits for Next before each step,"
	@echo "RECORD=1 records the window, your own clicks included, as $(DEMO_OUT)/<name>-try.mp4, HEADED=0"
	@echo "records the journey headless at 1080p as $(DEMO_OUT)/<name>.mp4, and DEMO_DESIGN=cut plays on the"
	@echo "committed cut of Jetson instead of the whole board."
else
	@$(MAKE) --no-print-directory -f hack/try.mk
	$(demo-design-ready)
	cd web && TRY=1 HEADED=$(HEADED) SLOWMO=0 JOURNEY=$(JOURNEY) UNTIL="$(UNTIL)" STEP=$(STEP) DEMO_DESIGN=$(DEMO_DESIGN) \
		RECORD=$(RECORD) HANDOVER=$(HANDOVER) DEMO_OUT=$(DEMO_OUT) \
		pnpm exec vitest run -c vitest.try.config.ts -t "tries"
endif

# Measures a board's open with board parts off and on, in one build (agni issue 2237): first draw,
# bytes, the page's JS heap and each server's memory, as medians over RUNS runs per mode on the full
# pour board. It judges nothing, and writes board-parts-ab.md and .json to EXERCISE_OUT.
measure-board-parts: RUNS ?= 3
measure-board-parts: HEADED ?= 0
measure-board-parts: ui agni
	mkdir -p $(EXERCISE_OUT)/pourboard
	$(GO) run ./tools/pourboard -meander 16 -parts -o $(EXERCISE_OUT)/pourboard/pourboard.xml
	cd web && RUNS=$(RUNS) POURBOARD_DIR=$(abspath $(EXERCISE_OUT))/pourboard HEADED=$(HEADED) SLOWMO=0 EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/board-parts-ab.spec.ts

# Decode the pour board's geometry into protoc-gen-go's structs and into the lean ones, and print what
# each holds, allocates and costs the collector (agni issue 2314). No server and no browser.
.PHONY: measure-lean-geom
measure-lean-geom:
	mkdir -p $(EXERCISE_OUT)/pourboard
	$(GO) run ./tools/pourboard -meander 16 -parts -o $(EXERCISE_OUT)/pourboard/pourboard.xml
	$(GO) run ./tools/leanmeasure -board $(EXERCISE_OUT)/pourboard/pourboard.xml

# WASM_BUILD_ID names the uncommitted changes, so a dirty build does not restore what another dirty
# build of the same commit parsed into the browser's cache (wasmengine.StoreVersion, agni issue 911).
WASM_BUILD_ID = $(shell git diff HEAD 2>/dev/null | sha256sum | cut -c1-16)

# The engine as WebAssembly (agni issue 178), for the viewer's `?engine=wasm` mode, which runs it in
# a Web Worker with no server answering the API. Writes the wasm and Go's loader script beside the
# viewer bundle; both are gitignored build output. The loader is installed writable, since a toolchain
# GOTOOLCHAIN downloaded lives read-only in the module cache, and a cp keeps that mode, so the next
# build could not overwrite its own copy.
wasm:
	GOOS=js GOARCH=wasm $(GO) build -ldflags "-X github.com/panyam/agni/internal/wasmengine.buildID=$(WASM_BUILD_ID)" -o web/static/agni.wasm ./cmd/agni-wasm
	install -m 644 "$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js" web/static/wasm_exec.js
	$(GO) run ./tools/precompress web/static/agni.wasm

# Measure the engine on one board natively and in a Chromium Web Worker, side by side (agni issue
# 852). Not in the gate: a real board takes minutes and lives in the samples corpus.
#   make wasm-bench BOARD=tools/samples/boards/royalblue54L-feather DESIGN=RoyalBlue54L-Feather.kicad_sch
BOARD ?= examples/tutorial-project
DESIGN ?= boards/gateway
wasm-bench: agni ui wasm
	cd web && node browser/bench.mjs $(abspath $(BOARD)) $(DESIGN)

# What each layer of an open design holds on the heap (the files, the IR, the drawing, the board, the
# check model, the fact base), from a fresh read and from a restore, natively and then compiled to wasm
# under Node, where the live heap matches native and the runtime's memory is the worker's (agni issue
# 981). Not in the gate, for the same reason as wasm-bench. env -i because the wasm runtime copies the
# whole environment into its memory and refuses one over its limit, with GOGC, GOMEMLIMIT and GODEBUG
# passed through so a sweep or a gctrace reaches the wasm half too (agni issues 988, 1010).
#   make wasm-layers BOARD=tools/samples/boards/jetson-agx-thor-baseboard DESIGN=.
wasm-layers:
	$(GO) run ./tools/wasmbench --layers --dir $(abspath $(BOARD)) --design $(DESIGN)
	tmp=$$(mktemp -d) && GOOS=js GOARCH=wasm $(GO) build -o $$tmp/wasmbench.wasm ./tools/wasmbench && \
	env -i PATH="$$PATH" HOME=$$tmp $(if $(GOGC),GOGC=$(GOGC)) $(if $(GOMEMLIMIT),GOMEMLIMIT=$(GOMEMLIMIT)) $(if $(GODEBUG),GODEBUG=$(GODEBUG)) node "$$($(GO) env GOROOT)/lib/wasm/wasm_exec_node.js" $$tmp/wasmbench.wasm \
		--layers --dir $(abspath $(BOARD)) --design $(DESIGN); rc=$$?; rm -rf $$tmp; exit $$rc

# The browser-only public demo as static files (agni issue 856): a landing page over the seeded
# boards, the viewer at each, the drop page, and the built engine, served under DEMO_BASE. Seeds come
# from the tutorial and the fetched samples corpus, whose licences travel with them.
#   make demo-site && python3 -m http.server -d $(DEMO_ROOT) 8000   then /agni/demo/
# DEMO_OUT is the folder written, which defaults to the base's place under DEMO_ROOT; docs-site points
# it into the docsite's dist instead, which is served at /agni/.
DEMO_ROOT ?= /tmp/agni-demo-site
DEMO_BASE ?= /agni/demo/
DEMO_OUT ?= $(DEMO_ROOT)$(DEMO_BASE)
DEMO_SEEDS ?= --seed gateway=examples/tutorial-project \
	--seed royalblue=tools/samples/boards/royalblue54L-feather \
	--seed jetson=tools/samples/boards/jetson-agx-thor-baseboard
# Rewrite the seeded boards' triage records (hack/seed-triage, agni issue 857) against what the engine
# finds now: vanished findings drop out and new ones land as untriaged, which TestSeedTriage fails on
# until someone classifies them.
seed-triage: samples-oracle
	AGNI_SEED_TRIAGE_UPDATE=1 $(GO) test ./cmd/agni/ -run TestSeedTriage -count=1

# The gateway seed's project names a file:// datasheet service, which agni serves with agnids, and
# go run leaves no agnids beside the binary it builds, so the target builds it and names it (agni
# issue 2701).
demo-site: ui wasm samples-oracle agnids
	rm -rf $(DEMO_OUT)
	AGNI_AGNIDS=$(CURDIR)/bin/agnids $(GO) run ./cmd/agni site $(DEMO_OUT) --base $(DEMO_BASE) $(if $(DEMO_SOCIAL_IMAGE),--social-image $(DEMO_SOCIAL_IMAGE)) $(DEMO_SEEDS)

# The docs site as Pages serves it: the docsite under /agni/ with the demo at /agni/demo/, then the
# static demo's browser spec against the files written. docs.yml runs exactly this. Preview it under
# the prefix, since at a server's root every asset 404s (docsite/README.md):
#   mkdir -p /tmp/agni-docs && ln -sfn $$PWD/docsite/dist /tmp/agni-docs/agni
#   python3 -m http.server -d /tmp/agni-docs 8000   then /agni/ and /agni/demo/
docs-site:
	$(MAKE) -C docsite build
	$(MAKE) demo-site DEMO_OUT=docsite/dist/demo/ DEMO_SOCIAL_IMAGE=https://panyam.github.io/agni/static/images/social-preview.png
	cd web && AGNI_SITE_DIR=$(CURDIR)/docsite/dist/demo pnpm exec vitest run -c vitest.site.config.ts

# Publish the docs site. Pages serves only the docs.yml workflow's artifact, so a deploy is that
# workflow run on main, followed here until it finishes.
docs-deploy:
	./hack/docs_deploy.sh

# The wasm entry point under Node, as the browser's worker runs it: the exports take bytes and answer
# without deadlocking. What the engine ANSWERS is held to the server's natively, by
# TestWasmEngineAnswersAsTheServerDoes in cmd/agni.
# env -i because the wasm runtime copies the whole environment into its memory and refuses one over its
# limit, which a developer's 7.5 KB shell passes and CI's does not, so the target failed only locally.
wasm-test:
	env -i PATH="$$PATH" HOME="$$HOME" GOPATH="$$($(GO) env GOPATH)" GOCACHE="$$($(GO) env GOCACHE)" GOMODCACHE="$$($(GO) env GOMODCACHE)" \
		GOOS=js GOARCH=wasm $(GO) test -exec="$$($(GO) env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/agni-wasm/ -count=1

# Regenerate the docsite rule + relation catalog (issue 14) from the shipped engine catalog and
# the embedded per-rule/per-relation Detail markdown. The stdlib docs stay the source of truth;
# this projects them into docsite/content/reference/{rules,relations}/ and the SVG cards under
# docsite/static/images/catalog/. Commit the result.
catalog-docs:
	$(GO) run ./tools/catalogdocs

# Regenerate docsite/content/reference/cli from the command tree's help. TestCLIReferenceMatchesHelp
# fails the gate when a page drifts from the help, so edit the help and rerun this. Commit the result.
cli-docs:
	$(GO) test ./cmd/agni -run TestCLIReferenceMatchesHelp -update-cli-docs -count=1

# Freshness gate: fail when the committed catalog drifts from a fresh run, so a rule or relation
# whose doc changed cannot silently desync the site (the make-roadmap / roadmap-check pattern).
catalog-docs-check: catalog-docs
	@if [ -n "$$(git status --porcelain -- docsite/content/reference/rules docsite/content/reference/relations docsite/static/images/catalog)" ]; then \
		echo "catalog docs are stale — run 'make catalog-docs' and commit the result:"; \
		git status --short -- docsite/content/reference/rules docsite/content/reference/relations docsite/static/images/catalog; \
		exit 1; \
	fi

# The full deterministic gate: vet, generated-code freshness, the browser bundle build (which
# enforces the single-Solid-core invariant, see web/build.mjs), engine (Go) tests, example modules,
# web unit tests, and the docsite catalog freshness check. Green = ship-ready. CI runs exactly this
# (.github/workflows/ci.yml). The bundle build comes before the engine tests: TestCheckWebAssets
# (cmd/agni) asserts web/static/app.js exists, and the bundle is a gitignored build artifact.
# proto-check sits near the front because stale generated code makes every later failure a red
# herring: it compiles and tests green while describing a different schema.
# browser-test came back in on 2026-09-08 once the demo work was done, which is what the note that
# took it out said to do. It was worth re-timing rather than trusting that note: the reason given was
# "minutes per run", and it is 17s for 12 assertions on top of a `ui` build the gate already does.
testall: testall-core browser-test

# ci-changes tells ci.yml which groups and Go packages a push needs, from ci/affected.yaml
# (scripts/ci_changes.sh, agni issue 2544). BASE=origin/main picks them for this branch, and without
# BASE it selects everything. It isn't one of ci.sh's groups, and `make ci` doesn't run it.
# CIAFFECTED_VERSION is the panyam/devloop commit or tag ciaffected runs at.
CIAFFECTED_VERSION = v0.8.16
ci-changes:
	@CIAFFECTED_VERSION=$(CIAFFECTED_VERSION) BASE=$(BASE) bash scripts/ci_changes.sh

# CI's groups (scripts/ci.sh, panyam/ci-actions local-ci). Each job in .github/workflows/ci.yml sets up
# tools and runs one make ci-<group>. make ci runs every group but windows, which windows.yml runs.
CI_GROUPS = scan go web docs dist stores browser-test clients windows
.PHONY: $(addprefix ci-,$(CI_GROUPS))
ci:
	@bash scripts/ci.sh all

$(addprefix ci-,$(CI_GROUPS)):
	@bash scripts/ci.sh $(@:ci-%=%)

# testall-core is the gate without the browser suite. CI runs testall-test as four jobs and puts
# them beside testall-scan, testall-docs and five browser-test shards, so the gate takes as long as
# the slowest job rather than all of them in a row (agni issue 1147). `make testall` still runs every
# target here, in the order below.
testall-core: testall-test testall-scan testall-docs

# testall-test builds and tests the engine, the examples, the web bundle, the Python client and the
# store backends, and checks every committed tree that a generator writes. CI runs its four parts as
# four jobs.
testall-test: testall-go testall-web testall-dist testall-stores

# test and web-test declare no prerequisites and read the corpus and the bundle that samples-oracle
# and ui leave behind, so each part below starts with those two.
#
# testall-go is the Go engine and the generated-tree checks. tidyall-check comes first, so "updates to
# go.mod needed" is diagnosed there rather than as a later test failure. wasm-test is the wasm engine's
# Go tests, and it sits here because its engine imports most of the packages test covers.
testall-go: tidyall-check ir-model-check fixture-copies-check proto-check samples-oracle ui test datasheet-test wasm-test

# testall-web is the three web packages' TypeScript suites. It runs no Go, so a Go-only change skips
# its CI job.
testall-web: samples-oracle ui web-test

# testall-dist is the examples, the Python client and the release archives.
testall-dist: samples-oracle ui examples-test python-test python-dist-check dist-check

# testall-scan is the static scanners. They read source alone, so they need no build and no corpus.
testall-scan: vet lint seccheck secrets binaries-check fetch-remote-check nul-check pipefail-grep-check exercise-formats-check exercises-check go-test-check

# testall-docs regenerates what the docsite captures and draws, and checks the committed copies still
# match. An engine change can alter what agni prints, so CI runs it for most Go changes, in a job of
# its own. tutorial-runs-check runs its 145 specs on one worker per core.
testall-docs: samples-oracle catalog-docs-check docsite-test tutorial-runs-check docsite-images-check

# Web viewer dev server. Builds the browser bundle, then serves it plus the Connect API with
# the in-repo fixture folders mounted (browse them in the left sidebar). Append your own
# corpus with EXTRA_MOUNTS, e.g.
#   make serve EXTRA_MOUNTS="--mount corpus=/path/to/designs --mount boards=$$HOME/boards"
# Override ADDR to change the port, or MOUNTS to replace the fixture set entirely.
ADDR ?= :8080
MOUNTS ?= --mount edif=readers/edif/testdata --mount kicad=readers/kicad/testdata --mount ipc=readers/ipc2581/testdata
EXTRA_MOUNTS ?=
# NATIVE_TOOLS enables native golden renderers by tool name (space-separated), e.g.
#   make serve NATIVE_TOOLS=kicad-cli
NATIVE_TOOLS ?=
NATIVE_FLAGS := $(foreach t,$(NATIVE_TOOLS),--enable-native $(t))
# PDF2DOC configures the doc-IR producer the datasheets workbench's "Extract (first pass)" action
# shells out to (invoked as "<PDF2DOC> <pdf> -o <sibling>"). The workbench is agnids, so it is
# `make dsserve` that passes it. Empty disables extraction, which is what you get
# until `make setup` has built the docling venv: the default below turns the button on exactly when
# there is an interpreter that can serve it, rather than wiring up a command that fails on click.
# Absolute, because the value outlives this make and is run by the server process. Override with a
# command of your own, or with PDF2DOC= to leave the action off.
#   make dsserve PDF2DOC="python3 datasheet/tools/pdf2doc/pdf2doc.py"
# PDF2DOC_PY and the rest of the datasheet tooling are defined in their own section further down.
PDF2DOC ?= $(if $(wildcard $(PDF2DOC_PY)),$(abspath $(PDF2DOC_PY)) $(abspath datasheet/tools/pdf2doc/pdf2doc.py))
# Recursive, not `:=`, because PDF2DOC above reads a variable defined later in this file.
PDF2DOC_FLAG = $(if $(strip $(PDF2DOC)),--pdf2doc '$(PDF2DOC)')
# SYMBOL_PATH points --symbol-path at an xschem/gEDA symbol library dir (repeatable flag,
# space-separated dirs here) for pin-level nets and faithful symbol artwork on .sch files;
# empty means components + net names + placeholder boxes (see docs/GETTING_STARTED.md).
SYMBOL_PATH ?=
SYMBOL_FLAGS := $(foreach p,$(SYMBOL_PATH),--symbol-path $(p))
# OVERLAY_FLAGS carries the catalog overlay a deployment serves with: --profile-path,
# --intent-path, --conventions. Separate from EXTRA_MOUNTS because these are not mounts but CATALOG
# inputs, and since WS3-109 they compose into every rule-running surface the server exposes. E.g.
#   make serve OVERLAY_FLAGS="--profile-path /path/to/profiles --conventions /path/to/conventions.yaml"
# An overlay is per-DEPLOYMENT config: a profile named after a built-in supersedes it for every
# design this server reads, so point it at an overlay that suits the whole mounted set.
OVERLAY_FLAGS ?=
# STORE is the WRITABLE directory the server keeps its records in (--store file://<dir>), created if
# absent: stored review runs, snapshot definitions, designs and projects (agni issue 1732). It is what
# the viewer's Review panel reads: without it the review resource methods answer "no review store
# configured" and the panel can show nothing, on any design. Deliberately separate from the read-only
# design mounts. Set it empty to serve without a store:
#   make serve STORE=
#
# The default is per-USER rather than per-checkout, and outside the repo on purpose. A stored run is
# about a DESIGN, not about which clone was serving when you saved it, so several checkouts sharing
# one store is the behaviour you want, and runs saved from a lane do not become untracked noise in
# it. The CLI flag itself stays explicit, with no default of its own: a deployed server should say
# where it writes rather than inherit a guess. This is the dev-convenience layer, where the cost of
# no default is a Review panel that is empty on every design until someone finds out why.
STORE ?= $(HOME)/.agni/store
STORE_FLAGS := $(if $(strip $(STORE)),--store file://$(abspath $(STORE)))
# DATASHEETS_URL is where the datasheets workbench (agnids, `make dsserve`) is served, so the viewer's
# landing page links its Datasheets card there. Empty hides the card.
#   make serve DATASHEETS_URL=http://localhost:8090
DATASHEETS_URL ?=
DATASHEETS_FLAG := $(if $(strip $(DATASHEETS_URL)),--workbench-url $(DATASHEETS_URL))
serve: ui
	$(GO) run ./cmd/agni serve --addr $(ADDR) $(MOUNTS) $(EXTRA_MOUNTS) $(NATIVE_FLAGS) $(SYMBOL_FLAGS) $(OVERLAY_FLAGS) $(STORE_FLAGS) $(DATASHEETS_FLAG)

# The datasheets workbench is agnids, built from the datasheet module (agni issue 744), so it serves
# separately from the viewer. It mounts DATASHEET_DIR as `ds`, reads the workbench assets out of this
# checkout's datasheet/web/, and passes PDF2DOC so Extract works once `make setup` has built the
# docling venv. VIEWER_URL links the workbench's heading back to a running viewer.
#
# CORPUS_DIR is the corpus store: the workbench's drafts and the published specs, which `agni serve
# --datasheets http://localhost:8090` reads (agni issue 749). A fresh one is created on first use,
# and agnids indexes it at start.
#   make dsserve DATASHEET_DIR=/path/to/datasheets
#   make dsserve DATASHEET_DIR=/path/to/datasheets CORPUS_DIR=/path/to/corpus
DS_ADDR ?= :8090
CORPUS_DIR ?= $(DATASHEET_DIR)/corpus
dsserve: ui
	mkdir -p $(abspath $(CORPUS_DIR))
	cd datasheet && $(GO) run ./cmd/agnids serve --addr $(DS_ADDR) --web-dir $(CURDIR)/datasheet/web --mount ds=$(abspath $(DATASHEET_DIR)) --corpus $(abspath $(CORPUS_DIR)) $(PDF2DOC_FLAG) $(if $(strip $(VIEWER_URL)),--viewer-url $(VIEWER_URL))

# Build the datasheet service binary beside bin/agni.
agnids:
	cd datasheet && $(GO) build -o $(CURDIR)/bin/agnids ./cmd/agnids

# One-command self-contained demo. Builds the web bundle and serves the viewer with only the
# shareable demo/ boards mounted (no private data). Open the printed URL, pick a board in the
# left tree, and explore the render, checks, and query panels. See demo/README.md.
demo: ui
	@echo "Agni demo: open http://localhost$(ADDR) and load showcase.fires.kicad_pro (or .passes)"
	$(GO) run ./cmd/agni serve --addr $(ADDR) --mount demo=demo

# Documentation site. The live site is the s3gen app in docsite/, which owns its own targets
# (make -C docsite run|build|gh-pages) and deploys via the docs.yml GitHub Actions workflow on
# each published release. ghserve/ghbuild are thin aliases to the docsite targets for muscle memory.
# docs-site builds what Pages serves, the demo included, and docs-deploy publishes by dispatching
# that workflow, since Pages serves only its artifact. Regenerate the rule/relation catalog with
# catalog-docs first if the engine catalog changed.
ghserve:
	$(MAKE) -C docsite run

ghbuild:
	$(MAKE) -C docsite build

# Install the node dependencies of the whole pnpm workspace (the root pnpm-workspace.yaml: web/,
# web-shared/, datasheet/web/), into one lockfile. Run once before the first build (or after
# dependency changes); ui and web-test assume it has run.
web-install:
	pnpm install

# Build the browser bundles (esbuild + Solid): the viewer's into web/static/ and the datasheets
# workbench's into datasheet/web/static/. Run web-install once first (or after dependency changes).
ui:
	cd web && pnpm build
	$(GO) run ./tools/precompress $$(ls web/static/*.js web/static/*.css)
	cd datasheet/web && pnpm build

# Native-tools container (Dockerfile.nattools): a Linux/X11 tool host with kicad-cli, xschem,
# Lepton, and agni, reached over SSH. The agni SERVER runs on the host; this is only the tools.
# natup runs sshd detached and authorizes PUBKEY; natrender/natopen below drive the tools over that
# connection. Pass your design folders in with NATIVE_DOCKER_MOUNTS (docker -v), e.g.
#   make natup NATIVE_DOCKER_MOUNTS="-v $$HOME/boards:/boards"
NATIVE_IMAGE ?= agni-native
NATIVE_NAME ?= agni-nattools
SSH_PORT ?= 2222
NATIVE_DOCKER_MOUNTS ?=
PUBKEY ?= $(HOME)/.ssh/id_ed25519.pub

natimage:
	docker build -f Dockerfile.nattools -t $(NATIVE_IMAGE) .

natup: natimage
	-docker rm -f $(NATIVE_NAME) 2>/dev/null
	docker run -d --name $(NATIVE_NAME) -p $(SSH_PORT):22 \
		-v "$(PUBKEY):/home/agni/.ssh/authorized_keys:ro" $(NATIVE_DOCKER_MOUNTS) $(NATIVE_IMAGE)
	@echo "nattools up: ssh -p $(SSH_PORT) agni@localhost   (X11: ssh -X ...)"

natdown:
	-docker rm -f $(NATIVE_NAME)

natlogs:
	docker logs -f $(NATIVE_NAME)

# The ssh invocation the two file-driven targets below share. LC_ALL is forced to a locale the slim
# image actually has: Lepton's guile aborts on a forwarded LANG it cannot find.
SSH := ssh -p $(SSH_PORT) -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o SetEnv=LC_ALL=C.UTF-8

# Native render inside the running container, written back to the bind mount. FILE and OUT are
# paths INSIDE the container, so both must fall under a directory natup mounted.
#   make natrender FILE=/boards/amp/amp.sch OUT=/boards/amp.svg
natrender:
	@[ -n "$(FILE)" ] && [ -n "$(OUT)" ] || { echo "usage: make natrender FILE=<path in container> OUT=<path in container>"; exit 2; }
	$(SSH) agni@localhost agni native render $(FILE) -o $(OUT)

# Open a design's native GUI in the container; the window appears via XQuartz, so install and start
# that first. FILE is a path inside the container. Blocks until you close the window.
#   make natopen FILE=/boards/amp/amp.sch
natopen:
	@[ -n "$(FILE)" ] || { echo "usage: make natopen FILE=<path in container>"; exit 2; }
	$(SSH) -X agni@localhost agni native open $(FILE)

# The examples under examples/ are each their own Go module (their own go.mod, to keep demokit
# and its terminal-UI deps out of the engine go.mod), so `test` above does not reach them.
# Build and test each example module explicitly. Run this after changing anything the examples
# consume (the public reader/diff/check/render APIs or examples/common).
# The docsite is its own Go module, so the engine's `test` target never reaches it. Its tests are
# the nav-wiring invariants: adding a section takes five coordinated edits across four files and
# nothing else checks them.
docsite-test:
	@cd docsite && go test ./...

EXAMPLE_MODS := $(dir $(wildcard examples/*/go.mod))
# The datasheet module (agni issue 744) is its own module downstream of this one, so `go test ./...`
# from the root never reaches it.
datasheet-test:
	cd datasheet && $(GO) vet ./... && $(GO) test ./...

examples-test: agni python-venv samples-oracle
	@for d in $(EXAMPLE_MODS); do \
		echo "== $$d =="; \
		( cd $$d && $(GO) build ./... && $(GO) test ./... ) || exit 1; \
	done
	@echo "== clients/python/examples =="
	cd $(PY_CLIENT) && AGNI_BIN=$(CURDIR)/bin/agni PYTHONDONTWRITEBYTECODE=1 .venv/bin/pytest -q tests/test_example.py
	@echo "examples: all modules build + test OK"

# =============================================================================
# Container image
# =============================================================================

# The packaged server (Dockerfile): engine + web viewer + the KiCad/xschem/gEDA symbol
# libraries. Designs come in as bind mounts under /workspace, one -v per folder, no flags.
#   make image                      # build ghcr.io/panyam/agni:dev
#   make image IMAGE_TAG=v0.1.0     # build the release tag
#   make dockserve DESIGNS=~/boards # serve those designs on :8080 from the image
IMAGE_NAME ?= ghcr.io/panyam/agni
IMAGE_TAG ?= dev
IMAGE := $(IMAGE_NAME):$(IMAGE_TAG)

# VERSION reaches the build as --build-arg because the image has no .git to derive it from; see
# the ARG in the Dockerfile. It defaults to IMAGE_TAG so `make image IMAGE_TAG=v0.1.0` produces a
# binary that reports v0.1.0, keeping the image tag and the build's own claim about itself in step.
image:
	docker build --build-arg VERSION=$(IMAGE_TAG) -t $(IMAGE) .

# The datasheet service (Dockerfile.agnids): agnids, the workbench, and the docling stack with its
# models prefetched, so Extract works offline. Same IMAGE_TAG, so one release names both images.
#   make dsimage
#   docker run -p 8090:8090 --user $$(id -u) -v ~/datasheets/ti:/datasheets/ti ghcr.io/panyam/agnids:dev
DS_IMAGE_NAME ?= ghcr.io/panyam/agnids
DS_IMAGE := $(DS_IMAGE_NAME):$(IMAGE_TAG)
dsimage:
	docker build -f Dockerfile.agnids --build-arg VERSION=$(IMAGE_TAG) -t $(DS_IMAGE) .

# dockserve is serve's container twin: same MOUNTS / EXTRA_MOUNTS / DESIGNS / ADDR, run from the
# image instead of `go run`.
#
#   make dockserve                                     # the fixture mounts, from the image
#   make dockserve DESIGNS=~/boards                    # plus a folder of your own
#   make dockserve EXTRA_MOUNTS="--mount corpus=/data" # the same flag serve takes
#
# The work is in tools/dockserve.sh, whose header documents the whole contract: which of serve's
# parameters cannot cross into a container, and why refusing one the caller typed but dropping one
# the environment supplied is the same rule rather than two.
DESIGNS ?=
# The overlay catalog (profiles/, conventions.yaml) as a single host DIRECTORY, mounted read-only.
# serve takes assembled flags; the container needs the folder, since it has to cross the boundary.
OVERLAY_DIR ?=
# Escape hatch for anything else the run needs: extra -v, --user, -e, a different --network.
DOCKER_FLAGS ?=
DOCKER_NAME ?= agni-dockserve

# The names the CALLER typed on this command line, out of the two the script may have to refuse.
# $(origin) is the only thing that can tell a typed argument from ambient config, and it exists only
# here, so the answer is computed in make and passed down.
DOCKSERVE_CLI_SET = $(foreach v,NATIVE_TOOLS OVERLAY_FLAGS,$(if $(filter command line,$(origin $(v))),$(v)))

dockserve:
	@MAKE='$(MAKE)' IMAGE='$(IMAGE)' ADDR='$(ADDR)' \
	  MOUNTS='$(MOUNTS)' EXTRA_MOUNTS='$(EXTRA_MOUNTS)' DESIGNS='$(strip $(DESIGNS))' \
	  OVERLAY_DIR='$(strip $(OVERLAY_DIR))' OVERLAY_FLAGS='$(strip $(OVERLAY_FLAGS))' \
	  STORE='$(strip $(STORE))' NATIVE_TOOLS='$(strip $(NATIVE_TOOLS))' \
	  SYMBOL_PATH='$(strip $(SYMBOL_PATH))' \
	  DOCKER_FLAGS='$(DOCKER_FLAGS)' DOCKER_NAME='$(DOCKER_NAME)' \
	  CLI_SET='$(DOCKSERVE_CLI_SET)' \
	  tools/dockserve.sh

# Stop a detached dockserve (one started with DOCKER_FLAGS=-d). A foreground one ends on Ctrl-C.
dockstop:
	-docker rm -f $(DOCKER_NAME)

# =============================================================================
# Release
# =============================================================================
#
# For the CLI, a release is a git tag and nothing else. Go modules resolve versions from tags, so
# `go install github.com/panyam/agni/cmd/agni@v0.1.0` works the moment the tag is pushed, with no
# build artifacts to upload and no separate release pipeline to keep green.
#
# The container image follows automatically. Pushing the tag triggers .github/workflows/release.yml,
# which builds the image FROM that tag, stamps the same version into the binary, pushes it to GHCR,
# and then pulls it back to confirm it reports the tag it is labelled with. So the whole release is:
#
#   make testall                    # the gate; CI runs exactly this
#   make tag-push V=v0.1.0          # the Go release AND, via the workflow, the image
#
# The two versions are no longer kept in step by hand. They were, briefly, and the hazard was that
# `make image IMAGE_TAG=` taking a different value than `make tag-push V=` would ship an image
# labelled one version whose binary reported another, which is the confusion the version stamp
# exists to remove. The tag is now the only input.
#
# `make image` below still exists for building locally without publishing.

# Sub-modules that get tagged alongside the root module. Every IMPORTABLE sub-module (one with
# its own go.mod that a downstream user would `go get`) needs its own tag here, because a
# `replace` directive in it is ignored once someone imports it rather than building it.
#
# Empty on purpose today. The other go.mod files in this tree are examples/*/ (the demokit
# walkthroughs, kept out of the engine go.mod so its dependency set stays lean, per
# examples/CONVENTIONS.md) and docsite/ (the s3gen site). Neither is meant to be imported. Add a
# path here the moment one is, or `go get` against it resolves to a pseudo-version instead of the
# release.
SUB_MODS_TO_TAG :=

# Every ref a release creates: the root tag plus one per importable sub-module. Computed rather
# than repeated so tag and tag-push cannot disagree about what a release consists of, and so an
# empty SUB_MODS_TO_TAG yields exactly one ref rather than a stray "/$(V)".
TAG_REFS = $(V) $(foreach m,$(SUB_MODS_TO_TAG),$(m)/$(V))

# Shared preconditions. V must be present and must be v-prefixed semver, which is not style
# preference: the Go module proxy will not serve a tag in any other shape, and a mistagged
# release is only fixable by deleting a published tag. The already-exists check catches a re-run
# before it half-creates a set of refs.
# check_semver checks V's shape alone. compose-release runs after the tag exists, so it cannot use
# check_version, which also refuses a tag already made.
define check_semver
	if [ -z "$(V)" ]; then echo "Usage: make $@ V=v0.1.0"; exit 1; fi; \
	case "$(V)" in \
		v[0-9]*.[0-9]*.[0-9]*) ;; \
		*) echo "V must be v-prefixed semver, e.g. v0.1.0 (the Go module proxy will not serve other shapes)"; exit 1;; \
	esac
endef

define check_version
	$(check_semver); \
	if git rev-parse -q --verify "refs/tags/$(V)" >/dev/null; then \
		echo "tag $(V) already exists locally; pick the next version or delete it first"; exit 1; \
	fi
endef

# Create the release tags locally without pushing, so you can inspect them first.
#   make tag V=v0.1.0
tag:
	@$(check_version)
	@echo "Tagging $(V) at $$(git rev-parse --short HEAD) on $$(git branch --show-current)..."
	@for ref in $(TAG_REFS); do \
		echo "  $$ref"; \
		git tag -a $$ref -m "$$ref" || exit 1; \
	done
	@echo ""
	@echo "Tags created locally. Push with:"
	@echo "  git push origin $(TAG_REFS)"
	@echo "or re-run as: make tag-push V=$(V)"

# Tag and push in one step. This is the one that publishes: a pushed tag is immediately
# resolvable by the Go module proxy and is not safely retractable afterwards.
#   make tag-push V=v0.1.0
# The compose bundles a release attaches, with the release's version as their default: the trial
# bundle (agni issue 1057), deploy/compose.yaml and its env example, and the enterprise bundle (agni
# issue 1802), deploy/enterprise/ as dist/agni-enterprise-V.tar.gz, so its compose.yaml, env.example
# and access.yaml unpack into a folder of their own.
#   make compose-release V=v0.2.4
compose-release:
	@$(check_semver)
	mkdir -p dist dist/agni-enterprise
	sed 's/$${AGNI_VERSION:-latest}/$${AGNI_VERSION:-$(V)}/' deploy/compose.yaml > dist/compose.yaml
	sed 's/^AGNI_VERSION=latest/AGNI_VERSION=$(V)/' deploy/env.example > dist/env.example
	@grep -q 'AGNI_VERSION:-$(V)' dist/compose.yaml || { echo "dist/compose.yaml was not pinned to $(V)"; exit 1; }
	sed 's/$${AGNI_VERSION:-latest}/$${AGNI_VERSION:-$(V)}/' deploy/enterprise/compose.yaml > dist/agni-enterprise/compose.yaml
	sed 's/^AGNI_VERSION=latest/AGNI_VERSION=$(V)/' deploy/enterprise/env.example > dist/agni-enterprise/env.example
	cp deploy/enterprise/access.yaml dist/agni-enterprise/access.yaml
	@[ "$$(grep -c 'AGNI_VERSION:-$(V)' dist/agni-enterprise/compose.yaml)" = 2 ] || { echo "dist/agni-enterprise/compose.yaml was not pinned to $(V) for both images"; exit 1; }
	tar -czf dist/agni-enterprise-$(V).tar.gz -C dist agni-enterprise

# Run deploy/compose.yaml over the tutorial project against an image, as the images and release
# workflows do (agni issue 1057). CONTAINER=podman uses podman compose.
#   make compose-smoke                      the image `make image` built
compose-smoke:
	hack/compose_smoke.sh $(IMAGE_NAME) $(IMAGE_TAG)

tag-push:
	@$(MAKE) tag V=$(V)
	git push origin $(TAG_REFS)

# devci runs this after a green run on the default branch, in a worktree detached at that
# commit. It tags the next patch version without a GitHub release; `dagbump publish` makes the
# release later. The flags are in dagbump's README, "Staged releases".
tag-next:
	go run github.com/panyam/devloop/cmd/dagbump@v0.8.8 release --next-patch --no-github-release --allow-lagging --branch $(LOCAL_CI_BRANCH)

# Force-regenerate every tutorial command capture, ignoring the input stamps, and report what moved.
# Commit whatever it changes, after reading it.
#
# The FORCING is the whole point, and it is why tutorial-runs-check below has to run this rather than
# an ordinary docsite build. A capture's stamp hashes its spec and its fixture, NOT the engine, so an
# engine change that alters output leaves every stamp valid and the cached build regenerates nothing.
# Measured: after changing the coverage line's wording, a plain `go run . -build` rewrote 0 captures
# and this target rewrote 12.
#
# Every runs/ directory under content/, not just the tutorials' one. A second section with generated
# captures (learn/) went stale silently the moment it existed, because this target named one path.
tutorial-runs:
	@find docsite/content -path '*/runs/*.output' -delete
	@cd docsite && $(GO) run . -build >/dev/null 2>&1
	@git status --short -- docsite/content || true
	@echo "tutorial captures regenerated; review the diff above before committing"

# Fail when a committed capture disagrees with what the engine produces today.
#
# This was left out of `testall` on purpose, to keep the docs pipeline off the per-push path and
# accept that a regression surfaced later rather than immediately. The measurement that reopened that
# trade is 15 seconds for a full regeneration, against a gate already minutes long.
#
# What went uncaught meanwhile is wider than engine drift. A capture edited BY HAND keeps its stamp
# and passes every existing check, because nothing compared a committed body against a fresh run.
#
# IT SNAPSHOTS AND RESTORES rather than inspecting `git status` like catalog-docs-check, for the
# reason proto-check spells out above: a git-status check forces a regenerate -> COMMIT -> gate
# ordering, so freshly regenerated but uncommitted output reads as stale. Captures move on any
# fixture or output change, which is often, and the natural loop is to regenerate and run the gate
# before committing. This leaves the tree exactly as it found it, pass or fail, and says which target
# to run. The snapshot goes through tar rather than `cp --parents`, which is GNU-only and is not
# on macOS.
tutorial-runs-check:
	./hack/tutorial_runs_check.sh

# Fail when an engine-drawn image the docsite embeds disagrees with what the engine draws today.
# Same posture as tutorial-runs-check (snapshot, regenerate, compare, restore), over what
# docsite/images.sh renders. About two seconds once the engine is built. It needs the Jetson board, so
# it names samples-oracle rather than trusting the order testall lists it in (agni issue 453).
docsite-images-check: samples-oracle
	./hack/docsite_images_check.sh

# =============================================================================
# Datasheet tooling
# =============================================================================
#
# datasheet/tools/pdf2doc derives doc-IR from a datasheet PDF. It is prototype Python, never in CI, and needs
# docling, so it runs out of a venv `make setup` builds rather than the engine toolchain.
#
# The corpus it sweeps is a folder of parts laid out as <vendor>/<PART>/, each part dir holding its
# source PDF(s) and every generated or HITL artifact beside them (doc-IR, PartSpec). Vendor PDFs are
# licensed material and must not be committed here, so DATASHEET_DIR names a local, gitignored
# folder by default and takes an absolute path to one kept anywhere else.

# One-time (idempotent): build the venv, install docling, and PREFETCH its models so the first
# `make pdf2doc` (or the workbench's Extract button) does not stall on a model download. Re-run to
# repair the env. docling comes from the same lock as the agnids image, with hashes (C37), so a local
# Extract runs the docling the image runs. To move it, change datasheet/tools/pdf2doc/deps/pyproject.toml,
# run `make pdf2doc-lock`, and re-run this. torch has no wheels for python 3.14, so the venv is built with
# 3.12; override VENV_PY for another base.
#
# The prefetch RUNS pdf2doc once over a synthetic page (datasheet-models), because that is the only
# prefetch that provably fetches what Extract loads. docling's converter reads its models from the
# Hugging Face cache, and `docling-tools models download` fills a different directory
# (~/.cache/docling/models, 1.4GB) that this path never reads, so after it an offline Extract failed
# and an online one downloaded again (agni issue 786). The agnids image prefetches the same way.
#
# WHERE THE VENV LIVES is a lookup rather than a fixed path, because the docling dependency set runs
# to gigabytes and several worktrees of this repo should not each carry one. The search order is
# repo-local .venv first, then the PARENT directory's, which is the shared slot when clones sit side
# by side under one root (~/work/agni/{main,feature-x}/ all find ~/work/agni/.venv). Nothing found
# means `make setup` builds the repo-local one. Override VENV_DIR for an env somewhere else, or
# extend VENV_SEARCH to add a slot to the order.
VENV_PY ?= /opt/homebrew/bin/python3.12
VENV_SEARCH ?= .venv ../.venv
VENV_DIR ?= $(patsubst %/bin/python,%,$(firstword $(wildcard $(addsuffix /bin/python,$(VENV_SEARCH))) .venv/bin/python))
# PDF2DOC_LOCK names this machine's lock: darwin-arm64 on a Mac, amd64 or arm64 on Linux. The extra
# index serves the Linux `+cpu` torch wheels, and each wheel must still match a hash in the lock.
PDF2DOC_DEPS := datasheet/tools/pdf2doc/deps
PDF2DOC_LOCK ?= $(if $(filter Darwin,$(shell uname -s)),darwin-$(shell uname -m),$(if $(filter x86_64,$(shell uname -m)),amd64,arm64))
PYTORCH_CPU_INDEX := https://download.pytorch.org/whl/cpu
$(VENV_DIR)/bin/python:
	$(VENV_PY) -m venv $(VENV_DIR)
setup: $(VENV_DIR)/bin/python
	$(VENV_DIR)/bin/python -m pip install --require-hashes --extra-index-url $(PYTORCH_CPU_INDEX) -r $(PDF2DOC_DEPS)/requirements-$(PDF2DOC_LOCK).txt
	$(MAKE) datasheet-models
	@echo "setup: $(VENV_DIR) ready (docling + prefetched models)"

# Recompile the docling locks (C37) from $(PDF2DOC_DEPS)/pyproject.toml: one per Linux architecture
# for the agnids image, and one for `make setup` on a Mac. torch's macOS wheels need macOS 14.
.PHONY: pdf2doc-lock
pdf2doc-lock:
	cd $(PDF2DOC_DEPS) && uv pip compile pyproject.toml --python-version 3.12 \
		--python-platform x86_64-manylinux_2_28 --generate-hashes --quiet -o requirements-amd64.txt
	cd $(PDF2DOC_DEPS) && uv pip compile pyproject.toml --python-version 3.12 \
		--python-platform aarch64-manylinux_2_28 --generate-hashes --quiet -o requirements-arm64.txt
	cd $(PDF2DOC_DEPS) && MACOSX_DEPLOYMENT_TARGET=14.0 uv pip compile pyproject.toml --python-version 3.12 \
		--python-platform aarch64-apple-darwin --generate-hashes --quiet -o requirements-darwin-arm64.txt

# Fetch the models Extract uses by running pdf2doc once over the synthetic warm-up page, into the
# Hugging Face cache docling reads. The output is thrown away.
datasheet-models:
	@out=$$(mktemp -d) && \
	$(VENV_DIR)/bin/python datasheet/tools/pdf2doc/pdf2doc.py datasheet/tools/pdf2doc/testdata/warmup.pdf -o $$out/warmup.doc.textproto && \
	rm -rf $$out

# The python pdf2doc runs under: the venv once setup has built one, else whatever python3 is on the
# PATH (which works only if docling is installed there).
PDF2DOC_PY ?= $(if $(wildcard $(VENV_DIR)/bin/python),$(VENV_DIR)/bin/python,python3)
DATASHEET_DIR ?= datasheets

# Derive doc-IR from one PDF and validate it against the contract. OUT is conventionally the PDF's
# sibling <stem>.doc.textproto. The workbench (agnids) reads it when its corpus store has no doc-IR
# for that PDF.
#   make pdf2doc PDF=datasheets/ti/LM1117/LM1117.pdf OUT=datasheets/ti/LM1117/LM1117.doc.textproto
pdf2doc:
	@[ -n "$(PDF)" ] && [ -n "$(OUT)" ] || { echo "usage: make pdf2doc PDF=<file.pdf> OUT=<file.doc.textproto> [PAGES=<first>-<last>]"; exit 2; }
	$(PDF2DOC_PY) datasheet/tools/pdf2doc/pdf2doc.py $(PDF) -o $(OUT) $(if $(PAGES),--pages $(PAGES))
	cd datasheet && $(GO) run ./tools/pdf2doc/validate $(abspath $(OUT))

# Report-only extraction status: per part, whether each PDF has a fresh, stale, or absent doc-IR, and,
# when CORPUS_DIR exists, which drafts cite the part's PDFs and whether each is published (agni issue
# 749). Reads doc-IR content_hash + producer and the corpus store, and writes nothing.
#
# The --toolchain value is the producer string the INSTALLED docling would stamp now, which is what
# lets the walker flag a doc-IR that predates a toolchain bump. It is computed in the recipe rather
# than in a variable so that an unrelated `make test` never pays for a python startup, and it is
# best-effort: docling missing means the flag is omitted and only hash freshness gets reported.
datasheets-status:
	@v=$$($(PDF2DOC_PY) -c "import importlib.metadata as m; print(m.version('docling'))" 2>/dev/null); \
	cd datasheet && $(GO) run ./tools/datasheetstatus $${v:+--toolchain docling/$$v} $(if $(wildcard $(CORPUS_DIR)),--corpus $(abspath $(CORPUS_DIR))) $(abspath $(DATASHEET_DIR))

# Run pdf2doc on exactly the PDFs the walker flags as not-extracted or stale-source (fresh ones are
# skipped; a stale-toolchain refresh stays a deliberate `make pdf2doc PDF=... OUT=...`). Each PDF's
# doc-IR is written to its sibling <stem>.doc.textproto in the same part dir.
pdf2doc-all:
	@cd datasheet && $(GO) run ./tools/datasheetstatus --list $(abspath $(DATASHEET_DIR)) | while read -r pdf; do \
		out="$${pdf%.pdf}.doc.textproto"; \
		echo "pdf2doc: $$pdf -> $$out"; \
		$(PDF2DOC_PY) $(CURDIR)/datasheet/tools/pdf2doc/pdf2doc.py "$$pdf" -o "$$out"; \
	done

# The TypeScript client (agni issue 1630): typecheck the client and its example, compile the client
# as it would publish, and run its tests. The tests start an `agni serve` from bin/agni and replay
# clients/wirefixtures/fixtures.json against it. CI runs this in the clients job.
.PHONY: ts-client-test
ts-client-test: agni
	cd clients/ts && pnpm run typecheck && pnpm run build && rm -rf dist
	cd clients/examples/ts && pnpm run typecheck
	cd clients/ts && AGNI_BIN=$(CURDIR)/bin/agni pnpm test

# make lgtm loads deploy/grafana's dashboards into the folder agni of the one local Grafana stack every
# goapplib app shares, starting the stack first if it isn't running (agni issue 2356, goapplib#340).
# make lgtm-up, lgtm-down and lgtm-status run the stack's other commands.
LGTM_APP = agni
LGTM_DASHBOARDS = deploy/grafana
-include $(shell $(GO) list -m -f '{{.Dir}}' github.com/panyam/goapplib/telemetry 2>/dev/null)/lgtm/lgtm.mk
