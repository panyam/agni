#!/usr/bin/env bash
# Seeds an agni server from agni-samples' team/team.seed (agni issue 2471), the way a team's engineers
# would push their boards: a project per project title, a series per series title, and each design
# folder pushed as the series' next revision, oldest first.
#
#   deploy/team/seed.sh                 every line of the manifest
#   deploy/team/seed.sh <design folder> only the lines naming that folder, such as boards/hackrf-one
#
# AGNI is the CLI, AGNIDS the datasheet service's CLI, REMOTE the server, SAMPLES_DIR the
# agni-samples checkout and SEED_DIR where the copies go, and DS_URL where the datasheet workbench's
# API answers, when the datasheet side is up. AGNI_TOKEN and AGNI_CA_FILE reach the CLI as they are. A push writes
# `series:` into the folder's design.yaml, so seeding pushes a copy and never changes agni-samples. A line naming a
# project folder copies its project.yaml beside the design's copy and points the copy's design.yaml
# at it with `extends`, so push keeps the project's sections as resources and a rule set. The project checks
# under that rule set from its first push on, so its later revisions are prepared under it. Files in
# team/overlay/<design folder>/ go into the copy too, and an overlay design.yaml is appended to the
# copy's own, as Glasgow revC3's BOM is added.
set -euo pipefail

