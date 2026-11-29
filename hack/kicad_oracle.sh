#!/usr/bin/env bash
# Regenerate KiCad's own ERC and DRC reports for the public demo's seeds (agni issue 967) and for the
# verdict audit's boards (agni issue 1932).
#
# For each design this runs kicad-cli's ERC over the schematic and, where the design has a board, its
# DRC over the board. A seed's report goes to hack/seed-triage/<seed>.kicad.oracle: one line per
# violation, with the subject agni would name for it resolved through KiCad's own netlist.
# TestSeedTriageAgainstKiCad reads those files. An audit board's report goes to
# cmd/agni/testdata/verdict-audit/<board>.kicad.oracle, and it also lists every pin of KiCad's netlist
# with its type and net, every symbol KiCad resolved, and every net a power symbol names.
# TestVerdictAuditAgainstKiCad reads those. CI needs no KiCad. Do not hand-edit an output; the point
# of the file is that we did not choose it.
#
# A seed with no KiCad schematic, such as the tutorial's rev B (an EDIF netlist and a board), names
# - for its schematic, and gets DRC alone.
#
# Usage: hack/kicad_oracle.sh [path/to/kicad-cli] [name]   (make samples-oracle first)
# A seed or board name writes that one file alone.
set -euo pipefail
cli="${1:-${KICAD_CLI:-kicad-cli}}"
only="${2:-}"
command -v "$cli" >/dev/null || { echo "kicad-cli not found; pass its path or set KICAD_CLI" >&2; exit 1; }
root="$(cd "$(dirname "$0")/.." && pwd)"
version="$("$cli" version)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT

# <seed|audit> <name> <design dir> <schematic, or - for none> <board, or - for none>
seeds=(
  "seed gateway examples/tutorial-project/boards/gateway gateway.kicad_sch gateway.kicad_pcb"
  "seed gateway-rev-b examples/tutorial-project/boards/gateway-rev-b - gateway-rev-b.kicad_pcb"
  "seed jetson-agx-thor-baseboard tools/samples/boards/jetson-agx-thor-baseboard jetson-agx-thor-baseboard.kicad_sch jetson-agx-thor-baseboard.kicad_pcb"
  "seed royalblue54l-feather tools/samples/boards/royalblue54L-feather RoyalBlue54L-Feather.kicad_sch RoyalBlue54L-Feather.kicad_pcb"
  "seed royalblue54l-nfc-antenna tools/samples/boards/royalblue54L-feather/nfc_antenna/RoyalBlue54L-NFC-Antenna RoyalBlue54L-NFC-Antenna.kicad_sch RoyalBlue54L-NFC-Antenna.kicad_pcb"
  "audit glasgow-revC3 tools/samples/boards/glasgow-revC3 glasgow.kicad_sch glasgow.kicad_pcb"
  "audit jetson tools/samples/boards/jetson-agx-thor-baseboard jetson-agx-thor-baseboard.kicad_sch jetson-agx-thor-baseboard.kicad_pcb"
)

