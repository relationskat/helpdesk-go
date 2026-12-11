#!/bin/sh
set -eu
output=$(mktemp)
trap 'rm -f "$output"' EXIT
status=0
go test -count=1 -v ./src/... >"$output" 2>&1 || status=$?
cat "$output"
awk '/^--- PASS: / { passed++ } /^--- FAIL: / { failed++ } END {
    printf "Tests passed: %d; failed: %d\n", passed, failed
}' "$output"
exit "$status"
