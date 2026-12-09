#!/usr/bin/env bash
# Regenerate KiCad's own solder mask and paste windows for the openings oracle (agni issue 2226).
#
# kicad-cli plots each board's F.Mask, B.Mask, F.Paste and B.Paste as Gerber. KiCad flashes each
# pad's window with an aperture sized by the pad and its margin, so the aperture and the flash give
# the window's size and centre. A region, a filled graphic on the layer, is left out. This writes core/render/testdata/<board>.kicadmask.tsv in agni's
# board frame (millimetres, Y up), one `window` row per flash: its layer, centre, and the width and
# height of the box around it. TestPadWindowsSitWhereKiCadPlotsThem holds agni's windows to these
# rows, so CI needs no KiCad. It also writes the openings board's IPC-2581 export beside them. Do not hand-edit an output; the point of the file is that we did not
# choose it.
#
# Usage: hack/kicad_mask_oracle.sh [path/to/kicad-cli]   (make samples-oracle first, for Glasgow)
set -euo pipefail
cli="${1:-${KICAD_CLI:-kicad-cli}}"
command -v "$cli" >/dev/null || { echo "kicad-cli not found; pass its path or set KICAD_CLI" >&2; exit 1; }
root="$(cd "$(dirname "$0")/.." && pwd)"
version="$("$cli" version)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT

# <name> <design dir> <board file>
boards=(
  "openings core/render/testdata openings.kicad_pcb"
  "vias core/render/testdata vias.kicad_pcb"
  "glasgow tools/samples/boards/glasgow-revC3 glasgow.kicad_pcb"
)

for line in "${boards[@]}"; do
  read -r name dir pcb <<<"$line"
  [ -f "$root/$dir/$pcb" ] || { echo "$dir/$pcb is missing; run make samples-oracle" >&2; exit 1; }
  # KiCad writes a .kicad_prl beside what it opens, so it runs over a copy of the board alone.
  rm -rf "$tmp/d" "$tmp/g"; mkdir "$tmp/d" "$tmp/g"; cp "$root/$dir/$pcb" "$tmp/d/"
  "$cli" pcb export gerbers --layers F.Mask,B.Mask,F.Paste,B.Paste -o "$tmp/g/" "$tmp/d/$pcb" >/dev/null 2>&1
  python3 -I - "$tmp/g" "$dir/$pcb" "$version" >"$root/core/render/testdata/$name.kicadmask.tsv" <<'PY'
import glob, math, os, re, sys

gdir, source, version = sys.argv[1:4]
layers = {'.gts': 'F.Mask', '.gbs': 'B.Mask', '.gtp': 'F.Paste', '.gbp': 'B.Paste'}

def box(kind, params):
    # The box around an aperture's shape, centred on its flash, as (width, height) in mm.
    if kind == 'C':
        return params[0], params[0]
    if kind in ('R', 'O'):
        return params[0], params[1]
    if kind == 'RotRect':
        # KiCad's macro for a turned rect: its width, height and turn.
        w, h, turn = params[0], params[1], math.radians(params[2])
        c, s = abs(math.cos(turn)), abs(math.sin(turn))
        return w * c + h * s, w * s + h * c
    if kind == 'RoundRect':
        # KiCad's macro: a radius, four corner points of the rect inside the rounding, and a turn.
        r, pts, turn = params[0], params[1:9], params[9] if len(params) > 9 else 0
        c, s = math.cos(math.radians(turn)), math.sin(math.radians(turn))
        xs = [pts[i] * c - pts[i + 1] * s for i in range(0, 8, 2)]
        ys = [pts[i] * s + pts[i + 1] * c for i in range(0, 8, 2)]
        return max(xs) - min(xs) + 2 * r, max(ys) - min(ys) + 2 * r
    return None

rows = []
for path in sorted(glob.glob(os.path.join(gdir, '*'))):
    layer = layers.get(os.path.splitext(path)[1])
    if layer is None:
        continue
    apertures, current, scale = {}, None, None
    x = y = 0.0
    region, pts = False, []
    for line in open(path, encoding='latin-1'):
        line = line.strip()
        m = re.match(r'%FSLAX(\d)(\d)Y\d\d\*%', line)
        if m:
            scale = 10 ** -int(m.group(2))
        m = re.match(r'%ADD(\d+)([A-Za-z]+),?([^*]*)\*%', line)
        if m:
            apertures[m.group(1)] = (m.group(2), [float(v) for v in m.group(3).split('X') if v])
            continue
        m = re.match(r'^D(\d+)\*$', line)
        if m and int(m.group(1)) >= 10:
            current = m.group(1)
            continue
        if line == 'G36*':
            region, pts = True, []
            continue
        if line == 'G37*':
            # A region is a footprint's filled graphic or a zone on the layer, never a pad, which KiCad
            # flashes. Glasgow draws strips of mask beside U1's exposed pad this way.
            region = False
            continue
        m = re.match(r'^(?:X(-?\d+))?(?:Y(-?\d+))?D0?([123])\*$', line)
        if not m:
            continue
        if m.group(1) is not None:
            x = int(m.group(1)) * scale
        if m.group(2) is not None:
            y = int(m.group(2)) * scale
        if region:
            pts.append((x, y))
        elif m.group(3) == '3' and current in apertures:
            b = box(*apertures[current])
            if b is None:
                raise SystemExit(f'{path}: aperture {apertures[current][0]} has no box here; teach box() its shape')
            rows.append((layer, x, y, b[0], b[1]))

print(f'# KiCad {version}: kicad-cli pcb export gerbers of {source}; mm, agni board frame (Y up). Regenerate with hack/kicad_mask_oracle.sh.')
for r in sorted(rows):
    print('window\t%s\t%.6f\t%.6f\t%.6f\t%.6f' % r)
PY
  echo "wrote core/render/testdata/$name.kicadmask.tsv ($(grep -c '^window' "$root/core/render/testdata/$name.kicadmask.tsv") windows)"
done

# The openings and vias boards as kicad-cli exports them to IPC-2581, and the vias board as an
# ODB++ job, which the window tests read and hold to the same plots (agni issue 2231).
for name in openings vias; do
  rm -rf "$tmp/d"; mkdir "$tmp/d"; cp "$root/core/render/testdata/$name.kicad_pcb" "$tmp/d/"
  "$cli" pcb export ipc2581 --version C --units mm -o "$tmp/d/$name.xml" "$tmp/d/$name.kicad_pcb" >/dev/null 2>&1
  cp "$tmp/d/$name.xml" "$root/core/render/testdata/$name.ipc2581.xml"
  echo "wrote core/render/testdata/$name.ipc2581.xml"
done
rm -rf "$tmp/d"; mkdir "$tmp/d"; cp "$root/core/render/testdata/vias.kicad_pcb" "$tmp/d/"
"$cli" pcb export odb -o "$tmp/d/vias.zip" "$tmp/d/vias.kicad_pcb" >/dev/null 2>&1
rm -rf "$root/core/render/testdata/vias.odb"; mkdir "$root/core/render/testdata/vias.odb"
unzip -q "$tmp/d/vias.zip" -d "$root/core/render/testdata/vias.odb"
echo "wrote core/render/testdata/vias.odb"