for line in "${seeds[@]}"; do
  read -r kind seed dir sch pcb <<<"$line"
  [ -z "$only" ] || [ "$seed" = "$only" ] || continue
  out="hack/seed-triage/$seed.kicad.oracle"
  [ "$kind" = seed ] || out="cmd/agni/testdata/verdict-audit/$seed.kicad.oracle"
  [ -d "$root/$dir" ] || { echo "$dir is missing; run make samples-oracle" >&2; exit 1; }
  # KiCad writes backups and caches beside what it opens, so it runs over a copy.
  rm -rf "$tmp/d"; cp -R "$root/$dir" "$tmp/d"
  erc=- net=-
  if [ "$sch" != - ]; then
    "$cli" sch erc --format json --severity-all -o "$tmp/erc.json" "$tmp/d/$sch" >/dev/null
    "$cli" sch export netlist --format kicadsexpr -o "$tmp/net" "$tmp/d/$sch" >/dev/null
    erc="$tmp/erc.json" net="$tmp/net"
  fi
  # KiCad's netlist leaves out power flags, and every netlist format does. For an audit board, a second
  # copy renames each #FLG reference so that KiCad lists the flag as a part, then the script reads which
  # real pins share each flag's net. Only membership is read from that netlist, since a renamed flag can
  # change an unlabelled net's name.
  fnet=-
  if [ "$kind" = audit ] && [ "$sch" != - ]; then
    rm -rf "$tmp/f"; cp -R "$root/$dir" "$tmp/f"
    for f in "$tmp"/f/*.kicad_sch; do sed -i.bak 's/"#FLG\([^"]*\)"/"FLAGORACLE\1"/g' "$f"; done
    "$cli" sch export netlist --format kicadsexpr -o "$tmp/fnet" "$tmp/f/$sch" >/dev/null
    fnet="$tmp/fnet"
  fi
  drc=-
  if [ "$pcb" != - ]; then
    "$cli" pcb drc --format json --severity-all -o "$tmp/drc.json" "$tmp/d/$pcb" >/dev/null
    drc="$tmp/drc.json"
  fi
  python3 -I - "$kind" "$seed" "$dir" "$sch" "$pcb" "$version" "$erc" "$drc" "$net" "$tmp/d" "$fnet" \
    >"$root/$out" <<'PY'
import glob, json, re, sys

kind, seed, rel, sch, pcb, version, erc, drc, netlist, copy, flagnet = sys.argv[1:]
# Warnings about the symbol and footprint libraries a machine has installed, not about the design.
NOISE = {"lib_symbol_issues", "lib_footprint_issues", "footprint_link_issues"}
# Violations between two items, whose subject is the pair, spelled as agni spells a pair finding.
PAIRED = {"clearance", "shorting_items"}

text = open(netlist).read() if netlist != "-" else ""
pin_net, pin_type = {}, {}
for net in re.finditer(r'\(net\s*\(code "[^"]*"\)\s*\(name "((?:[^"\\]|\\.)*)"\)(.*?)\n\t\t\)', text, re.S):
    for node in re.finditer(r'\(node\s*\(ref "([^"]*)"\)\s*\(pin "([^"]*)"\)(.*?)\n\t\t\t\)', net.group(2), re.S):
        key = node.groups()[:2]
        pin_net[key] = net.group(1).replace('\\"', '"')
        t = re.search(r'\(pintype "([^"]*)"\)', node.group(3))
        pin_type[key] = t.group(1) if t else "-"
# Each net a power flag sits on, named as the first netlist names it, through a real pin that shares it.
flag_nets = set()
if flagnet != "-":
    for net in re.finditer(r'\(net\s*\(code "[^"]*"\)\s*\(name "((?:[^"\\]|\\.)*)"\)(.*?)\n\t\t\)', open(flagnet).read(), re.S):
        refs = re.findall(r'\(ref "([^"]*)"\)\s*\(pin "([^"]*)"\)', net.group(2))
        if any(r.startswith("FLAGORACLE") for r, _ in refs):
            named = [pin_net[(r, p)] for r, p in refs if (r, p) in pin_net]
            if named:
                flag_nets.add(named[0])

components = sorted(set(re.findall(r'\(comp\s*\(ref "([^"]*)"\)', text)))
symbols = sorted({f"{l}:{p}" for l, p in re.findall(r'\(libsource\s*\(lib "([^"]*)"\)\s*\(part "([^"]*)"\)', text)})

# A power symbol is left out of the netlist, and it names the global net it joins. The reader takes a
# placed symbol whose reference starts with # for one, whatever library holds it, and this also asks
# that its library symbol be marked (power), which leaves out a logo.
# The name is its Value, except in a file older than version 20230221, where a hidden power_in pin's
# name wins (agni issue 1936). A PWR_FLAG names nothing.
power_net = {}
for f in glob.glob(copy + "/**/*.kicad_sch", recursive=True):
    s = open(f).read()
    v = re.search(r'\(version (\d+)\)', s)
    legacy = v is not None and int(v.group(1)) < 20230221
    # KiCad 7 indents with spaces and KiCad 8 with tabs, so a block ends at its own indent.
    hidden_pin, power_lib = {}, set()
    for m in re.finditer(r'\n([ \t]+)\(symbol "([^"]*)"\s*\(power\b(.*?)\n\1\)', s, re.S):
        power_lib.add(m.group(2))
        p = re.search(r'\(pin power_in \S+ \(at [^)]*\) \(length [^)]*\)\s+hide\s+\(name "([^"]*)"', m.group(3))
        if p:
            hidden_pin[m.group(2)] = p.group(1)
    for m in re.finditer(r'\n([ \t]+)\(symbol\s*(?:\(lib_name "[^"]*"\)\s*)?\(lib_id "([^"]*)"\)(.*?)\n\1\)', s, re.S):
        if m.group(2) not in power_lib:
            continue
        value = re.search(r'\(property "Value" "([^"]*)"', m.group(3))
        name = hidden_pin.get(m.group(2)) if legacy else None
        name = name or (value.group(1) if value else None)
        if not name or name == "PWR_FLAG":
            continue
        for ref in re.findall(r'\(property "Reference" "(#[^"]*)"|\(reference "(#[^"]*)"\)', m.group(3)):
            power_net[ref[0] or ref[1]] = name

