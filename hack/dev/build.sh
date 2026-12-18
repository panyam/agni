#!/usr/bin/env bash
# make dev's build rule (agni issue 2729): builds agni and agnids into bin/dev, stamped with the build
# id make wasm, make try and the browser tests use, the hash of the uncommitted changes. Each binary
# is built beside its place and moved in, so a role never starts a half-written binary. The role
# rules watch bin/dev/built, which this writes last. Running a binary changes its access time, and
# devloop takes that as a change (panyam/devloop#126), so a rule watching bin/dev/agni would restart
# each time it started.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
id=$(git diff HEAD 2>/dev/null | { sha256sum 2>/dev/null || shasum -a 256; } | cut -c1-16)
mkdir -p bin/dev
start=$SECONDS
go build -ldflags "-X github.com/panyam/agni/internal/wasmengine.buildID=$id" -o bin/dev/agni.new ./cmd/agni
(cd datasheet && go build -o ../bin/dev/agnids.new ./cmd/agnids)
mv bin/dev/agnids.new bin/dev/agnids
mv bin/dev/agni.new bin/dev/agni
echo "$id" >bin/dev/built
echo "build: bin/dev/agni and agnids at build id $id in $((SECONDS - start))s"
