# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-09, at `8ba4d92a`.

## At a glance

**Mission #2275 (set up a customer on their own Azure from one `azure:` section) is active since
2026-12-09**, with 6 tickets. Its exercise, `make exercise-azure` (#2266), runs on kind with Azurite,
Postgres and a fake Entra issuer, and does not exist yet. #2266 and #2267 (the `azure:` section) are
next.

**Mission #2276 (an MCP client signs in to agni through Entra) is active since 2026-12-09.** Draft PR
2288 (`mcp/oauth-2276`) takes all four tickets, #2270 to #2273. `make -C exercises mcp-oauth` is its
exercise, and step 1 passes: `/mcp` refuses with a challenge naming its RFC 9728 metadata. Next is
agni as the authorization server through oneauth: DCR, `/authorize` through agni's own sign-in, HS256
JWTs of 15 minutes from a key derived from `--diagnostics-key-file`, 30-day rotating refresh tokens,
and a store-backed blacklist, since oneauth's is in memory. The JWT carries the person's sign-in
claims as `agni_claims`, so `--grant` patterns on groups still match. Then `--mcp-auth none`, which
acts as the caller `mcp:open` and needs `--trusted-network` off localhost. Only #2275's Azure sandbox
check (step 6) waits on #2275.

**The exercises live in `exercises/`** (PR 2286). `make -C exercises <name>` runs
`make exercise-<name>`, and `make exercises-check` fails a new rule in the root Makefile. The image
workflow's `exercise-multi-replica` fails on main since PR 2264: `agni trial --profile` read the live
heap while the compression stage still held an encoder. PR 2285 fixes it, so a PR touching that
workflow's paths fails the check until 2285 merges. #2287: `make serve`'s `STORE` is `file`, since
the design-store exercise's `STORE ?= file` comes first.

**Mission #2191 (inspect a board quickly, with no more server memory) is active since 2026-12-07**.
32 of its 40 queued tickets are closed. PR 2291 closed #2251: each board text carries its kind, and the layer popup's Text section sets designators, values, notes and board text On, Off or Smart (`web/src/boardtext.ts`), kept per reader. Smart keeps no two labels overlapping and shows values and notes near the cursor. #2294 (P1) holds three exercise rows after PR 2290: the detail board never prepares in 120 s, the pour board peaks about 100 MB higher, and the keepout spiral. PR 2290 closed #2289: Measure's readout measured a plane's distance to the board edge, and the two-point gap, against every segment on every move or redraw, seconds on a team's 114k-point plane. Both now go through a segment index (`SegIndex` in `web/src/measurefeatures.ts`) and are kept per feature or pair. PR 2280 closed #2263: a board view opening in WebGL kept its saved layers only for the render, so headed the exercise's flip, mask and Stack rows failed, and its pop out step now draws the view in SVG before it picks. PR 2285 closed #2258: parts and cached answers compress on one goapplib `compress.Stage` (`--compress-workers`) over a 256 KiB window, so the headed pour board peaks at 525 to 561 MB against the 550 MB baseline (616 to 716 before), and `agni trial --profile` reads its live heap once the stage holds no encoder. PR 2282 closed #2181: where no copper lies near the cursor, Measure's snap fell back to the canvas pick, which walked every plane triangle under nine probes, 300 ms a move on the pour board's new keepout. The memory rows judge only headed. #2265 (P2) still asks whether an ingest process should write the copies apart from serving ones. PRs 2232 and 2235 closed #2179. Each layer row's swatch is a
colour picker, kept per reader in localStorage (`agni.boardLayers.colours`). A theme button cycles
light, dark and the system's through tsappkit's `ThemeManager`, every page colour is a variable in
`BasePage.html`, and the browser draws DefaultStyle sheets as DarkStyle by
`core/render/testdata/darkpalette.json`. The dark panel values are a first pass, and the Files page's
blue buttons read dim. Shared per-design colours would be a sidecar the store keeps, noted on #2180. PR 2244
closed #2175 on goapplib v0.8.9: any panel but the canvas pops out into its own window, and
`make exercise-viewer-review`'s `pop out` step passes. A style the viewer rewrites comes from
`liveStyle()` (`web/src/popouts.ts`). PR 2252 closed #2243: L, M and N work over a popped-out board, through
tsappkit 0.8.13's `KeyboardShortcutManager.listenTo`. PR 2260 closed #2257: a fresh page opens on the Sheet and the Query strip,
Agreement, Diff and Changes rest in a Compare drawer, and a comparison moves Diff and Changes into the grid
until it closes (`LAYOUT_KEY` is `agni-dock-v6`).
PR 2224 closed #2173: Properties gives a part's footprint size over its pads and courtyard, its
imperial code, height and side. PR 2225 closed #2178 and #2184: L opens the board's layers beside the
pointer, Enter shows one alone and the arrows walk them, and a flip carries each row's state to its
partner on the other side. The page's keys go through tsappkit 0.8.7's `KeyboardShortcutManager`, ?
lists them, and the Layers, Measure and Nets buttons left the bars. PR 2229 closed #2227: a query
that reaches the board through a Go predicate gets the board (`query.Calls`), and
`component.footprint_size` is now `board.footprint_size`. PR 2230 closed #2226: KiCad pads' mask and
paste openings draw on the F/B.Mask and F/B.Paste rows, held to KiCad's Gerber export by
`hack/kicad_mask_oracle.sh`. PR 2254 closed #2231: ODB++ and IPC-2581 boards draw their mask and paste
windows, and a via the mask leaves open lists `Via.mask_layers`, each read held to kicad-cli's plot of the
same board. #2255 (P3) holds native Altium and Allegro. Browser specs press
board keys through `pressOver` in `web/browser/picks.ts`, which waits a frame for Chrome's pointer
move. PR 2210 closed #2176 and #2177. Measure gives the
copper gap and the angle, Tab picks among overlapping features, and Properties gives each pair of up
to six selected parts' centre, copper and courtyard gaps. `board.part_distance` gives the same to a
query, and `internal/geomath/testdata/featuregap.json` holds the Go and TypeScript gap code
together. PR 2215 closed #2213: a board view follows an area by its parts, and the KiCad reader closes a poly drawn unfilled, so Jetson's 294 polygon courtyards draw and measure their last edge. PR 2201 closed #2183: a board view asks before switching a board of more than 150k primitives to SVG. PR 2209 closed #2185: a board opens with the side in view and fetches each other layer when shown, a selection shows its side, and `?layers=all`, the layer list's checkbox or `agni serve --board-layers all` restore every layer. A WebGL board's Properties now counts only its fetched chunks, noted on #2196. `make exercise-viewer-review`
walks a step per ticket on Jetson's cut, on `tools/pourboard -meander 16 -parts -keepout 4`, and on a
third server's board with 112k-point plane rings (`-ring-points`, `-outline-points`), and judges the first two
servers' peaks against `web/browser/viewer-review-baseline.json`. It last ran headless on main at
PR 2224's merge on 2026-12-08, with "part size" ok; PR 2225's branch passed "walk the layers" and
"silk follows the flip". PR 2290's branch passed every row headless on 2026-12-09. PR 2208 closed #2195 and #2198. A model reads
the board the cache keeps, so a board is held once, and `agni serve` sets the Go collector's limit
from the pod's. The pour board's server peak fell from 941 to 694 MB, and the baseline moved with
it. `trial --profile` lists what the cache holds by kind, the board three ways, and each layer and
sheet. PR 2214 closed #2207. Every request that only reads a board takes the
kept one through `readOnlyBoard`, so Measure's features read copies nothing, and the pour board's
peak fell again to 577 MB. goapplib v0.8.5's `immutable.Cache.Held` gives the profile a
`compressed answers` line. Epic #2196 serves a board from parts written at ingest, and blocks #2191.
PRs 2239, 2245 and 2248 closed #2236 and #2237: a board's parts sit on disk beside `--answers-store`
or in a temp folder, and `/parts/` serves them with a token per part. PR 2256 closed #2240 and #2246:
producers (`service/partset.go`) make the board's layers, a chunk at a time, and each schematic sheet
into parts; a write to `--store` prepares them and records a `PartsManifest`; `GetParts` takes a kind;
`wait_prepared` and `--prepare-wait` let `agni designs push` wait; a sweep removes parts no manifest
names; `--parts` replaces `--board-parts`. `architecture/parts.md` has it. The pour board's peak with
parts on fell from 666 to 602 MB. `agni trial --profile` there shows 130 to 166 MiB live, with a
551 MiB peak and no limit, and 400 MiB under `GOMEMLIMIT=400MiB`, so most of an unlimited peak is
the collector's headroom. The retained part is the parsed board (68 MiB), #2247's "drop a producer's
source". #2259 holds PR 2256's follow-ups, and #2253 reads EDIF a page at a time.
PR 2249 closed #2187. A clean build at a release tag reports the tag, so `make install` at a tag downloads that release's viewer.

**Missions #1499 (board open) and #1708 (trust every verdict) closed on 2026-12-08.** #1499's
slow-link exercise last passed at `632b4dfb`. #1708's `make exercise-checks` passed at `6ef8482c`, and
Jetson's six `fet-vgs-gate-rail` verdicts closed with it unaudited. #1708's Later lines went to #1709,
#1711 and #1806.

**Mission #2032 closed on 2026-12-02**, finding anything on a board by typing and measuring it as
fast as the board's own tool. Its exercise, `make exercise-board-analysis WAIT_IDLE=1`, passed every
step headed at `737224d2`. Medians were 699 ms for a server cold open, 713 ms for a wasm cold open
and 403 ms for a wasm reload, against 1.5 s and 0.5 s. Time it headed: a headless run draws WebGL in
software and reads the open steps three to four times slower (#2053). A slow wasm cold open in that
exercise is worth checking against its `agni seed` line first, since a refused seed (`put: 0`) is
silent and makes the browser parse the board itself. #2066 moved to #1710, with its findings at the
top: an ODB++ Jetson open reads its board in 768 ms and packs it in 230 ms, and nothing tracks the
read yet. Mission #1710 (open any format) is active since 2026-12-02, at 33 of 36, with #1355 next. PR 2172 closed #1389: schematic text draws its capitals at the source's glyph height, as tall as kicad-cli's, and KiCad sheets draw kicad-cli's frame while OrCAD and Capture-written EDIF keep OrCAD's. #2171 (waiting) holds the EDIF field angle. Its exercise, `make exercise-formats`, passed every row with an oracle at `406da1b8` on 2026-12-04. Mission #2124 (serve from several replicas, size the pods from a report) is active too. PR 2127 did #2123's first half: `agni trial --profile` measures what serving a design costs, `guide/sizing-a-server/` reads the report, and `make exercise-multi-replica` passes its profile step while its replica steps wait on #1827. PR 2144 closed #2123 with `agni serve --diagnostics`, whose design ids are an HMAC keyed by a Secret so lines join across replicas. Its exercise step agreed with the profile within 6% on 2026-12-06. #2145 (P3) holds exporting the same numbers over OpenTelemetry. PR 2128 closed #2122 and #2091: a listing hashes a file once until its size or time moves, and `agni serve --warm-seeds=false` (the chart's default) builds a seed only when a `wasm` page asks. PR 2134 did part of #2129: a seed borrows the board the server parsed, so Jetson's one-viewer peak with warming on fell from 451 to 322 MiB, 1.32 times the warming-off run against #2129's 1.25. PR 2153 stopped the seed building a check model, so that peak is 333 MiB, 1.37 times the warming-off run. #2129 stays open, and packing is most of what is left (about 60 MiB). PRs 2133, 2135 and 2137 closed #2130, #2132 and #2131, with goutils v0.1.17 (memfs files lend their bytes): KiCad net names reuse one replacer, a parse tokenizes bytes its reader lends rather than copying them, and a hierarchy read parses each sheet once. A browser serve lane's Jetson open fell from 451 to 303 MB under `make wasm-layers`, and the seed build stopped copying the board. A server's peak from disk did not move, since a stream has the one copy. PR 2146 closed #2136: the KiCad design read keeps its net solve in a fidelity fragment, and the cached geometry read takes it, so Jetson's geometry step allocates 113 MB rather than 176. The under-100 MB target moved to #2122, where the parse is the largest share. #2138 is next on memory: the check run now sets a page's peak at 750 MB, from the fact tier built whole, jaala's per-call builtin args and `nothing_to_protect`'s reach. The public demo walk passed 89 steps on 2026-12-05 against the deployed demo at `f5b225e5`, after PR 2143 taught it the Checks drawer. Its 2 failures are #2142: a dropped tutorial board's `extends` names a project outside the drop, and the viewer then never loads. PR 2147 did #1827's first part: `agni login` sign-ins live in `--store`, replicas sharing a store poll and renew Graph subscriptions once through leases in it, and the chart takes `replicas` (above 1 it needs a postgres or Datastore store and a bucket, makes no claim, and rolls). PRs 2150 and 2156 closed #1827. A server issues each design a routing key that the viewer and `agni --remote` send as `X-Agni-Design`, and the chart's ingress hashes on it. `--cold-opens` limits uncached reads. `make exercise-multi-replica` now passes every step on kind at `d0ce2274`, with three replicas over Postgres and a SeaweedFS bucket, and CI's images job runs it on glasgow and reform. Running it fixed three replica bugs: a replica builds a view folder it lacks, the background prepare drops what it prepared, and uploads keep no memory copy when a store holds them. `agni trial --profile --viewers N` adds a restored run, which step 6 compares restored designs with. PR 2157 closed #2155: with a byte budget the design cache keeps by bytes alone, and with none it keeps 75 reads; a prepare keeps a design an open raced; and a replica numbers another replica's snapshot by its stored design, so the exercise passes on the chart's defaults and fails any line no routing key numbers. #2151 (P3) has the other clients send the header, and PR 2241 closed #2152: `--cold-opens` reads through gocurrent v0.1.5's `KeyGate`, and the page routing key's move went to #2168 with the transport choice. PR 2121 closed #1208: a wire on an EDIF drawing whose name two nets share takes the id of the net its pins join, so one of them lights and badges alone. #2120 (waiting) holds stamping those ids once at the cached read. PR 2119 closed #2114: the packed board rounds roundrect and oval pads (Glasgow's packed bytes grew 17%), and a pushed or linked design keeps its BOM and reads it under its project's pack with no `--pack`. #2118 (waiting) holds #2114's four items that wait on a board, an export or a team. PR 2117 closed #1107: an EDIF design with a `.kicad_pcb` companion reads that board's `.kicad_pro`, so its copper checks hold to the board's declared minimums and its nets take the project's net classes. PR 2116 closed #1225: `render --highlight` refuses a subject no sheet draws and suggests the nearest names. PR 2113 closed #2109, #2111 and #2112: `make exercise-formats` passes every row with an oracle at `64f1774c`, xschem against xschem 3.4.4 in the trixie `agni-native` image, and the remaining gaps are kicad-cli's ODB++ exporter's or wait on #2103. That meets #1710's done-when, so closing it and picking the next mission (#1611 marks or #1711 datasheets) is the user's call. PR 2110 closed #134: the gEDA and xschem readers expand sub-sheets, naming parts and nets as lepton-netlist does, and pinned three Java POM and module files only an empty Gradle cache resolves. PR 2107 closed #373: agni reads a design's bill of materials and reconciles it with the netlist. PR 2115 closed #2093, #2105 and #2106: a BOM reads from `.xlsx` and a stored design keeps it, KiCad's roundrect ratio and Altium's fills are read, and Allegro's silkscreen logo fills less its holes. PR 2104 closed
#2099: `CLAYR6.EDF` holds only the top page of an older revision, so EDIF's exercise row says no
oracle. #2103 (waiting) holds finding an EDIF pair from one save. A public search on 2026-12-08 found
none (results on the issue), and the user may have an `.edn`/`.eds` pair for it. A sanitized `agni edif inspect` pair report was proposed there, not filed. PR 2097 closed #1328: a
KiCad bus's segment ends draw round in SVG and WebGL, so a bend and an entry meet joined. PR 2096
closed #681: a KiCad 9.0 board's teardrops are one `(` short, and the board parse reads them as
KiCad does. PR 2100 closed #2098: `make exercise-formats` passed at `1a265e00` with compared rows
for EDIF and OrCAD (Clay R6 against `pstxnet.dat`), IPC-2581 (parasdr against its board) and gEDA
(a repo fixture against Lepton). xschem still has no corpus file and no corpus file, and its exercise row compares a repo fixture with xschem's own netlist.
Mission #2033 (onboarding) closed with PR 2073, and PR 2077 closed its follow-ups #2071 and #2076.
An import now brings its project as a pack, a push marks an imported design, and the chart and
bundle run connect-only. PR 2069 closed #2031, so a `postgres://` store signs in with an Entra ID
token (`?azure_auth=entra`). panyam/goapplib#267 (waiting) and #268 (P3) hold the goapplib side: a
migration test, a server-scope GitHub user connection, and a fakegithub browser sign-in.

**The designs page moved on off-mission on 2026-12-08** (#1691 is closed). PR 2211 closed #2202,
#2203 and #2204: New makes an empty design, and `ImportDesignFiles` asks only for files a design
reads. PR 2216 closed #2205 and #2206, so a `.kicad_pcb` uploads alone or with its `.kicad_pro`, and
`UpdateArtifactRequest.expect_type` refuses files of another type. PR 2220 closed #2218: a design
holds one netlist, one schematic and one board, and its page shows a slot for each that adds or
replaces in place. PR 2223 closed #2219: the viewer's Sheets drawer shows the same slots for a stored design, and a pick reopens the viewer on the new version. Redrawing in place waits on #2162 item 5. PR 2233 closed #2217:
`agni designs put --type` sends `expect_type`. PR 2222 closed #2212: one artifact's upload is held to the import caps
and keeps the files a reader opens, plus any file in a format agni reads, so the store still refuses
a stray board. New from folder names what it left out before it opens the design.

**Missions #2161 (light server) and #2162 (nodes) were filed on 2026-12-07.** In #2161 a team
server stores designs and each browser runs the engine. In #2162 a person's own `agni serve` answers
for a design through the team server. #2162 is active, and its design doc is PR 2169 for #2168. That
PR waits on six open questions it lists for the user, the transport first. #2161 is not active. It
needs a C7 decision before its ticket 3, since it makes the browser a team server's default engine.
Neither mission's other tickets are filed yet. PR 2167 closed #2125 and #2163. agni is on goapplib
v0.8.4 (PR 2194 closed #2192), so static files go through `PrecompressedFileServer` and the layer cache is goapplib's
`immutable.Cache`. goapplib#281 (seeds) and #282 (build id) shipped in v0.8.3, and they wait for
#2161's tickets 8 and 3. goapplib#283 and massrelay#86 wait on #2168's transport choice. #2170 (P3)
holds `--viewer-rooms` across replicas.

**`make test` runs `cmd/agni` as one process per 4 cores, up to 4** (PRs 2057 and 2059), so CI's
4-core runner keeps one. #2054 (waiting) holds the CLI-globals refactor and CI-runner shards.

#1799 (enterprise) closed on 2026-11-23, and CI keeps running `make exercise-enterprise`,
`exercise-enterprise-bundle` and `kind-up exercise-enterprise-helm`. `guide/deploying/` walks an
admin through it, and nobody has followed it by hand on a fresh VM yet. v0.16.2 is the latest
release.

- **agni is on goapplib v0.8.14 (tsappkit 0.8.14 on npm, PR 2250), oneauth v0.3.30, servicekit v0.2.9 and ci-actions v0.1.6.**
  PR 2193 closed #2189, #2188 and #2186 in #1806: a rail chip per drawer, an Agreement chip that
  compares and never closes the panel, and a New dialog on `/designs`.
  `--trusted-proxy` reads through servicekit's `TrustedProxies` (PR 1829). `--oidc-*` signs people
  in through an OpenID Connect provider beside or instead of GitHub, and `agni login --with oidc`
  uses its device flow (PR 1842). On Entra ID, `domain:` needs the `xms_edov` optional claim or
  `--oidc-allow-unverified-email` (PR 1994). The exercise signs in through the App only. Its App lacks the
  Members permission, so alice and mallory come in by name and bob's `org:acme` sign-in is refused.
- **A checklist can be a folder of item files** (`items_dir`), in a descriptor (PR 1835) or a
  standalone manifest, and `--checklist checklist/` takes the folder itself (PR 1839). `agni
  checklists packs/<id> --remote` lists a pack's checklists, and a server design takes its
  checklists from the pack it is reviewed under. The example projects keep their boards under
  `boards/` (PR 1840), so a checkout that copied the Jetson boards before reruns
  `make -C examples/jetson-project board revision rev-b`.
- **`--store` takes `file://`, `sqlite://`, `postgres://` and `datastore://`** (PRs 1822 and 1825),
  and two servers can share one store. `--uploads` takes `s3://` and `gs://` with a local
  `--uploads-cache` (PR 1834). The Helm chart takes either in place of its claim.
  `azblob://` works as a mount and as `--uploads`. Event Grid reaches `/hooks/azure`, and
  `agni designs publish` writes into a mount under `--grant-write` (PR 2004, off-mission for
  an enterprise account). Azure, S3 and GCS mounts take a publish, and the Files page has
  "Publish here", each file guarded by its version (PR 2008). Nothing evicts the uploads cache, so
  it grows on the chart's claim, and nobody has filed that yet.
  `internal/authgate/keys.go` reads API keys through oneauth's `APIKeyAdmin`, and `agni users ls`
  and `rm` read accounts through its `ChannelAdmin` (oneauth v0.3.22).
- **Parked work lives in each mission's `## Later` list.** The 62 `waiting` issues were closed into
  those lists on 2026-11-21. Anything that fits no mission is on #1806, and
  `is:closed label:waiting reason:"not planned"` finds them all. A mission moves its Later lines
  before it closes.
- **Other missions.** #1611 (markup, starts at #1612 and #1613), and one whose first ticket
  writes the exercise: #1711 (#1715, which needs a datasheet PDF agni-samples
  may carry). PR 2013 made a plane's
  hole bridging linear (#2009). PR 2067 splits a KiCad ODB++ plane's slits back into holes and
  tiles a large polygon before ear clipping (#2014), so Jetson's ODB++ export packs in about 0.3 s
  rather than 1.77 s. #2066 holds the earcut time left. PR 2015 packs a board's layers on demand (#2010), and PRs 2037 and
  2039 made that the viewer's default (#2016). PR 2025 lights a finding's pin on a lit net (#2021), so
  `exercise-webgl`'s findings step passes on Jetson. PR 2020 lists a
  checklist's `items_dir` folder for the browser engine (#2017), so Jetson opens there again.
  `make exercise-board-open` at `9812c0c3`'s branch opened it cold and reloaded on wasm, but missed
  three timing targets on one run at load average 4.6, so rerun it unloaded before blaming #2010. PR 2007
  fixed three of its tickets: rotated EDIF fields (#2002), the canvas toolbar (#2001) and the
  Agreement dock panel (#2003). The exercise has no EDIF oracle row, so it does not cover #2002.
- **#1709 has its exercise** (PR 1993). `make exercise-rules` runs `examples/rule-authoring`'s six
  Datalog rules, which a project lists under `rules:` and `agni check` runs as `<project>/<rule>`.
  It last ran on 2026-12-01 at `61bea087`, after PR 2018: three rules match, `rail-test-point`
  steps down with its reason, and the path rule waits on #374. PR 2094 closed #370: a rule file
  takes `kind: design` (one verdict about the design) and `kind: part` (one per part number, naming
  each instance), with `ground-probe-ratio` and `part-probe` as examples. PR 2108 fixed #2093 (PR 2115 closed it):
  jaala v0.1.112's `Reads` looks inside aggregates, and checklists, `--subject` and the viewer's
  links take `part:` and `design:`. 11 of 16, next #374.
  PR 2094 also closed #2079 on #1710, so four readers keep their documentation layers on hidden
  rows. PR 2108 closed #2095: KiCad and ODB++ chamfered pads read and draw with their corners cut.
  royalblue's J1.3 stays in `odb_oracle.baseline`, since KiCad's export mirrors it twice (#2118).
- **A Datalog rule steps down on a circuit shape** (PR 2018). A rule file's `step_down:` entries
  answer not-considered with a reason, the wire `QueryRule` carries them with the domain (#445), and
  all four `core/check` shape helpers read `stdlib/lib` members. `notASupply` and `moduleFedOnly`
  are still Go.

## Open, ranked

bulk-cap judges BeagleBone-AI, pc069, OSP and foxbms. On both foxbms boards it fails
`SUPPLY_EXT_2`, an external supply with no capacitor on the board, and nobody has audited that yet.

Later work is #380, #456, #374. The query language
roadmap lives on panyam/jaala. Modules (jaala#3) and aggregation inside rules (jaala#4) have both shipped, and agni tracks the latest jaala, so a
derived question goes in `stdlib/lib` before it becomes a Go relation.

`OUT_OF_SCOPE.md` has five rows waiting on a decision about the ledger itself, not on code: the
`core/svg` move, the `.edn` sniffing row (its WS6-008 ticket was wrong), the WS9-035 row (agni
issue 541 half-settled it), the `Witness.Statement` row that asks for a ticket, and the
`agni version` row whose trigger is "never".

PR 1987 gave `agni serve`'s kept reads a byte budget
(`--design-cache-bytes`, half the container's memory limit by default) that refuses a read past it,
and `--brand-*` flags for a deployment's own name on its pages and reports. PR 2000 made a design over
`--design-files-max-bytes` (256 MB, archive members unpacked) open on the server engine rather than
fail the Load page with a 429.

## Worth knowing before the next change

- **`reverse-blocking.undecided.kicad_sch` is the only fixture that reaches an inconclusive
  finding.** It is a barrel jack feeding an MCU through a P-FET, and `reverse-blocking-absent` cannot
  decide that circuit from a netlist. input-protection fails it too, since its walk crosses the FET
  (agni 1941). The browser suite mounts it as `conformance=`.
- **`severitySections` in `web/src/findings.ts` has no renderer, on purpose.** It is a parity oracle.
  It pins the client against `GetCheckReport`. It exists to catch drift, and "improving" it would
  hide that drift.
- **Some failures in a fresh worktree are not yours.** `TestCheckWebAssets` and, in the `datasheet`
  module, `TestCheckWorkbenchAssets` need a built web bundle, and `TestSampleBoard*` needs the gitignored samples corpus (`make samples`, or an ABSOLUTE symlink to the main checkout's `tools/samples`, since a relative one resolves from `tools/`). The Glasgow oracle tests also need `tools/samples/remote/kicad-models`, which `make samples-oracle` fetches. `proto-check` needs `protoc-gen-es`, so run `make web-install` first.
- **The two `DesignHash` implementations differ on purpose** (see `OUT_OF_SCOPE.md`). Every caller now
  passes a resolved tier, so unifying them would change nothing a caller can observe.
