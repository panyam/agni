# agni's exercises, one per mission, included by the top-level Makefile (agni issue 2284). Each runs
# from the repo root as `make exercise-<name>`, or from here as `make -C exercises <name>`. The rules
# keep the exercise- prefix because the root already has targets such as walk, formats and checks.
# exercises/CLAUDE.md says how to add one.

# The table step of exercise-formats, over canned go test -json output, so it needs no corpus.
exercise-formats-check:
	exercises/formats_test.sh

# The revision-audit mission's exercise (agni issue 843): two revisions of the tutorial gateway into one
# workbook plus a markdown summary of every tab, the example agni issue 823 finished.
# It runs the checkout's binary and the client's venv, so neither a stale agni on PATH nor a python3
# without the client changes what it reports. Writes outside the repo, under EXERCISE_OUT.
EXERCISE_OUT ?= /tmp/agni-exercise

exercise-revision-audit: agni python-venv
	$(PY_VENV)/bin/python $(PY_CLIENT)/examples/revision_audit.py --agni $(CURDIR)/bin/agni -o $(EXERCISE_OUT)/revision-audit.xlsx

# The design-store mission's exercise (agni issues 1691, 1696, 1746): Jetson 1.1.2 and 1.1.3 pushed to
# a server as two designs of one series with their project as a library and a rule set, a report
# kept through a project, 1.1.3's schematic replaced, and the store read back after a restart. It runs the checkout's binary on
# its own port and writes under EXERCISE_OUT. STORE=sqlite keeps the store in sqlite, and STORE_URL
# names any other store, such as postgres:// or datastore:// (agni issue 1733).
STORE ?= file
STORE_URL ?=
exercise-design-store: agni samples-revisions
	$(MAKE) -C examples/jetson-project revision
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) EXERCISE_STORE=$(STORE) EXERCISE_STORE_URL=$(STORE_URL) ./exercises/design_store.sh

# The series mission's exercise (agni issues 2427, 2428): a project holding series DV0 and DV1, one
# board saved as revisions in both, a rename, a refused delete, an archive, an unlink, a ship report
# and a restart, all through the API with curl as Connect JSON. Step 9 opens exercises/series-legacy,
# a store written before series. It runs the checkout's binary on its own port and writes under
# EXERCISE_OUT. STORE and STORE_URL pick the store as design-store takes them. A check a mission
# ticket still has to make pass prints WAIT #N; EXERCISE_CLOSED=N,M treats those tickets as closed.
exercise-series: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) EXERCISE_STORE=$(STORE) EXERCISE_STORE_URL=$(STORE_URL) ./exercises/series.sh

# The libraries mission's exercise (agni issues 2637, 2638, 2677, 2678): agni config push keeps lab's
# lexicon, BOM mapping and rule set, and a board reads under them. It sets a BOM quantity column,
# declares a key, adds an assignment and approves an alternate part, each over its resource's service
# into that resource's draft. It tries the drafts against the board, commits them and checks the board
# again. Step 6 edits rule set team's group kinds and asserts the same way (agni issue 2647), step 7
# keeps a symbol pack and a module, and step 8 checks the server serves no libraries/ (agni issue
# 2692). It goes through the API with curl as Connect JSON, except the push and the config, which run
# the CLI. It runs
# the checkout's binary on its own port and writes under EXERCISE_OUT. A check a mission ticket still
# has to make pass prints WAIT #N; EXERCISE_CLOSED=N,M treats those tickets as closed.
exercise-libraries: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/libraries.sh

# The team mission's exercise (agni issues 2472, 2466): a team's install brought up on kind with
# deploy/team, seeded from agni-samples, walked as alice, taken down and up, reloaded, reset and seeded
# one folder at a time, then brought up at the latest release. It runs its own cluster on port 9444
# with its data under EXERCISE_OUT, so the install `make team-up` keeps is left alone, and deletes it
# at the end unless EXERCISE_KEEP=1. SAMPLES_DIR is the agni-samples checkout, ../agni-samples by
# default. EXERCISE_RELEASE names step 8's release, and none skips it.
exercise-team: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/team.sh

# The shared-corpus mission's exercise (agni issues 2505, 2504): a team's install and the datasheet
# side as its own release, both on kind and seeded from agni-samples. A fact published in the
# workbench reaches every serve pod with no restart and no design prepared again. It runs its own
# cluster on port 9445, and deletes it at the end unless EXERCISE_KEEP=1.
exercise-corpus: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/corpus.sh

# The runtime-mounts exercise (agni issue 1735): a GitHub mount over Antmicro's Jetson baseboard at
# 1.1.2 made on a running server, browsed, and listed again after a restart. It reads GitHub, so it
# is run by hand. TestServeMakesAGitHubMountOverConnect runs the same steps against a fake GitHub.
exercise-mounts: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/mounts.sh

