#!/bin/sh
# CRAP = complexity^2 * (1 - coverage)^3 + complexity, per function. Lists scores >= ${1:-10}.
set -e
go test -coverpkg=./... -coverprofile=coverage.out ./... >/dev/null
go tool cover -func=coverage.out | awk '{sub(/:[0-9]+:$/,"",$1); gsub(/%/,"",$3); print $1, $2, $3}' > /tmp/ide-cov.txt
~/go/bin/gocyclo -ignore '_test.go|^tools/' . | awk '{print $4, $3, $1}' | sed 's/:[0-9]*:[0-9]*//' | while read file fn cc; do
  short=${fn##*.}
  cov=$(awk -v f="$file" -v fn="$short" 'index($1, f) && $2==fn {print $3; exit}' /tmp/ide-cov.txt)
  echo "$fn $file $cc ${cov:-0}"
done | awk -v t="${1:-10}" '{c=$3; u=1-$4/100; s=c*c*u*u*u+c; if (s>=t) printf "%6.1f  cc=%-3d cov=%5.1f%%  %s %s\n", s, c, $4, $2, $1}' | sort -rn
rm -f coverage.out
