#!/usr/bin/env python3
# Gives the tree mtimes that change exactly when content does (agni issue 2544). go test caches a
# package's result, and reuses it only while every file and folder its tests opened, or listed, keeps
# its size and mtime. A fresh checkout and a fresh pnpm install give everything new mtimes, so
# without this a CI run reuses nothing. scripts/ci.sh and hack/go_test.sh run it on CI only: on a
# working tree it would hide edits from make.
#
#   python3 -I hack/stable_mtimes.py [--untracked] [repo-root]
#
# - A tracked file's mtime comes from its blob hash.
# - A folder's comes from a hash of its entries, tracked ones by blob, others by name.
# - A symlink and .git get a fixed mtime.
# - In node_modules, a file pnpm wrote, such as a .bin launcher, gets one from its content. Files
#   pnpm hard-linked from its store keep the mtimes the setup's cache restored.
# - tools/samples comes from a cache keyed on the samples pin, which keeps its mtimes, so the walk
#   doesn't go inside it.
# - --untracked also stamps untracked and ignored files from their content, outside node_modules
#   and tools/samples. The build copies files that tests read, and a copy gets a new mtime each run.
import hashlib, os, subprocess, sys

args = sys.argv[1:]
untracked = "--untracked" in args
args = [a for a in args if a != "--untracked"]
root = args[0] if args else "."
BASE = 946684800  # 2000-01-01, well before go test's "too new to cache" cutoff
SAMPLES = "tools/samples"


def stamp(hexdigest):
    return BASE + int(hexdigest[:7], 16)


# Windows can't stamp a symlink itself (agni issue 2582). There a symlink is skipped and a file is
# stamped through the path.
NOFOLLOW = os.utime in os.supports_follow_symlinks


def set_mtime(path, t):
    try:
        if NOFOLLOW:
            os.utime(path, (t, t), follow_symlinks=False)
        elif os.path.islink(path):
            return False
        else:
            os.utime(path, (t, t))
        return True
    except OSError:
        return False


def content_stamp(path):
    h = hashlib.sha1()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return stamp(h.hexdigest())


# Tracked files, and what each folder holds of them.
listing = subprocess.run(["git", "-C", root, "ls-files", "-s", "-z"], capture_output=True, check=True).stdout
tracked = {}  # folder -> entries, "name=blob" for files and "name/" for folders
files = 0
for rec in listing.split(b"\0"):
    if not rec:
        continue
    meta, path = rec.split(b"\t", 1)
    path, blob = path.decode(), meta.split()[1].decode()
    if not set_mtime(os.path.join(root, path), stamp(blob)):
        continue
    files += 1
    parts = path.split("/")
    for i in range(len(parts)):
        folder = "/".join(parts[:i]) or "."
        tracked.setdefault(folder, set()).add(parts[i] + ("/" if i < len(parts) - 1 else "=" + blob))

# Every folder, symlink, and file pnpm wrote.
for dirpath, dirnames, filenames in os.walk(root):
    rel = os.path.relpath(dirpath, root).replace(os.sep, "/")
    in_modules = "node_modules" in rel.split("/")
    for name in dirnames + filenames:
        full = os.path.join(dirpath, name)
        if os.path.islink(full):
            set_mtime(full, BASE)
        elif in_modules and name in filenames and os.stat(full).st_nlink == 1:
            set_mtime(full, content_stamp(full))
    entries = tracked.get(rel) or set(dirnames + filenames)
    set_mtime(dirpath, stamp(hashlib.sha1("\n".join(sorted(entries)).encode()).hexdigest()))
    keep = []
    for d in dirnames:
        child = d if rel == "." else rel + "/" + d
        if d == ".git" or os.path.islink(os.path.join(dirpath, d)):
            continue
        if child == SAMPLES:
            set_mtime(os.path.join(dirpath, d), stamp(hashlib.sha1(SAMPLES.encode()).hexdigest()))
            continue
        keep.append(d)
    dirnames[:] = keep

# Tests that look for the repo root stat .git, a folder in a clone and a file in a worktree.
set_mtime(os.path.join(root, ".git"), BASE)

others = 0
if untracked:
    listed = b""
    for extra in (["-o"], ["-o", "-i", "--exclude-standard"]):
        listed += subprocess.run(["git", "-C", root, "ls-files", "-z"] + extra, capture_output=True, check=True).stdout
    for path in sorted(set(p.decode() for p in listed.split(b"\0") if p)):
        if "node_modules" in path.split("/") or path.startswith(SAMPLES + "/"):
            continue
        full = os.path.join(root, path)
        if os.path.islink(full) or not os.path.isfile(full):
            continue
        set_mtime(full, content_stamp(full))
        others += 1

print(f"stable_mtimes: {files} tracked files, {len(tracked)} tracked folders, {others} untracked files")
