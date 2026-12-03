#!/bin/sh
# Fails if a tracked shell script under pipefail pipes a command into grep -q:
# hack/check_pipefail_grep.sh [root].
#
# grep -q exits at its first match. A writer still sending then dies of SIGPIPE, and pipefail fails
# the pipeline although the line was there (agni issue 2085). A check writes the output to a file
# and greps the file, or greps a here-string.
set -eu
cd "${1:-$(git rev-parse --show-toplevel)}"
found=$(git ls-files -z -- '*.sh' | perl -0 -ne '
  chomp;
  open(my $fh, "<", $_) or next;
  my @lines = do { local $/ = "\n"; <$fh> };
  next unless grep { /^[^#]*set\s+-\w*o\s+pipefail|^[^#]*set\s+-o\s+pipefail/ } @lines;
  my $n = 0;
  for my $l (@lines) {
    $n++;
    next if $l =~ /^\s*#/;
    print "  $_:$n: $l" if $l =~ /(?<!\|)\|(?!\|)\s*grep\s+(?:-[A-Za-z]+\s+)*-[A-Za-z]*q/;
  }
')
if [ -n "$found" ]; then
  echo "check-pipefail-grep: these lines pipe into grep -q under pipefail, which can fail a check whose match was there:" >&2
  printf '%s\n' "$found" >&2
  echo "Write the output to a file and grep the file, or grep a here-string." >&2
  exit 1
fi
echo "check-pipefail-grep: no script under pipefail pipes into grep -q."
