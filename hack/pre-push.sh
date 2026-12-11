#!/usr/bin/env bash
# `make prepush`, which local-ci's pre-push hook runs while the repo's CI runs on GitHub (`make hooks`
# installs the hook; agni issue 1147). It runs the browser suite, the part of the gate a layout break
# shows up in, before the push leaves the machine. CI runs the same suite on every push, so this only
# moves the answer earlier. Skip it once with `git push --no-verify`, or for a while with
# AGNI_SKIP_PREPUSH=1.
set -euo pipefail

if [ -n "${AGNI_SKIP_PREPUSH:-}" ]; then
	echo "pre-push: AGNI_SKIP_PREPUSH is set, not running the browser suite"
	exit 0
fi

echo "pre-push: running make browser-test (skip with git push --no-verify)"
exec make -C "$(git rev-parse --show-toplevel)" browser-test
