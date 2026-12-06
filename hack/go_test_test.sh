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

# GO_TEST_PKGS and hack/test_stores.sh, over a stub go that names its packages and fails a cmd/agni
# shard on the backend STUB_FAIL names (agni issue 2054). Setting the three service variables keeps
# test_stores.sh from starting Docker.
mkdir "$t/bin"
cat >"$t/bin/go" <<'STUB'
#!/bin/sh
cmd=$1; shift
case $cmd in
list) for a; do case $a in ./cmd/agni|./cmd/agni/...) echo github.com/panyam/agni/cmd/agni ;; *) echo "example.com/${a#./}" ;; esac; done ;;
test)
	case " $* " in *" -list "*) printf 'TestA\nTestB\nTestC\nok\n'; exit 0 ;; esac
	echo "${AGNI_TEST_RECORDS:-file} $*" >>"$STUB_LOG"
	case " $* " in *" -run "*) [ -n "${STUB_FAIL:-}" ] && [ "$STUB_FAIL" = "${AGNI_TEST_RECORDS:-}" ] && { echo "FAIL stub shard"; exit 1; } ;; esac
	echo "ok stub" ;;
esac
STUB
chmod +x "$t/bin/go"
export STUB_LOG="$t/calls" TEST_SHARDS=2
GO="$t/bin/go" GO_TEST_PKGS="./internal/records/... ./cmd/agni/..." "$here/go_test.sh" -count=1 >/dev/null
[ "$(grep -c -- '-run' "$t/calls")" -eq 2 ] || { echo "FAIL: GO_TEST_PKGS with cmd/agni ran $(grep -c -- '-run' "$t/calls") shards; want 2" >&2; exit 1; }
grep -q 'example.com/internal/records/\.\.\.' "$t/calls" || { echo "FAIL: GO_TEST_PKGS dropped its other package" >&2; exit 1; }
: >"$t/calls"
GO="$t/bin/go" GO_TEST_PKGS="./internal/records/..." "$here/go_test.sh" -count=1 >/dev/null
[ "$(cat "$t/calls")" = "file -count=1 ./internal/records/..." ] || { echo "FAIL: GO_TEST_PKGS without cmd/agni ran: $(cat "$t/calls")" >&2; exit 1; }
echo "ok   go_test.sh tests GO_TEST_PKGS, sharding cmd/agni only when the list holds it"
export AGNI_TEST_POSTGRES=postgres://stub DATASTORE_EMULATOR_HOST=stub AZURITE_BLOB_URL=http://stub TEST_STORE_JOBS=3
: >"$t/calls"
GO="$t/bin/go" "$here/test_stores.sh" >"$t/out" 2>&1 || { cat "$t/out" >&2; echo "FAIL: test_stores.sh failed with every stub test passing" >&2; exit 1; }
for b in sqlite postgres datastore; do
	[ "$(grep -c "^$b .*-run" "$t/calls")" -eq 2 ] || { echo "FAIL: test_stores.sh ran $(grep -c "^$b .*-run" "$t/calls") cmd/agni shards on $b; want 2" >&2; exit 1; }
done
[ "$(grep '^== ' "$t/out" | tr '\n' '|')" = "== store tests on sqlite|== store tests on postgres|== store tests on datastore|" ] ||
	{ echo "FAIL: test_stores.sh printed its backends out of order" >&2; exit 1; }
if STUB_FAIL=postgres GO="$t/bin/go" "$here/test_stores.sh" >"$t/out" 2>&1; then
	echo "FAIL: test_stores.sh passed with a postgres shard failing" >&2; exit 1
fi
echo "ok   test_stores.sh shards cmd/agni on all 3 backends at once, and fails when one shard fails"
