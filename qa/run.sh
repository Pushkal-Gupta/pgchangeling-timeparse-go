#!/bin/sh
# Run every release-testing technique for the port and check the gate, with the
# pgchangeling qa engine (PGCHANGELING: its checkout, default the one next to this
# repository). The original, pytimeparse 1.1.10, runs on Python 3.14.7, the Python the tapes
# and timeparse/unicode_tables.go come from; it is installed into qa/work/orig.
#
#   qa/run.sh
#
# govulncheck and staticcheck are looked up in $(go env GOPATH)/bin; the run used
# staticcheck 2026.2.2 and govulncheck v1.10.0.
set -eu
cd "$(dirname "$0")/.."
harness="${PGCHANGELING:-$PWD/../pgchangeling}"
py="${PYTHON314:-python3.14}"
[ -d qa/work/orig/pytimeparse ] || uv pip install -q --python "$py" --target qa/work/orig \
    --no-deps pytimeparse==1.1.10
# The exact-float oracle (fn exact_repr:timeparse_repr in the spec) sits next to the original.
cp qa/oracle/exact_repr.py qa/work/orig/exact_repr.py
go build -o adapter ./cmd/adapter
PATH="$(go env GOPATH)/bin:$PATH"
export PATH
qa() {
    uv run -q --no-project --python "$py" --with-editable "$harness" --with coverage==7.18.0 \
        python -c 'import sys; from pgchangeling.cli import main; sys.argv[0] = "pgchangeling"; sys.exit(main())' qa "$@"
}
qa run -j 10
qa check
