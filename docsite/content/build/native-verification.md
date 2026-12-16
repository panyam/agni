---
title: "Native verification"
description: "Check a reader and its renderers against the format's own EDA tool, used as an independent oracle."
---

Agni's SVG and WebGL renderers are checked against each format's own tool, used as an independent
oracle.

## The commands

- `agni native render <file> [-o out.svg] [--page N]` renders a design to SVG with its native
  tool. Compare it with `agni render <file>`.
- `agni native open <file> [--print]` opens a design in its native GUI. `--print` shows the launch
  command instead.

{{ includeFile "figures/build-native-verification-dispatch.svg" }}

The CLI does not require `--enable-native`. That `serve` allowlist guards a shared server from
shelling out on a request.

## Tools by format

<div style="overflow-x:auto">

| Format (extension) | Native tool | macOS install | native render | native open |
|---|---|---|---|---|
| KiCad schematic (`.kicad_sch`, `.kicad_pro`) | `kicad-cli` (+ KiCad.app) | `brew install --cask kicad` | yes (per page) | yes (`open -a KiCad`) |
| KiCad board (`.kicad_pcb`) | `kicad-cli` | (same) | yes (F.Cu/B.Cu/Edge.Cuts overview) | yes |
| xschem (`.sch`) | `xschem` | Linux/X11, on macOS via Docker + XQuartz | yes | yes (X11) |
| gEDA / Lepton (`.sch`) | `lepton-cli` (render), `lepton-schematic` (GUI) | Linux, on macOS via Docker | yes | yes (X11) |
| EDIF (`.edn`, `.edf`, `.edif`, `.eds`) | none open | | no | no |
| IPC-2581 (`.xml`, `.cvg`) | none free on macOS | web visualizer (below) | no | no |
| ODB++ (directory, or any archive of one) | none to view it; `kicad-cli` writes it | web visualizer / VM | no | no |
| Cadence Allegro board (`.brd`) | Allegro (licensed, Windows); its films render in `gerbv` | `gerbv` via the `natup` image | films only | no |
| Altium Designer board (`.PcbDoc`) | Altium (licensed, Windows) | none | no | no |

</div>

`kicad-cli` is the only native renderer that runs first-class on macOS. Run xschem and Lepton under
Docker with XQuartz, or on a Linux box.

## What the tools are run as

Agni runs these exact invocations into a temp dir under a timeout.

- A KiCad schematic runs `kicad-cli sch export svg --pages N --output DIR file`
- A KiCad board runs `kicad-cli pcb export svg --mode-single --layers F.Cu,B.Cu,Edge.Cuts --output OUT.svg file`
- xschem runs `xschem --no_x --quit --svg file`, which writes `plot.svg` in the working directory.
- Lepton runs `lepton-cli export -o OUT.svg file`

## The X11 tools over Docker and SSH

{{ includeFile "figures/native-tool-container.svg" }}

`Dockerfile.nattools` builds the tool host. The Makefile runs it with `natup`, `natdown` and
`natlogs`, and drives it with `natrender` and `natopen`. `natup` bind-mounts the folders in
`NATIVE_DOCKER_MOUNTS`, and the other two take paths inside the container.

```
make natup NATIVE_DOCKER_MOUNTS="-v $HOME/boards:/boards"   # sshd container up
make natrender FILE=/boards/amp/amp.sch OUT=/boards/amp.svg  # paths inside the container
make natopen  FILE=/boards/amp/amp.sch                       # GUI via XQuartz
make natdown
```

These run `ssh -p 2222 agni@localhost agni native render /boards/... -o /boards/...` and
`ssh -X ... agni native open /boards/...`, which work anywhere.

- `natopen` needs XQuartz running (`brew install --cask xquartz`, then launch it) and a `DISPLAY`
  set in the shell. Smoke test the forwarding with
  `ssh -X -p 2222 -o SetEnv=LC_ALL=C.UTF-8 agni@localhost xeyes`. A pair of eyes should appear.
- `agni native open` blocks until the window closes, so keep the `ssh -X` tunnel open.
- `LC_ALL=C.UTF-8` is forced over ssh. Lepton's guile front end aborts on an unavailable forwarded
  locale, and the slim image has none.
- `xschem` 3.4.4 and `lepton-eda` 1.9.18 come from Debian trixie apt. Bookworm's xschem 2.8.1
  segfaulted netlisting headless (agni issue 2109).
- xschem 3.4.4 netlists with `xschem -n -s -f -q --no_x -r -o DIR file`, which wrote
  `readers/xschem/testdata/hier.xschem.spice`.

## Verifying formats with no native renderer

Each board format without a free native tool is held to a ground truth from another source.

<div style="overflow-x:auto">

| Format | Oracle | Held by |
|---|---|---|
| IPC-2581 | placements and copper pad lands sit on independent channels, so each pin's distance to its pad is a ground truth inside the file | the pinned placement geometry |
| any board with a KiCad equivalent | `kicad-cli pcb drc` counts | the cross-checked board DRC counts |
| ODB++ | KiCad 9's `kicad-cli pcb export odb` of the same board | `TestODBReadsAsItsKiCadSource`, `make odb-oracle` |
| ODB++ from another producer | that producer's own job, read against itself | foxBMS's Altium-written jobs in the gate |
| Allegro (`.brd`) | Allegro's ASCII extract and photoplot films of the same board | `e2e_allegro_test.go`, `TestAllegroCopperMatchesItsFilms` |
| Altium (`.PcbDoc`) | Altium's ODB++ export of the same board | `TestAltiumPcbDocMatchesItsODBExport` |

</div>

{{ includeFile "figures/build-native-verification-odb-pair.svg" }}

- ODB++. `make odb-fixtures` regenerates the fixtures. `AGNI_ODB_PAIRS=board.kicad_pcb=job_dir`
  adds a board of your own. The cross-check found three KiCad board reader faults (agni issues 1260
  and 1261). It cannot show another producer's dialect.
- Allegro. The ASCII extract (`cds2f_<board>.txt`) carries every placement, pin, via and track
  width. The films carry each copper layer as Cadence's plotter draws it. The test draws both sides
  into a 1-mil bitmap (`internal/copperraster`) and scores their overlap.
- The Go rasteriser was checked once against `gerbv` from the `natup` image, and the two agreed to
  within a pixel on every film. `gerbv` caps its export window, so that check ran at 500 dpi. It
  refuses a negative `--origin`, so each film was shifted with its own `%OF` statement and drawn
  from `0;0`.
- Altium. The test compares parts, the pin-to-net partition, placements, every pad's board
  position, vias and track widths on all five foxBMS boards. The export drops mechanical and
  graphical parts. It writes the drilled pad of a dropped part as a via. It merges pads of one part
  that share a name. The test allows for each.
- A via on no net has no `eda/data` subnet in Altium's export. agni's ODB++ reader therefore also
  reads a drill hit whose `.drill` attribute says via when no subnet claims it.
- The five boards only place bottom parts at 180 degrees, so a unit test holds every pad of a part
  at any angle and side to its stored board position.
- For a visual pass, Eurocircuits PCB Visualizer or the BoardUI parser renders the same file. For
  pixel truth, run the Siemens ODB++ Viewer or an IPC-2581 viewer in a VM.
