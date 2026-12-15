#!/usr/bin/env bash
# Publishes PartSpec files to a server's datasheet workbench, as a team publishes a part's facts once
# for every board that places it. Each spec is saved as a draft, at the version a draft already saved
# for its MPN holds, then published. Publishing the same spec again changes no fact, and moves the
# corpus generation, so serving pods read it again.
#
#   deploy/team/publish_specs.sh <spec.textproto>...
#   deploy/team/publish_specs.sh examples/jetson-project/params/*.textproto
#
# DS_URL is where the workbench's API answers, such as https://agni.example.com/datasheets/api.
# AGNI_TOKEN is a token whose principal may publish, and AGNI_CA_FILE a CA bundle for a private CA.
# AGNI is the CLI, which reads each file into the JSON the workbench takes.
set -euo pipefail

agni=${AGNI:-bin/agni}
ds=${DS_URL:?DS_URL names the workbench API, such as https://agni.example.com/datasheets/api}
[ $# -gt 0 ] || { echo "usage: $0 <spec.textproto>..." >&2; exit 2; }
command -v jq >/dev/null || { echo "publish_specs.sh needs jq" >&2; exit 1; }
[ -x "$agni" ] || { echo "no agni at $agni; run make agni, or set AGNI" >&2; exit 1; }

rpc() {
  curl -s -f ${AGNI_CA_FILE:+--cacert "$AGNI_CA_FILE"} -H "Authorization: Bearer ${AGNI_TOKEN:-}" \
    -H 'Content-Type: application/json' -d "$2" "$ds/agni.v1.dsapi.DatasheetService/$1"
}

published=0
for f in "$@"; do
  [ -f "$f" ] || { echo "no file $f" >&2; exit 1; }
  mpn=$(sed -n 's/^mpn:[[:space:]]*"\(.*\)"/\1/p' "$f" | head -1)
  [ -n "$mpn" ] || { echo "$f names no mpn" >&2; exit 1; }
  # agni params reads the spec from its folder, so the folder is the corpus for this one read.
  spec=$("$agni" params "$mpn" --datasheets "$(cd "$(dirname "$f")" && pwd)" --format json 2>/dev/null) ||
    { echo "agni params couldn't read $f" >&2; exit 1; }
  version=$(rpc GetDraft "{\"mpn\":\"$mpn\"}" 2>/dev/null | jq -r '.draft.version // ""' || true)
  rpc SaveDraft "{\"draft\":{\"mpn\":\"$mpn\",\"spec\":$spec},\"baseVersion\":\"$version\"}" >/dev/null ||
    { echo "the workbench didn't save the draft for $mpn; check DS_URL and that the token may publish" >&2; exit 1; }
  # A refusal comes back as a reason with a 200, so the answer is read rather than its status.
  answer=$(rpc PublishDraft "{\"mpn\":\"$mpn\"}") || { echo "the workbench didn't publish $mpn" >&2; exit 1; }
  if reason=$(jq -re '.reason // empty' <<<"$answer"); then
    echo "the workbench refused to publish $mpn: $reason" >&2
    exit 1
  fi
  echo "published $mpn, generation $(jq -r '.generation // "?"' <<<"$answer")"
  published=$((published + 1))
done
echo "published $published spec(s) through $ds"
