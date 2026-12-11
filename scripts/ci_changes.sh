#!/usr/bin/env bash
# ci_changes.sh decides whether a PR push needs ci.yml's heavy jobs (agni issue 2392). It writes
# heavy=true or heavy=false to $GITHUB_OUTPUT, and prints its reason.
#
# A push that changes only the exercises' scripts, or the files ci.yml's paths-ignore already skips,
# runs scan alone, since nothing else reads them: the kind exercises run by hand. It does that only
# when the PR's previous push ran ci.yml green, so a skip never hides a failure. Anything it can't
# tell runs everything: a push to main, a PR's first push, a force-push, a previous run that failed
# or was cancelled, or a GitHub API error.
#
# It reads GITHUB_EVENT_NAME, GITHUB_REPOSITORY and GH_TOKEN, and BEFORE and AFTER, the PR's head
# before and after the push, which ci.yml passes from the event.
set -uo pipefail

out=${GITHUB_OUTPUT:-/dev/stdout}
decide() {
  echo "ci-changes: heavy=$1: $2"
  echo "heavy=$1" >>"$out"
  exit 0
}

[ "${GITHUB_EVENT_NAME:-}" = pull_request ] || decide true "not a pull request push"
before=${BEFORE:-}
after=${AFTER:-}
case "$before" in "" | 0000000000000000000000000000000000000000) decide true "the PR's first push" ;; esac
git cat-file -e "$before^{commit}" 2>/dev/null || decide true "the previous head $before isn't in this checkout, as after a force-push"
git merge-base --is-ancestor "$before" "$after" 2>/dev/null || decide true "the push rewrote history"

files=$(git diff --name-only "$before" "$after") || decide true "git diff failed"
[ -n "$files" ] || decide true "the push changed no files"
while IFS= read -r f; do
  case "$f" in
    exercises/*) ;;
    README.md | CHANGELOG.md | NEXTSTEPS.md | CODE_OF_CONDUCT.md | SECURITY.md | RELEASES/*) ;;
    *) decide true "$f changed" ;;
  esac
done <<<"$files"

conclusion=$(gh api "repos/$GITHUB_REPOSITORY/actions/runs?head_sha=$before&event=pull_request" \
  -q '[.workflow_runs[] | select(.name == "ci")][0].conclusion' 2>/dev/null) || decide true "the GitHub API didn't answer"
[ "$conclusion" = success ] || decide true "ci on the previous head $before ended '$conclusion', not success"
decide false "only exercises/ and docs changed since $before, whose ci run passed"