# The enterprise mission's exercise (agni issues 1799, 1800): agni serve with TLS, tokens, sign-in
# through a GitHub App, a connections key and webhooks, against a fake GitHub Enterprise Server, with
# two people, one of whom can read the private repos. It needs no network, so CI runs it in a job
# of its own. A step that waits on an open ticket prints FAIL (waits on #N).
exercise-enterprise: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/enterprise.sh

# The same exercise against the enterprise compose bundle (agni issue 1802), over an image rather than
# this checkout's server: the one `make image` built, or a release's with IMAGE_NAME and IMAGE_TAG.
# It needs docker (CONTAINER=podman for podman). The images and release workflows run it.
#   make exercise-enterprise-bundle IMAGE_NAME=ghcr.io/panyam/agni IMAGE_TAG=v0.11.0
exercise-enterprise-bundle: agni image-present
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) EXERCISE_SERVE=bundle AGNI_IMAGE=$(IMAGE_NAME) AGNI_VERSION=$(IMAGE_TAG) ./exercises/enterprise.sh

# The same exercise against the Helm chart in deploy/helm/agni (agni issue 1803), installed into the
# cluster kubectl points at, behind its ingress. `make kind-up` makes that cluster on this machine;
# CI makes it with panyam/ci-actions' kind-ingress. It needs helm and kubectl.
#   make kind-up exercise-enterprise-helm
exercise-enterprise-helm: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) EXERCISE_SERVE=helm AGNI_IMAGE=$(IMAGE_NAME) AGNI_VERSION=$(IMAGE_TAG) ./exercises/enterprise.sh

# The platform-chart mission's exercise (agni issues 2378 and 2379): agni's serve pods in a stand-in
# platform chart, exercises/platform-chart, with agni's chart rendering only the ingest and hub pods
# into it (render.only, agni issue 2375). Step 1 runs bin/agni here. The rest need helm, kubectl and a
# cluster with ingress-nginx and $(IMAGE) loaded. The upgrade step moves to a second build of the same
# tree, $(IMAGE)-next, which this rule builds and loads. A step a mission ticket still has to fix
# prints WAIT #N, and fails once GitHub reports #N closed.
#   make image kind-up exercise-platform-chart
exercise-platform-chart: agni
	./hack/fetch_samples.sh oracle-corpus
	docker image inspect $(IMAGE)-next >/dev/null 2>&1 || docker build --build-arg VERSION=$(IMAGE_TAG)-next -t $(IMAGE)-next .
	KIND_CLUSTER=$(KIND_CLUSTER) ./hack/kind_up.sh $(IMAGE)-next
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) AGNI_IMAGE=$(IMAGE_NAME) AGNI_VERSION=$(IMAGE_TAG) AGNI_NEXT_VERSION=$(IMAGE_TAG)-next ./exercises/platform_chart.sh

# The multi-replica mission's exercise (agni issue 2124): three sample boards profiled with
# `agni trial --profile` (agni issue 2123), then the chart as three replicas on kind over Postgres and
# a bucket (agni issue 1827). The sample boards come from the oracle corpus, which it fetches. It
# needs helm, kubectl, and a cluster with ingress-nginx and $(IMAGE) loaded. EXERCISE_BOARDS and
# SAMPLES_BOARDS pick other boards, largest last.
#   make image kind-up exercise-multi-replica
exercise-multi-replica: agni
	./hack/fetch_samples.sh tutorial-board oracle-corpus
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) AGNI_IMAGE=$(IMAGE_NAME) AGNI_VERSION=$(IMAGE_TAG) ./exercises/multi_replica.sh

# The azure_customer mission's exercise (agni issues 2266, 2275): a customer's Azure set up on kind,
# with Azurite for Blob Storage, Postgres for the store and oneauth's fake OIDC issuer for Entra. It
# installs the chart from one azure: section and runs agni serve --check in the pod, signs a person
# in, drops two boards into the design container and waits for their parts, restarts the pod and
# opens them with no parse, and refuses a person outside the group. It needs helm, kubectl, and a
# cluster with ingress-nginx and $(IMAGE) loaded, and runs agni only in the image.
# RESTARTS=n repeats step 5's restart and opens n times. AZURE=live runs the same steps against a
# sandbox subscription, by hand, with the AZURE_* variables "Try the whole setup on a sandbox
# subscription" in guide/deploying.md lists and bin/agni from make agni (agni issue 2266).
#   make image kind-up exercise-azure
#   make -C exercises azure
exercise-azure:
	RESTARTS=$(RESTARTS) EXERCISE_OUT=$(EXERCISE_OUT) AGNI_IMAGE=$(IMAGE_NAME) AGNI_VERSION=$(IMAGE_TAG) ./exercises/azure.sh

