#!/usr/bin/env python3
# Sets each tracked file's mtime from its git blob hash, and each folder holding tracked files from a
# hash of what it holds, so an mtime changes exactly when the content under it does (agni issue 2544).
# go test caches a package's result, and reuses it only while the files and folders the tests opened
# keep their size and mtime. A fresh checkout gives every file a new mtime, so without this a CI run
# reuses nothing. scripts/ci.sh runs it on CI only: on a working tree it would hide edits from make.
#
#   python3 -I hack/stable_mtimes.py [repo-root]
import hashlib, os, subprocess, sys
root = sys.argv[1] if len(sys.argv) > 1 else "."
out = subprocess.run(["git", "-C", root, "ls-files", "-s", "-z"], capture_output=True, check=True).stdout
base = 946684800  # 2000-01-01, well before Go's "too new to cache" cutoff
def stamp(hexdigest): return base + int(hexdigest[:7], 16)
children = {}
files = 0
for rec in out.split(b"\0"):
    if not rec: continue
    meta, path = rec.split(b"\t", 1)
    path = path.decode()
    blob = meta.split()[1].decode()
    t = stamp(blob)
    try:
        os.utime(os.path.join(root, path), (t, t), follow_symlinks=False)
        files += 1
    except FileNotFoundError:
        continue
    parts = path.split("/")
    for i in range(len(parts)):
        d = "/".join(parts[:i]) or "."
        children.setdefault(d, set()).add(parts[i] + ("/" if i < len(parts) - 1 else "=" + blob))
for d, kids in children.items():
    t = stamp(hashlib.sha1("\n".join(sorted(kids)).encode()).hexdigest())
    try:
        os.utime(os.path.join(root, d), (t, t), follow_symlinks=False)
    except FileNotFoundError:
        pass
print(f"stable_mtimes: {files} files, {len(children)} folders")
