#!/usr/bin/env bash
# ci_changes.sh picks the ci.yml groups and Go packages a push needs, with ciaffected and
# ci/affected.yaml (agni issue 2544). It writes all=, <group>=true|false, go_pkgs= and
# go_pkgs_datasheet= to $GITHUB_OUTPUT, and prints each choice with its reason.
#
# A pull request from a branch of this repo diffs its head against BASE, the PR's base commit. A push
# to main or to a merge-queue batch, and a pull request from a fork, select everything. Run it
# locally as `make ci-changes BASE=origin/main`.
#
# It reads BASE, FORK and CIAFFECTED_VERSION, which the Makefile and ci.yml pass.
set -uo pipefail

args=(--config ci/affected.yaml)
[ -z "${GITHUB_OUTPUT:-}" ] || args+=(--github-output "$GITHUB_OUTPUT")
if [ -n "${BASE:-}" ] && [ "${FORK:-false}" != true ]; then
  args+=(--base "$BASE")
else
  args+=(--all)
fi
exec go run "github.com/panyam/devloop/cmd/ciaffected@${CIAFFECTED_VERSION:?the Makefile sets it}" "${args[@]}"