# The linked-sources mission's exercise (agni issues 1722, 1723): a design's schematic and board linked
# to Antmicro's Jetson baseboard repo at 1.1.2, checked, moved to 1.1.3, synced, and read back after a
# restart, then the same link and move through the designs page in a browser (agni issue 1727). It
# reads GitHub, so it is run by hand. cmd/agni/linkreaders_test.go runs the same steps
# against a fake GitHub.
exercise-linked-sources: agni ui samples-revisions
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/linked_sources.sh

# Checking a layout handed off as ODB++ against its schematic (agni issue 1250): the odb-verification
# example over the gateway's rev B layout, non-interactively. AGNI_EXAMPLE_DESIGN is cleared, since it
# would replace both the schematic and the layout with one personal board.
exercise-odb:
	cd examples/odb-verification && AGNI_EXAMPLE_DESIGN= $(GO) run . --non-interactive

# Mission #1353's exercise for Allegro (agni issue 1350): the allegro-board example over the BeagleBone
# AI from the samples corpus, non-interactively. AGNI_EXAMPLE_DESIGN is cleared, since it would
# replace the board with a personal design. The browser half opens the .brd in the viewer and clicks a
# pad (web/browser/native-board.spec.ts, agni issue 1383).
exercise-allegro: samples-oracle ui
	cd examples/allegro-board && AGNI_EXAMPLE_DESIGN= $(GO) run . --non-interactive
	cd web && HEADED=$(HEADED) pnpm exec vitest run -c vitest.browser.config.ts browser/native-board.spec.ts -t Allegro

# Mission #1353's exercise for Altium (agni issue 1349): the altium-board example over the foxBMS
# master board from the samples corpus, non-interactively. AGNI_EXAMPLE_DESIGN is cleared, since it
# would replace the board with a personal design. The browser half opens the .PcbDoc in the viewer and
# clicks a pad (web/browser/native-board.spec.ts, agni issue 1383).
exercise-altium: samples-oracle ui
	cd examples/altium-board && AGNI_EXAMPLE_DESIGN= $(GO) run . --non-interactive
	cd web && HEADED=$(HEADED) pnpm exec vitest run -c vitest.browser.config.ts browser/native-board.spec.ts -t Altium

# The format-fidelity mission's exercise (agni issues 1710 and 1714). It runs the KiCad and ODB++
# oracles and the Go halves of exercise-allegro, exercise-altium and exercise-odb, keeps going when one
# fails, and prints one row per format and corpus file. A format with no oracle gets a row saying so.
# BROWSER=1 adds the browser halves. It exits 1 while any row fails or does not read, and the
# royalblue54L-feather board does not read yet (agni issue 681).
exercise-formats: samples-oracle
	GO=$(GO) BROWSER=$(BROWSER) ./exercises/formats.sh

# The viewer page API mission's exercise (agni issues 1150, 1152, 1154): a parent page on a second
# origin frames the viewer and drives it over postMessage, through examples/embed-viewer/parent.html,
# and an agent on each MCP wire drives tabs on two designs under `serve --mcp --viewer-rooms`. It is
# web/browser/embed.spec.ts and viewerroom.spec.ts run on their own; both run in browser-test on
# every push. HEADED=1 shows them in a visible Chrome.
exercise-viewer-page: ui
	cd web && HEADED=$(HEADED) SLOWMO=$(SLOWMO) pnpm exec vitest run -c vitest.browser.config.ts browser/embed.spec.ts browser/viewerroom.spec.ts

# Mission #1176's exercise (agni issue 1900): two people, ada and bob, sign in to one `agni serve
# --mcp --viewer-rooms --auth tokens --local-accounts`, each with their own agent and their own tab on
# one design. It prints one row per check in the mission body and writes them to
# $(EXERCISE_OUT)/viewer-rooms.md. A step waiting on an open ticket reads "not available", and a step
# waiting only on closed tickets (hack/closed_tickets.sh) must pass. It runs in browser-test on every
# push, where the waits stand. HEADED=1 shows it in a visible Chrome.
#   make exercise-viewer-rooms
exercise-viewer-rooms: agni ui
	mkdir -p $(EXERCISE_OUT)
	cd web && CLOSED_TICKETS=$$(../hack/closed_tickets.sh browser/viewerrooms-people.spec.ts) HEADED=$(HEADED) SLOWMO=$(SLOWMO) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/viewerrooms-people.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/viewer-rooms.md 2>/dev/null; exit $$status