agni=${AGNI:-bin/agni}
agnids=${AGNIDS:-bin/agnids}
remote=${REMOTE:?REMOTE names the server, such as https://localhost:9443}
samples=${SAMPLES_DIR:-../agni-samples}
seed=${SEED_DIR:?SEED_DIR names a folder for the copies}
only=${1:-}
manifest=$samples/team/team.seed

[ -f "$manifest" ] || { echo "no $manifest; set SAMPLES_DIR to an agni-samples checkout that has it" >&2; exit 1; }
samples=$(cd "$samples" && pwd)
mkdir -p "$seed"
# The overlay copy runs from inside the overlay folder, so a relative SEED_DIR would land there.
seed=$(cd "$seed" && pwd)

# slug turns a title into a folder name.
slug() { tr '[:upper:]' '[:lower:]' <<<"$1" | tr -cs 'a-z0-9' '-' | sed 's/^-//; s/-$//'; }
trim() { sed 's/^[[:space:]]*//; s/[[:space:]]*$//' <<<"$1"; }
# has <kind> <title> succeeds when the server holds a project or series by that title.
has() { "$agni" "$1" get "$2" --remote "$remote" >/dev/null 2>&1; }

# With the datasheet side up, agni-samples' team/corpus is published through the workbench first, as
# a team publishes a part's facts once for every board that places it (agni issue 2502). Each spec
# is saved as a draft, at the version a draft already saved for its MPN holds, and published. Then
# its index.yaml's rows are written as the corpus's listing.
ds_rpc() {
  curl -s -f ${AGNI_CA_FILE:+--cacert "$AGNI_CA_FILE"} -H "Authorization: Bearer ${AGNI_TOKEN:-}" \
    -H 'Content-Type: application/json' -d "$2" "$DS_URL/agni.v1.dsapi.DatasheetService/$1"
}
if [ -n "${DS_URL:-}" ] && [ -d "$samples/team/corpus" ]; then
  published=0
  for f in "$samples"/team/corpus/*.textproto; do
    [ -e "$f" ] || continue
    mpn=$(sed -n 's/^mpn:[[:space:]]*"\(.*\)"/\1/p' "$f" | head -1)
    [ -n "$mpn" ] || { echo "$f names no mpn" >&2; exit 1; }
    spec=$("$agni" params "$mpn" --datasheets "$samples/team/corpus" --format json 2>/dev/null) || { echo "agni params couldn't read $f" >&2; exit 1; }
    version=$(ds_rpc GetDraft "{\"mpn\":\"$mpn\"}" 2>/dev/null | jq -r '.draft.version // ""' || true)
    ds_rpc SaveDraft "{\"draft\":{\"mpn\":\"$mpn\",\"spec\":$spec},\"baseVersion\":\"$version\"}" >/dev/null ||
      { echo "the workbench didn't save the draft for $mpn" >&2; exit 1; }
    # A refusal comes back as a reason with a 200, so the answer is read rather than its status.
    answer=$(ds_rpc PublishDraft "{\"mpn\":\"$mpn\"}") || { echo "the workbench didn't publish $mpn" >&2; exit 1; }
    if reason=$(jq -re '.reason // empty' <<<"$answer"); then
      echo "the workbench refused to publish $mpn: $reason" >&2
      exit 1
    fi
    published=$((published + 1))
  done
  echo "published $published spec(s) from $samples/team/corpus through $DS_URL"
  # The listing names each part's datasheet, so a part with no spec reads as waiting for a person
  # with its sheet named (agni issue 2516).
  if [ -f "$samples/team/corpus/index.yaml" ]; then
    rows=$("$agnids" params listing "$samples/team/corpus/index.yaml") ||
      { echo "agnids params listing couldn't read $samples/team/corpus/index.yaml" >&2; exit 1; }
    listed=$(ds_rpc PutListing "$rows") ||
      { echo "the workbench didn't take $samples/team/corpus/index.yaml" >&2; exit 1; }
    echo "listed $(jq -r '.documents' <<<"$listed") datasheet(s) from $samples/team/corpus/index.yaml"
  fi
fi

pushed=0
seen=$seed/.projects
: >"$seen"
while IFS="|" read -r project config series folder <&3; do
  project=$(trim "$project")
  case $project in '' | '#'*) continue ;; esac
  config=$(trim "$config") series=$(trim "$series") folder=$(trim "$folder")
  [ -z "$only" ] || [ "$folder" = "${only%/}" ] || continue
  [ -d "$samples/$folder" ] || { echo "$manifest names $folder, which isn't in $samples" >&2; exit 1; }

  if ! has projects "$project"; then
    "$agni" projects create --title "$project" --remote "$remote"
  fi
  if ! has series "$series"; then
    "$agni" series create --title "$series" --project "$project" --remote "$remote"
  fi

  work=$seed/$(slug "$project")
  copy=$work/$(basename "$folder")
  rm -rf "$copy"
  mkdir -p "$work"
  cp -R "$samples/$folder" "$copy"
  overlay=$samples/team/overlay/$folder
  if [ -d "$overlay" ]; then
    (cd "$overlay" && find . -type f ! -path ./design.yaml -exec sh -c 'mkdir -p "$(dirname "$1/$2")" && cp "$2" "$1/$2"' _ "$copy" {} \;)
    [ ! -f "$overlay/design.yaml" ] || { echo; cat "$overlay/design.yaml"; } >>"$copy/design.yaml"
  fi
  args=(--series "$series" --yes --append --remote "$remote")
  if [ "$config" != - ]; then
    # The project's own folders, such as params/, profiles/ and queries/, go beside its project.yaml.
    rm -rf "$work/project.yaml" && cp -R "$samples/$config/." "$work/"
    printf '\nextends: ../project.yaml\n' >>"$copy/design.yaml"
  else
    args+=(--no-project)
  fi
  # A push that fails, such as on a bucket that drops an upload, is tried twice more, as an engineer
  # would push again. Pushing the same files twice appends one revision.
  for try in 1 2 3; do
    "$agni" designs push "$copy" "${args[@]}" && break
    [ "$try" = 3 ] && { echo "pushing $folder failed three times" >&2; exit 1; }
    echo "pushing $folder failed; trying again" >&2
    sleep 5
  done
  pushed=$((pushed + 1))
  # A project.yaml's push keeps a rule set under the project.yaml's name. The project checks under it
  # by default from its first push on, so a check of any of its designs by name applies its rules.
  if [ "$config" != - ] && ! grep -qxF "$project" "$seen"; then
    name=$(sed -n 's/^name:[[:space:]]*//p' "$samples/$config/project.yaml" | head -1)
    "$agni" projects rulesets "$project" "$name" --remote "$remote" </dev/null >/dev/null
    printf '%s\n' "$project" >>"$seen"
  fi
done 3<"$manifest"

[ "$pushed" -gt 0 ] || { echo "$manifest names no design folder ${only:-at all}" >&2; exit 1; }

# The server prepares each revision's parts after its push. A serve replica answers only for a
# prepared design, so seeding waits until nothing is queued or running, as an engineer would wait
# before checking a design.
for _ in $(seq 1 300); do
  [ -z "$("$agni" operations list --state queued --remote "$remote")$("$agni" operations list --state running --remote "$remote")" ] && break
  sleep 2
done
failed=$("$agni" operations list --state failed --remote "$remote" | grep -c '^operations/' || true)
[ "$failed" = 0 ] || echo "note: $failed operation(s) failed; agni operations list --state failed --remote $remote names them" >&2
echo "pushed $pushed folder(s) from $manifest"
