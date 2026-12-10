#!/bin/sh
# Build the port, replay every tape in shadow/, and check that each tape is the one
# shadow/verification.json describes (its SHA-256 and its number of calls).
#
#   ./verify.sh                 Go only: gofmt, go vet, build, go test
#   ./verify.sh --pgchangeling  also replay every tape with PGchangeling
#                               (`pgchangeling` on PATH: pip install pgchangeling) and
#                               check shadow/verification.json with it
set -eu
cd "$(dirname "$0")"

echo "== gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
    echo "$unformatted"
    exit 1
fi

echo "== go vet"
go vet ./...

echo "== build"
go build -o adapter ./cmd/adapter

echo "== replay and hashes (go test)"
log=$(mktemp)
if ! go test -count=1 -v ./... >"$log" 2>&1; then
    cat "$log"
    rm -f "$log"
    exit 1
fi
grep -E 'calls match|^ok' "$log"
rm -f "$log"

if [ "${1:-}" = "--pgchangeling" ]; then
    if ! command -v pgchangeling >/dev/null 2>&1; then
        echo "--pgchangeling: pgchangeling is not on PATH (pip install pgchangeling)" >&2
        exit 1
    fi
    for tape in shadow/*.jsonl; do
        [ "$tape" = shadow/ledger.jsonl ] && continue  # the release gate's verdict log, not a tape
        echo "== pgchangeling replay $tape"
        pgchangeling replay "$tape" -- ./adapter
    done
    echo "== pgchangeling manifest check"
    pgchangeling manifest check -- ./adapter
fi

echo "== verified"