# The browser-review walk, mission #845's exercise (agni issue 1118): the gated spec
# web/browser/review-walk.spec.ts run on its own, printing one row per step and writing them as
# markdown for the mission log. The same walk runs in browser-test on every push. It runs HEADED by
# default, in a visible Chrome where you take the viewer's review tour yourself, each step dimming the
# page around what it needs while the walk checks the result, and the walk's own steps stop to explain
# what they check until you press Next. STEP_BY_STEP=0 has the walk take the tour itself, straight
# through, and HEADED=0 runs it headless, which never stops (an agent or a script logging the mission
# passes that). SLOWMO=<ms> paces each action (250 by default when headed).
# WALK_DESIGN picks the board: jetson (the default, Antmicro's baseboard in examples/jetson-project, copied
# in from the samples corpus) or gateway (the tutorial project's small synthetic board the gate walks).
#   make exercise-browser-review
#   make exercise-browser-review STEP_BY_STEP=0
#   make exercise-browser-review HEADED=0
#   make exercise-browser-review WALK_DESIGN=gateway
# The markup walk defaults to the cut, where this file defaults WALK_DESIGN to jetson. So it reads
# WALK_DESIGN only when the command line or the environment sets it, and decides here, before the
# ?= below. GNU Make 3.81, the one macOS ships, reports a ?= variable's origin as file even when the
# command line sets it (agni issue 2720).
MARKUP_DESIGN := $(if $(filter command line environment,$(origin WALK_DESIGN)),$(WALK_DESIGN),cut)
WALK_DESIGN ?= jetson
exercise-browser-review: HEADED ?= 1
exercise-browser-review: ui $(if $(filter jetson,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board)
	mkdir -p $(EXERCISE_OUT) && rm -f $(EXERCISE_OUT)/headed-trace.txt
	cd web && WALK_DESIGN=$(WALK_DESIGN) HEADED=$(HEADED) SLOWMO=$(SLOWMO) STEP_BY_STEP=$(STEP_BY_STEP) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/review-walk.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/browser-review.md 2>/dev/null; exit $$status

# The cross-probe mission's exercise (#1321, agni issue 1323): open a design's schematic and board as
# two linked views, click a part in one and find it in the other, and turn the board over. Each step names the
# tickets it waits on, so a step the viewer cannot do yet reads "not available" rather than failing,
# and the gate walks the same spec on examples/cross-probe-project's cut of Jetson. It writes the step
# table and a screenshot per step to $(EXERCISE_OUT), headed unless HEADED=0. WALK_DESIGN=jetson (the
# default) walks the whole board, and WALK_DESIGN=cut the gate's cut. It asks GitHub which tickets the
# steps wait on are closed (hack/closed_tickets.sh), and a step waiting only on closed ones must pass.
#   make exercise-cross-probe
#   make exercise-cross-probe HEADED=0
#   make exercise-cross-probe WALK_DESIGN=cut
exercise-cross-probe: HEADED ?= 1
exercise-cross-probe: ui wasm $(if $(filter jetson clay,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board)
	mkdir -p $(EXERCISE_OUT)
	cd web && CLOSED_TICKETS=$$(../hack/closed_tickets.sh browser/cross-probe-walk.spec.ts) WALK_DESIGN=$(WALK_DESIGN) HEADED=$(HEADED) SLOWMO=$(SLOWMO) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/cross-probe-walk.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/cross-probe.md 2>/dev/null; exit $$status

# Mission #1611's exercise (agni issue 1612). It marks a part, a pin, two nets and a connector with
# notes, acknowledges two findings, one for the team and one for the reader alone, then reopens the
# design at its next revision. There it reads what became of each mark and acknowledgement, clicks
# each mark, resolves two and opens one by its link (web/browser/markup-walk.spec.ts). Each step names
# the tickets it waits on, and a step waiting only on closed ones must pass (hack/closed_tickets.sh).
# WALK_DESIGN=cut (the default) walks the cut of Jetson and its next revision,
# examples/cross-probe-project/boards/jetson-cut-r2, and the gate walks the same. WALK_DESIGN=jetson
# walks the whole board and its rev B. It writes the step table and a screenshot per step to
# $(EXERCISE_OUT), headed unless HEADED=0.
#   make exercise-markup
#   make exercise-markup WALK_DESIGN=jetson HEADED=0
# MARKUP_DESIGN, set beside the review walk's WALK_DESIGN above, picks the board.
exercise-markup: HEADED ?= 1
# The suite's server mounts tools/samples (web/browser/serve.ts), so the cut needs them too.
exercise-markup: ui wasm samples-oracle
	$(if $(filter jetson,$(MARKUP_DESIGN)),$(MAKE) -C examples/jetson-project board rev-b)
	mkdir -p $(EXERCISE_OUT)
	cd web && CLOSED_TICKETS=$$(../hack/closed_tickets.sh browser/markup-walk.spec.ts) WALK_DESIGN=$(MARKUP_DESIGN) HEADED=$(HEADED) SLOWMO=$(SLOWMO) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/markup-walk.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/markup.md 2>/dev/null; exit $$status

# Mission #1625's exercise (agni issue 1628): start one agni serve with a state directory, as a shared
# server runs, and run each language's client example against it (clients/examples/<language>/run).
# Each prints a line summing up its answers, and each line must match the CLI's answers on the Jetson
# cut. A language whose example does not exist yet waits on its ticket. It writes the step table to
# $(EXERCISE_OUT)/clients.md. Not in the gate.
#   make exercise-clients
exercise-clients: agni
	$(GO) run ./tools/clientexercise -agni bin/agni -out $(EXERCISE_OUT)

# Mission #1337's exercise (agni issue 1338): the walk mission's five steps on the cut of Jetson, or
# on the whole board with WALK_DESIGN=jetson, each as an engine row that passes today and a viewer row
# that waits on its ticket. It prints the step table for the mission log.
exercise-walk: HEADED ?= 1
exercise-walk: ui $(if $(filter jetson,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board)
	mkdir -p $(EXERCISE_OUT)
	cd web && CLOSED_TICKETS=$$(../hack/closed_tickets.sh browser/walk-mission.spec.ts) WALK_DESIGN=$(WALK_DESIGN) HEADED=$(HEADED) SLOWMO=$(SLOWMO) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/walk-mission.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/walk.md 2>/dev/null; exit $$status

# Mission #1329's exercise (agni issue 1330). It opens Jetson's board and its densest schematic sheet
# in SVG and then in WebGL, times each sheet's first draw and the frames of a fixed pan and zoom, and
# compares a click on a footprint, a pad, a track, a pin and a bus, a Shift-drag box, a finding's
# highlight and a trace's. Steps WebGL cannot do yet name their tickets. It prints the table and
# writes it to $(EXERCISE_OUT)/webgl.md. Run it headed (the default) on an idle machine, since headless
# Chrome draws WebGL in software, and the table states the load average it ran under. SLOWMO is fixed
# at 0, because a pause before each input would be measured as a slow frame. WALK_DESIGN=cut walks the
# gate's cut of Jetson. VIDEO=<dir> records the walk as webgl-walk-<design>.webm there, for a demo, and
# then judges no timing.
#   make exercise-webgl
#   make exercise-webgl VIDEO=/tmp/agni-demo
exercise-webgl: HEADED ?= 1
exercise-webgl: ui $(if $(filter jetson,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board rev-b)
	mkdir -p $(EXERCISE_OUT)
	cd web && CLOSED_TICKETS=$$(../hack/closed_tickets.sh browser/webgl-walk.spec.ts) WALK_DESIGN=$(WALK_DESIGN) HEADED=$(HEADED) SLOWMO=0 VIDEO=$(VIDEO) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/webgl-walk.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/webgl.md 2>/dev/null; exit $$status

# Mission #1499's exercise (agni issue 1500). It times Jetson's board from navigation to its first
# WebGL draw six ways: a first open that ingests the design into an empty answers store, which builds
# its parts and is reported but not judged (agni issue 2509); then against a fresh server over that
# store cold, reloaded, and from a fresh browser on the warm server; then in the browser engine cold
# and reloaded. Each row is the median of RUNS opens, judged
# against 1.5 s cold and 0.5 s reloaded, and names the requests that held the page longest. It prints
# the table and writes it to $(EXERCISE_OUT)/board-open.md, with every open's timing lines beside it.
# Run it headed (the default) on an idle machine, since headless Chrome draws WebGL in software.
# WALK_DESIGN=cut opens the gate's cut, which is not judged.
#   make exercise-board-open
#   make exercise-board-open RUNS=5
exercise-board-open: HEADED ?= 1
exercise-board-open: RUNS ?= 3
exercise-board-open: WALK_DESIGN ?= jetson
exercise-board-open: ui wasm agni $(if $(filter jetson,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board)
	mkdir -p $(EXERCISE_OUT)
	cd web && WALK_DESIGN=$(WALK_DESIGN) RUNS=$(RUNS) HEADED=$(HEADED) SLOWMO=0 WAIT_IDLE=$(WAIT_IDLE) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/board-open.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/board-open.md 2>/dev/null; exit $$status

# Mission #1499's slow-link exercise (agni issue 2159). tools/pourboard writes a synthetic ten-layer
# board with six full inner planes, and the spec opens it on the server engine over 10 Mbit/s, on a
# cold server and then from a new browser. It passes when the board draws well before its inner
# layers arrive, and the second open takes fewer bytes, from the server's brotli copies. It prints the
# table and writes it to $(EXERCISE_OUT)/board-slowlink.md.
#   make exercise-board-slowlink
exercise-board-slowlink: HEADED ?= 1
exercise-board-slowlink: ui agni
	mkdir -p $(EXERCISE_OUT)/pourboard
	$(GO) run ./tools/pourboard -o $(EXERCISE_OUT)/pourboard/pourboard.xml
	cd web && POURBOARD_DIR=$(abspath $(EXERCISE_OUT))/pourboard HEADED=$(HEADED) SLOWMO=0 EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/board-slowlink.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/board-slowlink.md 2>/dev/null; exit $$status

# The viewer improvements mission's exercise (#2191, agni issue 2190). It reviews the Jetson cut
# beside its schematic, then the ten-layer pour board tools/pourboard writes, with meandered tracks
# and a part in every cell (about 250k primitives) and a copper-free keepout at its centre, on two
# servers run with --diagnostics. A third server holds a smaller pour board whose planes' outer rings
# have 112k points inside a 452-segment outline, the shape of a team's board in agni issue 2289, for
# Measure alone. Its memory is not judged. Last, a fourth server that nothing else has read runs a
# check on the Jetson cut, and the step after fails if that server then holds a whole drawing (agni
# issue 2342). Each step waits on its ticket until GitHub reports it closed (hack/closed_tickets.sh).
# JUDGE=1 judges the timed steps and each server's peak memory against
# web/browser/viewer-review-baseline.json. The pour board's memory is the median over the walk's server
# and two fresh ones that open the board as the walk does (agni issue 2346). It prints the table and writes it to
# $(EXERCISE_OUT)/viewer-review.md, with the memory it read in viewer-review-memory.json.
#   make exercise-viewer-review
exercise-viewer-review: HEADED ?= 1
exercise-viewer-review: ui agni
	mkdir -p $(EXERCISE_OUT)/pourboard
	$(GO) run ./tools/pourboard -meander 16 -parts -keepout 4 -o $(EXERCISE_OUT)/pourboard/pourboard.xml
	mkdir -p $(EXERCISE_OUT)/detailboard
	$(GO) run ./tools/pourboard -cols 24 -rows 20 -meander 4 -ring-points 28000 -outline-points 113 -o $(EXERCISE_OUT)/detailboard/pourboard.xml
	cd web && CLOSED_TICKETS=$$(../hack/closed_tickets.sh browser/viewer-review.spec.ts) JUDGE=1 POURBOARD_DIR=$(abspath $(EXERCISE_OUT))/pourboard DETAILBOARD_DIR=$(abspath $(EXERCISE_OUT))/detailboard HEADED=$(HEADED) SLOWMO=0 EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/viewer-review.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/viewer-review.md 2>/dev/null; exit $$status

# The board analysis mission's exercise (#2032, agni issue 2034). On Jetson's board it times the open
# as exercise-board-open does, with the browser engine's start and the server's first read split
# (agni issue 2040), then finds a part, a net and a pattern in the find box (agni issue 2035), and
# lists the measure steps that wait on their tickets. It prints the table and writes it to
# $(EXERCISE_OUT)/board-analysis.md. Run it headed (the default) on an idle machine.
# A timed step run over load 6 reads "not judged" rather than pass or fail (agni issue 2053), and
# WAIT_IDLE=1 waits for the load to fall before each run.
# ANSWERS_STORE=file:///tmp/agni-answers starts each server with --answers-store there, so a cold
# open restores the board answers an earlier server stored (agni issue 2045).
#   make exercise-board-analysis
#   make exercise-board-analysis RUNS=5 WAIT_IDLE=1
#   make exercise-board-analysis ANSWERS_STORE=file:///tmp/agni-answers
exercise-board-analysis: HEADED ?= 1
exercise-board-analysis: RUNS ?= 3
exercise-board-analysis: WALK_DESIGN ?= jetson
exercise-board-analysis: ui wasm agni $(if $(filter jetson,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board)
	mkdir -p $(EXERCISE_OUT)
	cd web && WALK_DESIGN=$(WALK_DESIGN) RUNS=$(RUNS) HEADED=$(HEADED) SLOWMO=0 WAIT_IDLE=$(WAIT_IDLE) ANSWERS_STORE=$(ANSWERS_STORE) EXERCISE_OUT=$(EXERCISE_OUT) pnpm exec vitest run -c vitest.browser.config.ts browser/board-analysis.spec.ts; \
		status=$$?; cat $(EXERCISE_OUT)/board-analysis.md 2>/dev/null; exit $$status

# The ask-over-MCP mission's exercise (#909, agni issue 1121): the mission's five questions asked of
# one design through an MCP client, as the calls a model would make, over `agni serve --mcp` on a free
# port. Each reply must state its question, carry links that open in the viewer, hold the rows the CLI
# answers to the same request, and contain what examples/ask-over-mcp/exercise/<design>.yaml pins. It
# prints one row per call and writes them as markdown to $(EXERCISE_OUT)/mcp-ask.md for the mission
# log. It asks twice, on the stateless wire and then on the session wire (mcp-ask-session.md), since
# the server accepts both and a host speaks whichever it prefers (agni issue 1172). WALK_DESIGN picks
# the board as exercise-browser-review does: jetson (the default) or gateway.
#   make exercise-mcp-ask
#   make exercise-mcp-ask WALK_DESIGN=gateway
exercise-mcp-ask: agni ui $(if $(filter jetson,$(WALK_DESIGN)),samples-oracle)
	$(if $(filter jetson,$(WALK_DESIGN)),$(MAKE) -C examples/jetson-project board rev-b)
	mkdir -p $(EXERCISE_OUT)
	cd examples/ask-over-mcp && AGNI_BIN=$(CURDIR)/bin/agni $(GO) run . exercise --wire stateless --out $(EXERCISE_OUT)/mcp-ask.md exercise/$(WALK_DESIGN).yaml
	cd examples/ask-over-mcp && AGNI_BIN=$(CURDIR)/bin/agni $(GO) run . exercise --wire session --out $(EXERCISE_OUT)/mcp-ask-session.md exercise/$(WALK_DESIGN).yaml

# Mission #2276's exercise (agni issue 2270): an MCP client registers with `agni serve --mcp --auth
# tokens`, signs a person in through agni and an OIDC issuer standing in for Entra, and calls the tools
# with the token. It is TestExerciseMCPOAuth, which the gate runs too, since the fake issuer needs a
# test. It prints one row per step and writes $(EXERCISE_OUT)/mcp-oauth.md.
#   make -C exercises mcp-oauth
exercise-mcp-oauth:
	EXERCISE_OUT=$(EXERCISE_OUT) $(GO) test ./cmd/agni -run '^TestExerciseMCPOAuth$$' -count=1 -v

# The pin-map sign-off mission's exercise (#1194, agni issue 667): a design's IO map laid out one row
# per declared pin, beside the net the netlist puts there and the functions the part's datasheet lists
# for the pin, as the pin_map table and the HTML report's "Pins on" sections. PIN_DESIGN names any
# design whose design.yaml declares an io_map; the default is the repo's fixture, where PTB5 fails
# because the map puts SDA on the pin that offers SCL.
PIN_DESIGN ?= cmd/agni/testdata/pin-functions
exercise-pin-functions: agni
	mkdir -p $(EXERCISE_OUT)
	bin/agni check --format html -o $(EXERCISE_OUT)/pin-functions.html $(PIN_DESIGN)
	bin/agni check --verdicts --format csv --table pin_map $(PIN_DESIGN)

# Mission #1708's exercise (agni issue 1712). It runs check --verdicts on Glasgow revC3 and Jetson's
# baseboard and holds each verdict to the hand-audited file in cmd/agni/testdata/verdict-audit. It
# prints one row per rule and every audited verdict agni disagrees with, and it fails while any
# remain. The gate runs the same test as a ratchet, where each disagreement must name its bug. It
# also holds the rules that mirror a KiCad check to kicad-cli's own answer (agni issue 1932).
exercise-checks: samples-oracle
	AGNI_EXERCISE_CHECKS=1 $(GO) test -v ./cmd/agni -run '^TestVerdictAudit(AgainstKiCad)?$$' -count=1

# Mission #1709's exercise (agni issue 1713): examples/rule-authoring's three Datalog rules, each
# compiled and run with agni check, against examples/rule-authoring/expected.tsv. A rule the language
# cannot say yet prints the issue that blocks it.
exercise-rules:
	AGNI_EXERCISE_RULES=1 $(GO) test -v ./cmd/agni -run '^TestExerciseRules$$' -count=1

# Mission #1264's exercise, steps 1 to 3, over the MNT Reform motherboard 3.0 from the oracle corpus
# (agni issue 1266): the effective vocabulary with each pattern's source, why LPC_VCC is a rail, and
# what a rail pattern for USBH_3V3 would change. Step 4 is the viewer's Lexicon panel (#1267).
NAMING_DESIGN ?= tools/samples/boards/mnt-reform-motherboard30
exercise-naming: agni ui samples-oracle
	mkdir -p $(EXERCISE_OUT)
	bin/agni lexicon $(NAMING_DESIGN) -o $(EXERCISE_OUT)/naming-1-lexicon.txt
	bin/agni lexicon $(NAMING_DESIGN) --net LPC_VCC | tee $(EXERCISE_OUT)/naming-2-net.txt
	grep -q "rail (convention): the name's token VCC is a supply word" $(EXERCISE_OUT)/naming-2-net.txt
	bin/agni lexicon $(NAMING_DESIGN) --try exercises/naming-usbh.yaml | tee $(EXERCISE_OUT)/naming-3-try.txt
	grep -q "USBH_3V3" $(EXERCISE_OUT)/naming-3-try.txt
	cd web && HEADED=0 pnpm exec vitest run -c vitest.browser.config.ts browser/lexicon-walk.spec.ts

# The public demo walk, mission #851's exercise (agni issue 878): builds the static demo, serves it
# under DEMO_BASE, and walks it in Chromium, printing one row per step and writing them as markdown
# for the mission log. A step with nothing to run against yet prints "not available" with its ticket,
# and the run fails only on a step that exists. DEMO_URL walks a deployed demo instead of building one.
# Not in the gate: Jetson alone takes minutes. EXERCISE_FLAGS passes --only <mount,...> or --control.
#   make exercise-public-demo
#   make exercise-public-demo DEMO_URL=https://panyam.github.io/agni/demo/
exercise-public-demo: $(if $(DEMO_URL),,demo-site)
	cd web && node browser/exercise.mjs $(if $(DEMO_URL),--url $(DEMO_URL),--site $(DEMO_OUT) --prefix $(DEMO_BASE)) --out $(EXERCISE_OUT)/public-demo.md $(EXERCISE_FLAGS)

# The properties mission's exercise (mission #2409, agni issue 2410): seven steps over
# examples/properties-project, one synthetic board in three revisions. Rev 2 renames PMIC_IO_1V8 to
# BLAH_3V0 at 3.0 V, and rev 2b keeps the name on a 3.0 V regulator. It runs the checkout's bin/agni
# and prints a step table, also written to $(EXERCISE_OUT)/properties/properties.md. A fixture sanity
# row comes first. A step whose ticket is open prints WAIT #N, and fails once GitHub reports #N
# closed. It takes EXERCISE_OUT and needs no network beyond gh.
exercise-properties: agni
	AGNI=$(CURDIR)/bin/agni EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/properties.sh

# The datasheets mission's exercise (mission #1711, agni issue 2524): RP Micro's RP2040 (agni-samples'
# boards/rp-micro) from a check blocked on its datasheet to a judged one. It builds a corpus under
# $(EXERCISE_OUT)/datasheets whose index.yaml lists the RP2040 datasheet remote/datasheets.pin fetches,
# decomposes its pages 590-592 with pdf2doc --pages, and runs agnids over it with agni serve reading
# it by --datasheets. Steps: blocked naming the datasheet, a cited candidate, the confirmation (WAIT
# #261 for the workbench; the exercise publishes through the same rpcs), then the check judging U1.
# It needs make samples-oracle and docling (make setup), and takes EXERCISE_OUT, EXERCISE_PORT,
# EXERCISE_DS_PORT, and KEEP=1 to leave both servers running at the end.
exercise-datasheets: agni agnids
	AGNI=$(CURDIR)/bin/agni AGNIDS=$(CURDIR)/bin/agnids PDF2DOC_PY=$(PDF2DOC_PY) EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/datasheets.sh

# Keeping a datasheet as per-page parts (mission #1711, agni issue 2577). agnids datasheets create
# makes a datasheet from a synthetic 45-page PDF on an agnids serve over a store, uploads and an
# answers store under $(EXERCISE_OUT)/datasheets-push. Steps: a push before the create is refused, the
# create prints the datasheet's URL, two pushes of pages 1-20 and 30-45 run at once and both land with
# 21-29 a gap, a push of 21-29 fills it, a push of every page sends nothing, a page reads back by name and by hash, and every page is still
# served once the PDF's blob is removed. It needs no network and no docling. It takes EXERCISE_OUT,
# EXERCISE_DS_PORT, and PDF2DOC to run the real pdf2doc.
exercise-datasheets-push: agnids
	AGNIDS=$(CURDIR)/bin/agnids EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/datasheets_push.sh

# The datasheet work list across stored boards (mission #1711, agni issue 2578). Antmicro's Jetson
# rev 1.1.0 and rev 1.1.3 pushed as one series to agni serve over a store, an answers store and a
# corpus folder under $(EXERCISE_OUT)/datasheet-work. Steps: ListDatasheetWork lists rev 1.1.3's
# SIC437AED-T1-GE3 and not rev 1.1.0's SIC431AED-T1-GE3, all_revisions lists both, and a spec
# published for SIC437AED-T1-GE3 takes it off the list. EXERCISE_WORK_PORT sets the port.
exercise-datasheet-work: agni agnids samples-oracle samples-revisions
	AGNI=$(CURDIR)/bin/agni AGNIDS=$(CURDIR)/bin/agnids EXERCISE_OUT=$(EXERCISE_OUT) ./exercises/datasheet_work.sh
