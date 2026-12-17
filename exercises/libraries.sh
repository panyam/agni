#!/usr/bin/env bash
# The libraries mission's exercise (agni issues 2637, 2638, 2677, 2678, 2692). It drives agni serve's API
# with curl, as Connect JSON, the way a web or API customer would. A team pushes its project.yaml with
# agni config push, which keeps lexicon, BOM mapping and rule set "lab", and points its board at them
# with agni designs config. It quantity-checks the BOM, declares a bus key, adds an i2c assignment
# and approves an alternate part, each over its resource's service into that resource's draft. It
# tries the lexicon's draft against the board, commits each draft, and checks the board again. The
# report then names each resource at the version it read. Step 6 edits rule set team the same way: a
# group kind and an assert over it go into one draft, one the draft can't load is refused, and the
# commit reads back (agni issue 2647). Step 8 checks the server serves no libraries/ (agni issue 2692).
# The board, BOM and project.yaml are written here, and every name and part number is invented.
#
# A check a mission ticket still has to make pass prints WAIT #N and doesn't fail the run. Once
# GitHub reports #N closed, the same check has to pass, and a failure prints FAIL. Without gh every
# wait stands. EXERCISE_CLOSED=2638,2645 treats those tickets as closed, to see their checks fail
# before the work lands. The exercise exits non-zero on any FAIL and kills only the server it
# started.
# The checks read variables inside single-quoted strings that check runs with eval.
# shellcheck disable=SC2034,SC2016
set -euo pipefail

