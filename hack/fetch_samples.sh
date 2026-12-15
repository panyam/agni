#!/usr/bin/env bash
# Fetch pinned board corpora from the agni-samples release into tools/samples/.
#
# Usage: hack/fetch_samples.sh <artifact> [<artifact> ...]
#   artifacts: tutorial-board (schematics, one board) | oracle-corpus (both views, every board)
#              | odb-altium (Altium-written ODB++ jobs) | odb-kicad (kicad-cli's ODB++ export of each board)
#              | allegro (Allegro boards with an extract Allegro wrote from each)
#              | altium (the foxBMS boards as Altium saved them)
#              | cadence-exports (Allegro's ODB++ jobs, an Allegro IPC-2581 and its ODB++X twin, an OrCAD EDIF)
#              | kicad-models (KiCad's 3D models the boards name, stamped, so fetch_remote downloads none)
#              | remote-boards (remote/remote.pin alone; the boards it names come from their publishers)
#              | revisions (later revisions of the boards, both views, for comparing two; agni issue 1559)
#
# remote-boards carries no boards, because this corpus may not redistribute them. After it lands,
# hack/fetch_remote.sh fetches each board its pin names from the publisher's own repo, through a
# cache keyed on sha256 in ~/.cache/agni/samples, into tools/samples/remote/ (agni issue 1446). It
# also fetches the 3D models every other remote/<name>.pin names, into remote/<name>/.
#
# EVERY failure path here exits non-zero. That is the whole design. A test that reads a board which
# quietly failed to download does not fail, it passes over an empty set, and
# docsite/content/build/the-gate.md already catalogues what that costs. There is deliberately no
# offline escape hatch and no skip-if-absent: if the corpus cannot be fetched, the gate is red.
set -euo pipefail
# Git Bash on Windows has sha256sum and no shasum (agni issue 1595).
command -v shasum >/dev/null || shasum() { shift 2; sha256sum "$@"; }

root=$(cd "$(dirname "$0")/.." && pwd)
pin="$root/hack/samples.pin"
dest="$root/tools/samples"
repo=panyam/agni-samples

[ $# -gt 0 ] || { echo "fetch_samples: name at least one artifact" >&2; exit 2; }
[ -f "$pin" ] || { echo "fetch_samples: missing $pin" >&2; exit 1; }

version=$(awk '$1=="VERSION"{print $2}' "$pin")
[ -n "$version" ] || { echo "fetch_samples: no VERSION in $pin" >&2; exit 1; }

# One stamp PER ARTIFACT, hashed from the pin file, so the targets compose. A single stamp over the
# requested set made `make samples` and `make samples-oracle` alternate: each wiped what the other
# fetched, so the gate silently removed the corpus the cross-view test needs and that test skipped
# every run (agni issue 591).
pin_hash=$(shasum -a 256 < "$pin" | cut -d' ' -f1)
needed=()
for name in "$@"; do
  stamp="$dest/.stamp-$name"
  if [ -f "$stamp" ] && [ "$(cat "$stamp")" = "$pin_hash" ]; then
    continue
  fi
  needed+=("$name")
done
# The remote boards are fetched on every run that names remote-boards, even when its tarball is
# current, so a board deleted from tools/samples/remote/ comes back from the cache.
fetch_remote() {
  for name in "$@"; do
    [ "$name" = remote-boards ] || continue
    "$root/hack/fetch_remote.sh" "$dest/remote/remote.pin" "$dest/remote"
    # Every other pin names 3D models the boards' parts take their heights from, such as KiCad's or
    # Antmicro's (agni issues 1652 and 1687). Each goes into remote/<pin's name>/.
    for pin in "$dest"/remote/*.pin; do
      [ "$pin" = "$dest/remote/remote.pin" ] && continue
      "$root/hack/fetch_remote.sh" "$pin" "${pin%.pin}"
    done
  done
}

if [ ${#needed[@]} -eq 0 ]; then
  fetch_remote "$@"
  exit 0
fi

command -v curl >/dev/null || { echo "fetch_samples: curl not found" >&2; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# Download and verify EVERY artifact before touching what is already on disk. Doing it the other way
# round means a network blip or a bad checksum leaves the tree with no corpus at all, so a transient
# failure costs the working copy someone already had.
files=()
for name in "${needed[@]}"; do
  want=$(awk -v n="$name" '$2==n{print $1}' "$pin")
  [ -n "$want" ] || { echo "fetch_samples: '$name' is not pinned in $pin" >&2; exit 1; }

  file="$name-$version.tar.gz"
  url="https://github.com/$repo/releases/download/$version/$file"
  echo "fetch_samples: $file"
  # --retry-all-errors also retries a transfer cut off part way, which plain --retry does not, and a
  # release asset fresh off its upload is served slowly enough for that to happen (agni 1350).
  # A stalled transfer errors after a minute under 1 KB/s rather than holding the job, as
  # fetch_remote.sh's does (agni issue 1715).
  curl -sSfL --retry 5 --retry-delay 3 --retry-all-errors \
    --connect-timeout 30 --speed-limit 1024 --speed-time 60 -o "$tmp/$file" "$url" || {
    echo "fetch_samples: download failed: $url" >&2; exit 1; }

  got=$(shasum -a 256 "$tmp/$file" | cut -d' ' -f1)
  if [ "$got" != "$want" ]; then
    echo "fetch_samples: CHECKSUM MISMATCH for $file" >&2
    echo "  pinned:   $want" >&2
    echo "  received: $got" >&2
    echo "  The release artifact changed, or the download was corrupted. Do NOT update the pin to" >&2
    echo "  match without establishing why it moved: a published artifact is meant to be immutable." >&2
    exit 1
  fi
  files+=("$file")
done

# Everything verified. Extract into a staging tree first, so a failure part way through does not
# leave a half-populated corpus that looks fetched.
staged="$tmp/staged"
mkdir -p "$staged"
for file in "${files[@]}"; do
  tar -xzf "$tmp/$file" -C "$staged" || { echo "fetch_samples: extract failed: $file" >&2; exit 1; }
done

# A tarball that extracts to nothing is the silent-skip failure wearing a green hat. An ODB++ job
# carries no schematic, so a job folder's matrix file or a packed job counts as the design fetched.
if [ -z "$(find "$staged" \( -name '*.kicad_sch' -o -path '*/matrix/matrix' -o -name '*.tgz' -o -name '*.zip' -o -path '*/remote/remote.pin' \) -print -quit)" ]; then
  echo "fetch_samples: extracted no schematics or ODB++ jobs from ${files[*]}" >&2
  exit 1
fi

# Merge rather than replace, so an artifact this run did not ask for survives. cp -R of the staging
# tree's CONTENTS overwrites the files an artifact owns and leaves every other tree alone.
mkdir -p "$dest"
cp -R "$staged"/. "$dest"/
for name in "${needed[@]}"; do
  echo "$pin_hash" > "$dest/.stamp-$name"
done

fetch_remote "$@"
