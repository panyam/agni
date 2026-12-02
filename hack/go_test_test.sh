#!/bin/sh
# Holds hack/go_test.sh's shard plan to running every test exactly once, with the two slowest tests
# on different shards as the control that the weights are read.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
grep -v '^#' "$here/cmd_agni_test_weights.txt" | awk 'NR <= 2 { print $1 }' >"$t/slow"
[ "$(wc -l <"$t/slow")" -eq 2 ] || { echo "FAIL: cmd_agni_test_weights.txt names fewer than two tests" >&2; exit 1; }
{ cat "$t/slow"; for i in $(seq 1 40); do echo "TestUnweighed$i"; done; echo ExampleOne; echo FuzzTwo; } >"$t/names"
"$here/go_test.sh" --plan 3 <"$t/names" >"$t/plan"
if [ "$(cut -f2 "$t/plan" | sort)" != "$(sort "$t/names")" ]; then
	echo "FAIL: the plan does not hold every name exactly once" >&2; exit 1
fi
if cut -f1 "$t/plan" | grep -qvE '^[012]$'; then
	echo "FAIL: the plan names a shard outside 0..2" >&2; exit 1
fi
a=$(grep -F "	$(sed -n 1p "$t/slow")" "$t/plan" | cut -f1)
b=$(grep -F "	$(sed -n 2p "$t/slow")" "$t/plan" | cut -f1)
[ "$a" != "$b" ] || { echo "FAIL: the two slowest tests share shard $a" >&2; exit 1; }
echo "ok   go_test.sh plans each of 44 tests onto one of 3 shards, the two slowest apart"
for pair in 1:1 3:1 4:1 7:1 8:2 12:3 18:4 64:4; do
	got=$("$here/go_test.sh" --shards-for "${pair%%:*}") || got="error"
	[ "$got" = "${pair##*:}" ] || { echo "FAIL: $got shards for ${pair%%:*} cores; want ${pair##*:}" >&2; exit 1; }
done
echo "ok   go_test.sh runs one cmd/agni process per 4 cores, from 1 to 4"