agni=${AGNI:-bin/agni}
case $agni in /*) ;; *) agni=$PWD/$agni ;; esac
out=${EXERCISE_OUT:-/tmp/agni-exercise}/libraries
port=${EXERCISE_PORT:-18731}
url=http://127.0.0.1:$port

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)

# The tickets the checks wait on, and which of them count as closed.
want_closed=${EXERCISE_CLOSED:-}
closed=" ${want_closed//,/ } "
if [ -z "$want_closed" ]; then
  if command -v gh >/dev/null 2>&1; then
    for n in 2638 2645 2647 2644 2677 2678 2692; do
      [ "$(gh issue view "$n" --repo panyam/agni --json state -q .state 2>/dev/null)" = CLOSED ] && closed+="$n "
    done
  else
    echo "no gh on the PATH, so every WAIT stands"
  fi
fi

pid=
serve() {
  # From $out, so a checkout's unbuilt web/ is not taken for the viewer. The server answers the API.
  (cd "$out" && exec "$agni" serve --store "file://$out/store" --uploads "file://$out/uploads" --datasheets "$out/params" --addr "127.0.0.1:$port") >>"$out/serve.log" 2>&1 &
  pid=$!
  for _ in $(seq 1 100); do
    curl -fs -o /dev/null "$url/" && return 0
    sleep 0.1
  done
  echo "agni serve did not answer at $url; see $out/serve.log" >&2
  exit 1
}
stop() { [ -n "$pid" ] && kill "$pid" 2>/dev/null && wait "$pid" 2>/dev/null; pid=; }
trap stop EXIT

# rpc Service/Method JSON calls the API and keeps the answer in $out/last.json and its HTTP status in
# $rpc_code. It succeeds when the server answers 200. Each call and its answer go to $out/calls.log.
calls=0
rpc_code=
rpc() {
  calls=$((calls + 1))
  local code
  code=$(curl -s -o "$out/last.json" -w '%{http_code}' -H 'Content-Type: application/json' \
    -d "$2" "$url/agni.v1.webapi.$1") || code=000
  rpc_code=$code
  printf '%d %s %s\n  -> %s %s\n' "$calls" "$1" "$2" "$code" "$(head -c 400 "$out/last.json")" >>"$out/calls.log"
  [ "$code" = 200 ]
}
# get PATH prints a field of the last answer, such as name or assignments.0.name, or nothing.
get() {
  python3 -c 'import json,sys
try: v=json.load(open(sys.argv[1]))
except Exception: sys.exit(0)
for k in sys.argv[2].split("."):
    if isinstance(v,list): v=v[int(k)] if k.isdigit() and int(k)<len(v) else None
    elif isinstance(v,dict): v=v.get(k)
    else: v=None
    if v is None: sys.exit(0)
print(json.dumps(v) if isinstance(v,(dict,list)) else v)' "$out/last.json" "$1"
}
# has TEXT succeeds when the last answer holds TEXT.
has() { grep -q -F -- "$1" "$out/last.json"; }
# bom_row REF FIELD BEFORE AFTER succeeds when the last draft's try has a bom row for REF's FIELD
# going from BEFORE to AFTER.
bom_row() { python3 -c 'import json,sys
t=json.load(open(sys.argv[1])).get("lastTry",{}).get("tables",[])
sys.exit(not any(r.get("cells",[])[1:]==sys.argv[2:] for b in t if b.get("name")=="bom" for r in b.get("rows",[])))' "$out/last.json" "$@"; }
# found RULE succeeds when the last report has a finding of RULE.
found() { python3 -c 'import json,sys; sys.exit(not any(f.get("rule")==sys.argv[2] for f in json.load(open(sys.argv[1])).get("results",{}).get("findings",[])))' "$out/last.json" "$1"; }

fail=0
rows=()
step() { printf '\n== %s\n' "$*"; }
# check TICKETS DESCRIPTION CONDITION... runs CONDITION. It passes, or waits while any of TICKETS
# (space-separated, or "-" for none) is open, or fails.
check() {
  local tickets=$1 what=$2 n open=()
  shift 2
  if "$@" >/dev/null 2>&1; then
    echo "PASS: $what"
    rows+=("PASS  $what")
    return 0
  fi
  if [ "$tickets" != - ]; then
    for n in $tickets; do [[ $closed == *" $n "* ]] || open+=("#$n"); done
  fi
  if [ ${#open[@]} -gt 0 ]; then
    echo "WAIT ${open[*]}: $what"
    rows+=("WAIT  $what (${open[*]})")
  else
    echo "FAIL: $what" >&2
    rows+=("FAIL  $what")
    fail=1
  fi
}
is() { [ -n "$1" ] && [ "$1" = "$2" ]; }

# sha256 FILE prints the file's SHA-256 in hex. Linux has sha256sum, and macOS has shasum.
sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }
# files DIR uploads every file in DIR and prints them as a SnapshotFile list.
files() {
  local dir=$1 f list="" b64 h
  for f in "$dir"/*; do
    b64=$(base64 <"$f" | tr -d '\n')
    h=$(sha256 "$f")
    rpc SnapshotService/UploadBlobs "{\"contents\":[\"$b64\"]}" || return 1
    list+="${list:+,}{\"path\":\"$(basename "$f")\",\"sha256\":\"sha256:$h\",\"size\":$(wc -c <"$f" | tr -d ' ')}"
  done
  echo "[$list]"
}
# report checks the board under its read config and keeps the answer in $out/last.json.
report() { rpc DesignService/CreateReport '{"parent":"designs/lab-board","report":{}}'; }
# claims reads the board again and lists its claims matching FILTER into $out/last.json.
claims() {
  rpc SnapshotService/Ingest '{"snapshot":{"design":"designs/lab-board"}}' || return 1
  local snap
  snap=$(get name)
  rpc PropertyService/ListClaims "{\"snapshot\":\"$snap\",\"filter\":$(python3 -c 'import json,sys; print(json.dumps(sys.argv[1]))' "$1")}"
}
# try_draft runs TryPackDraft on the draft and waits for its operation.
try_draft() {
  rpc PackDraftService/TryPackDraft "{\"name\":\"$draft\"}" || return 1
  local op state
  op=$(get name)
  for _ in $(seq 1 300); do
    rpc OperationService/GetOperation "{\"name\":\"$op\"}" || return 1
    state=$(get state)
    case $state in OPERATION_STATE_DONE) return 0 ;; OPERATION_STATE_FAILED) return 1 ;; esac
    sleep 0.1
  done
  return 1
}

# The board's BOM orders R1 and R2 on one line that says 3, and the mapping reads no quantity column,
# so nothing compares the count yet. C1's line carries the team's number, CAP-100N, in the PN column,
# which the approved part keys on (agni issue 2645).
mkdir -p "$out/board" "$out/lib"
cat >"$out/board/lab.tel" <<'EOF'
$PACKAGES
'RES-10K' ! 'RC0603FR-0710KL' ;  R1 R2
'CAP-100N' ! 'GRM155R61H104KE14D' ;  C1
'IC-MCU' ! 'STM32G0B1' ;  U1
$NETS
'+3V3' ;  U1.1 R1.1 R2.1 C1.1
'SDA' ;  U1.2 R1.2
'SCL' ;  U1.3 R2.2
'GND' ;  U1.4 C1.2
$END
EOF
printf 'Ref,MPN,PN,Qty\n"R1,R2",RC0603FR-0710KL,,3\nC1,GRM155R61H104KE14D,CAP-100N,1\nU1,STM32G0B1,,1\n' >"$out/board/bom.csv"
printf 'name: lab-board\nbom: bom.csv\n' >"$out/board/design.yaml"
# Each 100 nF cap's rated voltage, from its maker's reference sheet, so a check judges C1 against
# whichever makers part list lab approves (agni issue 2645).
mkdir -p "$out/params"
for row in "GRM155R61H104KE14D|Murata|GRM155R61H104KE14-01A Reference Sheet|2" \
  "CL05B104KB5NNNC|Samsung Electro-Mechanics|CL05B104KB5NNNC Reference Sheet, APR.11.2024|1"; do
  IFS='|' read -r mpn maker doc page <<<"$row"
  cat >"$out/params/$mpn.textproto" <<SPEC
mpn: "$mpn"
manufacturer: "$maker"
device_class: "capacitor"
docs { id: "sheet" title: "$doc" vendor: "$maker" }
parameters {
  name: "Rated Voltage" symbol: "VDC" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING value { max: 50 } unit: "V"
  condition_coverage: CONDITION_COVERAGE_UNCONDITIONAL
  prov { doc_ref: "sheet" page: $page table_or_figure: "Rated Value" method: "hand" confidence: 1 }
}
SPEC
done
cat >"$out/lib/project.yaml" <<'EOF'
name: lab
title: Lab
bom_mapping:
  ref_des_column: Ref
  mpn_column: MPN
  part_number_column: PN
conventions:
  name: lab
  lexicon:
    net:
      rail:
        patterns: ["^\\+3V3$"]
EOF

serve
lex=lexicons/lab
bom=bomMappings/lab
parts=partLists/lab
lexdraft=$lex/drafts/i2c
bomdraft=$bom/drafts/qty
partsdraft=$parts/drafts/cap-alt

step "1. push lab's project.yaml into its resources, and point a board at them"
blist=$(files "$out/board" || true)
check 2678 "agni config push keeps lexicon, BOM mapping and rule set lab" \
  eval '"$agni" config push "$out/lib" --remote "$url" >"$out/push.txt" &&
        grep -q "lexicon	$lex	created" "$out/push.txt" && grep -q "BOM mapping	$bom	created" "$out/push.txt" && grep -q "rule set	rulesets/lab	kept" "$out/push.txt"'
check 2677 "CreatePartList keeps part list lab, approving nothing yet" \
  eval 'rpc PartListService/CreatePartList "{\"partListId\":\"lab\",\"partList\":{\"title\":\"Lab\"}}"'
check - "the board is stored, with its BOM" \
  eval 'rpc DesignService/CreateDesign "{\"designId\":\"lab-board\",\"design\":{}}" &&
        rpc DesignService/ImportDesignFiles "{\"parent\":\"designs/lab-board\",\"files\":$blist,\"waitPrepared\":true}"'
check 2678 "agni designs config points the board at lab's lexicon, BOM mapping and part list" \
  eval '"$agni" designs config lab-board --lexicon lab --bom-mapping lab --part-list lab --remote "$url" >"$out/config.txt" &&
        grep -q "lexicon	$lex" "$out/config.txt" && grep -q "bom mapping	$bom" "$out/config.txt" && grep -q "part list	$parts" "$out/config.txt"'
# The sanity rows: before any edit, the check compares no quantity and SDA carries no bus claim.
check - "before the edits, a check of the board finds no BOM quantity to compare" eval 'report && ! found bom-quantity-mismatch'
check - "before the edits, SDA carries no bus claim" eval 'claims "key = \"bus\"" && ! has "\"SDA\""'
check - "before the edits, the check judges C1 on Murata's entry alone" eval 'report && has GRM155R61H104KE14-01A && ! has CL05B104KB5NNNC'

step "2. edit each resource over its service, into its own draft"
check 2677 "BomMappingService reads lab's BOM mapping" \
  eval 'rpc BomMappingService/GetBomMapping "{\"name\":\"$bom\"}" && is "$(get mapping.mpnColumn)" MPN'
check 2677 "UpdateBomMapping sets the quantity column to Qty in the mapping's draft" \
  eval 'rpc BomMappingService/UpdateBomMapping "{\"bomMapping\":{\"name\":\"$bom\",\"mapping\":{\"quantityColumn\":\"Qty\"}},\"updateMask\":\"mapping.quantityColumn\",\"draft\":\"$bomdraft\"}" &&
        is "$(get mapping.quantityColumn)" Qty && is "$(get mapping.mpnColumn)" MPN'
check 2677 "CreateLexiconKey declares key bus in the lexicon's draft" \
  eval 'rpc LexiconService/CreateLexiconKey "{\"parent\":\"$lex\",\"keyId\":\"bus\",\"key\":{\"spec\":{\"type\":\"string\"}},\"draft\":\"$lexdraft\"}"'
check 2677 "CreateLexiconAssignment adds assignment i2c, which sets bus=i2c on SDA" \
  eval 'rpc LexiconService/CreateLexiconAssignment "{\"parent\":\"$lex\",\"assignmentId\":\"i2c\",\"assignment\":{\"assignment\":{\"nameIs\":\"SDA\",\"sets\":{\"bus\":\"i2c\"}}},\"draft\":\"$lexdraft\"}" &&
        is "$(get name)" "$lex/assignments/i2c"'
check 2677 "a second CreateLexiconAssignment of i2c is refused as already_exists" \
  eval '! rpc LexiconService/CreateLexiconAssignment "{\"parent\":\"$lex\",\"assignmentId\":\"i2c\",\"assignment\":{\"assignment\":{\"nameIs\":\"SCL\"}},\"draft\":\"$lexdraft\"}" && is "$(get code)" already_exists'
check 2677 "CreateApprovedPart approves Samsung CL05B104KB5NNNC as an alternate for the 100 nF cap" \
  eval 'rpc PartListService/CreateApprovedPart "{\"parent\":\"$parts\",\"approvedPart\":{\"part\":{\"partNumber\":\"CAP-100N\",\"sources\":[{\"manufacturer\":\"Murata\",\"mpn\":\"GRM155R61H104KE14D\"},{\"manufacturer\":\"Samsung\",\"mpn\":\"CL05B104KB5NNNC\"}]}},\"draft\":\"$partsdraft\"}"'
check 2677 "the resources themselves are unchanged until their drafts commit" \
  eval 'rpc BomMappingService/GetBomMapping "{\"name\":\"$bom\"}" && [ -z "$(get mapping.quantityColumn)" ] &&
        rpc LexiconService/GetLexicon "{\"name\":\"$lex\"}" && ! has "\"i2c\""'
check 2677 "reading through the drafts shows every edit" \
  eval 'rpc BomMappingService/GetBomMapping "{\"name\":\"$bom\",\"draft\":\"$bomdraft\"}" && is "$(get mapping.quantityColumn)" Qty &&
        rpc LexiconService/ListLexiconAssignments "{\"parent\":\"$lex\",\"draft\":\"$lexdraft\"}" && is "$(get assignments.0.name)" "$lex/assignments/i2c"'

step "3. try the lexicon's and the BOM mapping's drafts against the board, then commit each draft"
check 2678 "TryPackDraft reads the board under the lexicon's draft, and SDA gains its bus claim" \
  eval 'draft=$lexdraft try_draft && rpc PackDraftService/GetPackDraft "{\"name\":\"$lexdraft\"}" && is "$(get lastTry.designs.0)" designs/lab-board && has "\"i2c\""'
check 2648 "TryPackDraft reads the board's BOM under the mapping's draft, and R1's quantity goes from none to 3" \
  eval 'draft=$bomdraft try_draft && rpc PackDraftService/GetPackDraft "{\"name\":\"$bomdraft\"}" && bom_row R1 quantity "" 3'
for d in lexdraft bomdraft partsdraft; do
  check 2677 "CommitPackDraft writes the next version from ${d%draft}'s draft" \
    eval 'rpc PackDraftService/CommitPackDraft "{\"name\":\"${!d}\"}" && [[ $(get hash) == sha256:* ]]'
done
check 2677 "after the commit, lab's BOM mapping reads Qty" \
  eval 'rpc BomMappingService/GetBomMapping "{\"name\":\"$bom\"}" && is "$(get mapping.quantityColumn)" Qty'

step "4. check the board under the new versions"
check 2678 "the check compares the BOM's quantity and finds R1 and R2 ordered as 3" eval 'report && found bom-quantity-mismatch'
check 2678 "SDA carries bus=i2c from assignment i2c" eval 'claims "key = \"bus\"" && has "\"SDA\"" && has "i2c"'
check 2678 "the check judges the 100 nF cap's Samsung alternate too" eval 'report && has CL05B104KB5NNNC'

step "5. the report names what the board read, each at its version"
check 2678 "the report's read_config names lab's lexicon, BOM mapping and part list at their versions" \
  eval 'report && [[ $(get readConfig.lexicon) == $lex@* ]] && [[ $(get readConfig.bomMapping) == $bom@* ]] && [[ $(get readConfig.partList) == $parts@* ]]'
check 2678 "and lists none of them among its rule sets" eval 'report && ! grep -q -e lexicons/ -e bomMappings/ -e partLists/ <<<"$(get ruleSets)"'
check 2677 "BatchGetLexiconAssignments reads assignment i2c by name" \
  eval 'rpc LexiconService/BatchGetLexiconAssignments "{\"parent\":\"$lex\",\"names\":[\"$lex/assignments/i2c\"]}" && is "$(get assignments.0.assignment.nameIs)" SDA'

step "6. edit rule set team's parts over their services, into one draft"
mkdir -p "$out/rules"
printf 'name: team\ntitle: Team checks\nconventions:\n  name: team\n' >"$out/rules/project.yaml"
rlist=$(files "$out/rules" || true)
rs=rulesets/team
rdraft=$rs/drafts/i2c
check - "ImportRuleSetFiles keeps rule set team" eval 'rpc RuleSetService/ImportRuleSetFiles "{\"ruleSetId\":\"team\",\"files\":$rlist}"'
check 2647 "CreateRuleSetGroupKind declares group kind i2c in the draft" \
  eval 'rpc RuleSetGroupKindService/CreateRuleSetGroupKind "{\"parent\":\"$rs\",\"groupKindId\":\"i2c\",\"groupKind\":{\"groupKind\":{\"key\":\"bus\",\"role\":\"signal\",\"roles\":[\"scl\",\"sda\"]}},\"draft\":\"$rdraft\"}"'
check 2647 "CreateRuleSetAssert adds pulled-up over i2c in the draft" \
  eval 'rpc RuleSetAssertService/CreateRuleSetAssert "{\"parent\":\"$rs\",\"assertId\":\"i2c-pulled-up\",\"assertion\":{\"assertion\":{\"template\":\"pulled-up\",\"params\":{\"kind\":\"i2c\",\"roles\":[\"scl\",\"sda\"]}}},\"draft\":\"$rdraft\"}"'
check 2647 "an assert over a kind the draft lacks is refused as invalid_argument" \
  eval '! rpc RuleSetAssertService/CreateRuleSetAssert "{\"parent\":\"$rs\",\"assertId\":\"can-term\",\"assertion\":{\"assertion\":{\"template\":\"terminated\",\"params\":{\"kind\":\"can\",\"high\":\"h\",\"low\":\"l\"}}},\"draft\":\"$rdraft\"}" && is "$(get code)" invalid_argument'
check 2647 "CommitPackDraft makes them team's next version, and the assert reads back" \
  eval 'rpc PackDraftService/CommitPackDraft "{\"name\":\"$rdraft\"}" && rpc RuleSetAssertService/GetRuleSetAssert "{\"name\":\"$rs/asserts/i2c-pulled-up\"}" && is "$(get assertion.params.kind)" i2c'

step "7. keep a symbol pack and a module, each edited in a draft of its own"
mkdir -p "$out/syms"
printf 'v 20200319 2\nP 0 0 0 300 1 0 0\n' >"$out/syms/res.sym"
slist=$(files "$out/syms" || true)
pack=symbolPacks/house
pdraft=$pack/drafts/cap
check 2644 "ImportSymbolPackFiles keeps symbol pack house from its own files" \
  eval 'rpc SymbolPackService/ImportSymbolPackFiles "{\"symbolPackId\":\"house\",\"title\":\"House symbols\",\"files\":$slist}" && is "$(get name)" "$pack"'
check 2644 "the pack answers res.sym by key" \
  eval 'rpc SymbolPackService/GetSymbol "{\"name\":\"$pack/symbols/res.sym\"}" && is "$(get file)" res.sym'
cap=$(printf 'v 20200319 2\nP 0 0 0 200 1 0 0\n' | base64 | tr -d '\n')
check 2644 "CreateSymbol adds cap.sym in the pack's draft, and the pack answers nothing for it yet" \
  eval 'rpc SymbolPackService/CreateSymbol "{\"parent\":\"$pack\",\"symbol\":{\"key\":\"cap.sym\",\"content\":\"$cap\"},\"draft\":\"$pdraft\"}" &&
        ! rpc SymbolPackService/GetSymbol "{\"name\":\"$pack/symbols/cap.sym\"}" && is "$(get code)" not_found'
check 2644 "CommitPackDraft makes it house's next version, and BatchGetSymbols answers both" \
  eval 'rpc PackDraftService/CommitPackDraft "{\"name\":\"$pdraft\"}" &&
        rpc SymbolPackService/BatchGetSymbols "{\"parent\":\"$pack\",\"keys\":[\"res.sym\",\"cap.sym\",\"gone.sym\"]}" &&
        is "$(get symbols.1.key)" cap.sym && is "$(get missing.0)" gone.sym'
mod=modules/house
mdraft=$mod/drafts/rails
check 2644 "a module that does not parse is refused as invalid_argument" \
  eval '! rpc ModuleService/CreateModule "{\"module\":{\"config\":{\"path\":\"house\",\"text\":\"broken(:- .\"}}}" && is "$(get code)" invalid_argument'
check 2644 "CreateModule keeps module house" \
  eval 'rpc ModuleService/CreateModule "{\"module\":{\"config\":{\"path\":\"house\",\"text\":\"pmic_rail(?n: net) :- net.rail(?n), str.prefix(?n, \\\"PMIC_\\\");\"}}}" && is "$(get name)" "$mod"'
check 2644 "UpdateModule edits it in a draft, and CommitPackDraft makes the edit house's" \
  eval 'rpc ModuleService/UpdateModule "{\"module\":{\"name\":\"$mod\",\"config\":{\"text\":\"pmic_rail(?n: net) :- net.rail(?n);\"}},\"updateMask\":\"config.text\",\"draft\":\"$mdraft\"}" &&
        rpc PackDraftService/CommitPackDraft "{\"name\":\"$mdraft\"}" &&
        rpc ModuleService/GetModule "{\"name\":\"$mod\"}" && is "$(get config.text)" "pmic_rail(?n: net) :- net.rail(?n);"'

step "8. the server keeps no libraries"
# Connect answers an rpc the server does not serve with HTTP 404, or with code unimplemented.
check 2692 "LibraryService/ListLibraries is not served" \
  eval '! rpc LibraryService/ListLibraries "{}" && { [ "$rpc_code" = 404 ] || is "$(get code)" unimplemented || is "$(get code)" not_found; }'
stop

step "result"
printf '%s\n' "${rows[@]}"
printf '\n%d pass, %d wait, %d fail. Calls: %s\n' \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^PASS' || true)" "$(printf '%s\n' "${rows[@]}" | grep -c '^WAIT' || true)" \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^FAIL' || true)" "$out/calls.log"
exit $fail