def item_net(desc):
    m = re.match(r'Symbol (\S+) (?:Hidden pin|Pin) (\S+)', desc)
    if m:
        ref, pin = m.groups()
        return pin_net.get((ref, pin)) or power_net.get(ref)
    m = re.search(r'\[([^\]]*)\]', desc)
    if m and m.group(1) and m.group(1) != "<no net>":
        return m.group(1)
    return None

def subject(vtype, items):
    nets = [n for n in (item_net(i["description"]) for i in items) if n]
    if vtype in PAIRED and len(set(nets)) == 2:
        return "|".join("net:" + n for n in sorted(set(nets)))
    return "net:" + nets[0] if nets else "-"

def clean(s):
    return " ".join(s.split())

rows = []
for tool, path in (("erc", erc), ("drc", drc)):
    if path == "-":
        continue
    d = json.load(open(path))
    vs = [v for sh in d.get("sheets", []) for v in sh["violations"]] + d.get("violations", [])
    vs += [dict(v, type="unconnected_items") for v in d.get("unconnected_items", [])]
    for v in vs:
        if v["type"] in NOISE:
            continue
        rows.append("\t".join([tool, v["type"], v["severity"], subject(v["type"], v["items"]), clean(v["description"])]
                              + [clean(i["description"]) for i in v["items"]]))

if kind == "seed":
    print(f"# KiCad's own ERC and DRC over the {seed} seed (agni issue 967), from {rel}.")
    print("# Do not hand-edit: hack/kicad_oracle.sh writes this file, and the point of it is that we did not")
    print("# choose the answer. TestSeedTriageAgainstKiCad compares the seed's triage record with it.")
else:
    print(f"# KiCad's own ERC, DRC and netlist for the verdict audit's {seed} board (agni issue 1932), from {rel}.")
    print("# Do not hand-edit: hack/kicad_oracle.sh writes this file, and the point of it is that we did not")
    print("# choose the answer. TestVerdictAuditAgainstKiCad compares agni's verdicts with it.")
print("#")
print(f"# {version}")
if sch != "-":
    print(f"# kicad-cli sch erc --format json --severity-all {sch}")
if pcb != "-":
    print(f"# kicad-cli pcb drc --format json --severity-all {pcb}")
print("#")
print("# Library warnings are left out. A line is one violation: tool, type, severity, the subject in")
print("# agni's spelling (a net, two nets joined by | for a pair, or - for none), then KiCad's description")
print("# and its items, tab-separated. A pin is resolved to its net through KiCad's own netlist.")
if kind == "audit":
    print("# Then, from KiCad's netlist: a pin line is pin, ref.pin, its pin type and its net. A symbol line")
    print("# is symbol and a lib:part KiCad resolved. A component line is component and a reference. A power")
    print("# line is power and a net a power symbol names. A flag line is flag and a net a PWR_FLAG sits on.")
for r in sorted(rows):
    print(r)
if kind == "audit":
    for (ref, pin), net in sorted(pin_net.items()):
        print(f"pin\t{ref}.{pin}\t{pin_type[(ref, pin)]}\t{net}")
    for sym in symbols:
        print(f"symbol\t{sym}")
    for ref in components:
        print(f"component\t{ref}")
    for net in sorted(set(power_net.values())):
        print(f"power\t{net}")
    for net in sorted(flag_nets):
        print(f"flag\t{net}")
PY
  echo "wrote $out ($(grep -c '^[de]rc' "$root/$out") violations)"
done
