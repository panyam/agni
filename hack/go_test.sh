#!/usr/bin/env bash
# Runs the module's Go tests, with cmd/agni's tests split across TEST_SHARDS processes (agni issue
# 2049). cmd/agni runs the CLI in-process, and the CLI keeps per-run state in package globals and the
# environment, so its tests cannot run in parallel inside one process. Each shard is its own process
# with its own globals and environment. The other packages run beside the shards in one `go test`.
#
#   hack/go_test.sh [go test flags...]     run everything; extra flags go to every go test
#   hack/go_test.sh --plan N < names       print "shard<TAB>name" for N shards, one name per line
#   hack/go_test.sh --weigh < go-test.json print the weights file from `go test -json` output
#   hack/go_test.sh --shards-for N         print the default shard count for N cores
#
# STABLE_MTIMES=1, which scripts/ci.sh sets on CI, first runs hack/stable_mtimes.py --untracked.
#
# GO_TEST_PKGS names the packages to test, ./... when unset. hack/test_stores.sh sets it to the store
# packages, so a backend's cmd/agni run is sharded too (agni issue 2054). cmd/agni shards only when the
# list holds it.
#
# hack/cmd_agni_test_weights.txt names the slow tests and their seconds, so the packing spreads them.
# A test missing from it counts as 0.05 s. A stale file only unbalances the shards, and
# `make test-weights` rewrites it. TEST_SHARDS defaults to one process per 4 cores, from 1 to 4, and
# TEST_SHARDS=1 runs `go test ./...` as one command.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
weights="$here/cmd_agni_test_weights.txt"
GO=${GO:-go}

# plan packs the names on stdin into $1 shards, slowest first, each onto the lightest shard so far.
plan() {
	awk -v n="$1" -v wf="$weights" '
		BEGIN { while ((getline l < wf) > 0) if (l !~ /^#/ && split(l, f, " ") == 2) w[f[1]] = f[2] }
		NF { names[++k] = $1; t[$1] = ($1 in w) ? w[$1] : 0.05 }
		END {
			for (i = 1; i <= k; i++) for (j = i + 1; j <= k; j++)
				if (t[names[j]] > t[names[i]] || (t[names[j]] == t[names[i]] && names[j] < names[i])) { x = names[i]; names[i] = names[j]; names[j] = x }
			for (s = 0; s < n; s++) load[s] = 0
			for (i = 1; i <= k; i++) {
				b = 0
				for (s = 1; s < n; s++) if (load[s] < load[b]) b = s
				load[b] += t[names[i]]
				print b "\t" names[i]
			}
		}'
}

# weigh reads `go test -json` on stdin and prints "name seconds" for each top-level test that took
# 0.2 s or more, slowest first.
weigh() {
	echo "# cmd/agni tests that take 0.2 s or more, read by hack/go_test.sh. make test-weights rewrites it."
	grep -E '"Action":"(pass|fail)"' | grep -E '"Test":"[^"/]+"' |
		sed -E 's/.*"Test":"([^"]+)".*"Elapsed":([0-9.]+).*/\1 \2/' |
		awk '$2 >= 0.2' | sort -k2,2nr -k1,1
}

# shards_for prints how many cmd/agni processes suit $1 cores: one per 4 cores, from 1 to 4. On a
# 4-core CI runner the other packages already fill every core, and four shards slowed the Go tests
# from 2m43s to 3m52s (agni issue 2058).
shards_for() {
	n=$(($1 / 4))
	[ "$n" -ge 1 ] || n=1
	[ "$n" -le 4 ] || n=4
	echo "$n"
}

case "${1:-}" in
--shards-for)
	shards_for "$2"
	exit
	;;
--plan)
	plan "$2"
	exit
	;;
--weigh)
	weigh
	exit
	;;
esac

# On CI the tree's mtimes come from content, as go test's cache compares the files a test opened by
# size and mtime (agni issue 2544). This runs after the build steps make runs first, which copy
# samples into testdata and rebuild web bundles with fresh mtimes.
if [ -n "${STABLE_MTIMES:-}" ]; then
	python3 -I "$here/stable_mtimes.py" --untracked "$here/.."
fi

shards=${TEST_SHARDS:-$(shards_for "$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 1)")}
pkgs=${GO_TEST_PKGS:-./...}
cmdpkg=$($GO list ./cmd/agni) || exit 1
# shellcheck disable=SC2086 # $pkgs is a list of package patterns
listed=$($GO list $pkgs) || exit 1
if [ "$shards" -le 1 ] || ! grep -qxF "$cmdpkg" <<<"$listed"; then
	# shellcheck disable=SC2086
	exec $GO test "$@" $pkgs
fi
others=$(printf '%s\n' "$listed" | grep -vxF "$cmdpkg")
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

# The test names, examples and fuzz seeds that `go test` runs in cmd/agni.
if ! $GO test -list . ./cmd/agni >"$out/list" 2>&1; then
	cat "$out/list"
	exit 1
fi
grep -E '^(Test|Example|Fuzz)' "$out/list" | plan "$shards" >"$out/plan"
if [ "$(wc -l <"$out/plan")" -eq 0 ]; then
	echo "go_test.sh: listed no tests in ./cmd/agni" >&2
	exit 1
fi

pids=()
if [ -n "$others" ]; then
	# shellcheck disable=SC2086 # $others is a list of package paths
	$GO test "$@" $others >"$out/others" 2>&1 &
	pids+=($!)
fi
for ((s = 0; s < shards; s++)); do
	re=$(awk -F'\t' -v s="$s" '$1 == s { printf "%s%s", (n++ ? "|" : ""), $2 }' "$out/plan")
	[ -n "$re" ] || continue
	$GO test "$@" -run "^($re)\$" ./cmd/agni >"$out/shard$s" 2>&1 &
	pids+=($!)
done

status=0
for p in "${pids[@]}"; do
	wait "$p" || status=1
done
if [ -f "$out/others" ]; then cat "$out/others"; fi
for ((s = 0; s < shards; s++)); do
	[ -f "$out/shard$s" ] || continue
	echo "# ./cmd/agni shard $((s + 1)) of $shards"
	cat "$out/shard$s"
done
exit $status
