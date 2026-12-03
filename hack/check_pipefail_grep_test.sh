#!/bin/sh
# Holds hack/check_pipefail_grep.sh to its refusal, with a file grep, a here-string, an || and a
# script without pipefail as controls.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
git -C "$t" init -q
cat >"$t/ok.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
ls >"$t/out.txt" && grep -q x "$t/out.txt"
grep -qx y <<<"$(ls)"
false || grep -q z /dev/null || true
# ls | grep -q commented
EOF
# The fixtures spell the pipe as $bar, so this file does not hold the pattern it tests for.
bar='|'
printf '#!/bin/sh\nls %s grep -q x\n' "$bar" >"$t/nopipefail.sh"
git -C "$t" add ok.sh nopipefail.sh
"$here/check_pipefail_grep.sh" "$t" >/dev/null || { echo "FAIL: a clean tree was refused" >&2; exit 1; }
printf '#!/usr/bin/env bash\nset -uo pipefail\nif ls %s grep -qi x; then :; fi\n' "$bar" >"$t/bad.sh"
git -C "$t" add bad.sh
if "$here/check_pipefail_grep.sh" "$t" >/dev/null 2>&1; then echo "FAIL: a pipe into grep -qi under pipefail passed" >&2; exit 1; fi
echo "ok   check_pipefail_grep refuses a pipe into grep -q under pipefail, and passes files, here-strings and ||"
