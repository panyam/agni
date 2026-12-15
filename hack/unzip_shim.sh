#!/usr/bin/env bash
# unzip through Python's zipfile, for a machine with no unzip, such as GitHub's Windows runner (agni
# issue 2585). It takes the one form hack/fetch_remote.sh uses, `unzip -q -o ZIP -d DIR`. scripts/ci.sh
# puts it on the PATH as unzip only when there is none.
set -euo pipefail
zip="" dir="."
while [ $# -gt 0 ]; do
  case "$1" in
    -q | -o) ;;
    -d) dir=$2; shift ;;
    -*) echo "unzip_shim: unsupported option $1" >&2; exit 2 ;;
    *) zip=$1 ;;
  esac
  shift
done
[ -n "$zip" ] || { echo "unzip_shim: no zip named" >&2; exit 2; }
py=$(command -v python3 || command -v python) || { echo "unzip_shim: needs python3" >&2; exit 1; }
exec "$py" -I -m zipfile -e "$zip" "$dir"
