# Contributing

This repository is a Go port of `timeparse()` from the Python package pytimeparse 1.1.10,
proved by replaying calls recorded from the original. It is a worked example of
[PGchangeling](https://github.com/Pushkal-Gupta/pgchangeling), the replay tool used by
[pgremlin](https://pgremlin.com). Fixes, new recorded cases and clearer documentation are
all welcome.

## Set up

The module asks for Go 1.22; it was built and tested with Go 1.27.1. No C compiler and no
other tool is needed.

```sh
git clone https://github.com/<you>/pgchangeling-timeparse-go
cd pgchangeling-timeparse-go
```

## Run the checks

```sh
./verify.sh
```

This runs `gofmt -l .` (must print nothing) and `go vet ./...`, builds the adapter, and
runs `go test ./...`, which replays every tape in `shadow/` and checks each tape against
`shadow/verification.json`. `go test` compares exactly: an int must be an int of the same
value, a float the same 64 bits.

## Replay the recorded calls with PGchangeling

Each line of a tape in `shadow/` is one call to the original Python library with its
arguments and its result, or the name of the exception it raised. PGchangeling replays
them on the port and groups the calls that differ:

```sh
pip install pgchangeling
go build -o adapter ./cmd/adapter
pgchangeling replay shadow/suite.jsonl -- ./adapter
pgchangeling replay shadow/random.jsonl -- ./adapter
pgchangeling replay shadow/edge.jsonl -- ./adapter
pgchangeling replay shadow/kill.jsonl -- ./adapter
pgchangeling replay shadow/holdout.jsonl -- ./adapter
```

or `./verify.sh --pgchangeling`. Add `--out report.json` for the full list of calls that
differ. PGchangeling compares floats within a tolerance, so `go test` is the stricter
check; the README says what that tolerance misses.

## What a change must keep

| Tape | Calls that must match |
|---|---|
| `shadow/suite.jsonl` | 233 of 233 |
| `shadow/random.jsonl` | 5,000 of 5,000 |
| `shadow/edge.jsonl` | 2,251 of 2,251 |
| `shadow/kill.jsonl` | 50 of 50 |
| `shadow/holdout.jsonl` | 20,000 of 20,000 |

Every tape matches in full today, and a change must keep it that way. A pull request that
lowers a count is not ready, even if its own tests pass. Never edit a tape to make it
match: the tapes are the record of what the original did. A new case belongs on a new
tape recorded from the original (see the README), not typed by hand.

## How to work on an issue

1. Pick an issue and comment on it to say you are taking it. If someone has already
   claimed it, or a pull request for it is open, pick another one. For anything larger
   than a small fix, open an issue first so the approach can be agreed.
2. Make a branch from an up-to-date `main`, for example `git switch -c fix-42` for
   issue 42.
3. Write the test first: a unit test that fails on `main`, or a call the replay shows
   differing. Watch it fail.
4. Fix the port, then run `./verify.sh`.
5. Open a pull request against `main` here. Put `Closes #N` in the description, paste the
   output of `./verify.sh`, and fill in the checklist.

Keep each pull request to one issue: no unrelated renames, reformatting or extra fixes.

## Commit email

GitHub credits a commit to you only when its email belongs to your account. If you do not
want to publish your own address, use the noreply address shown at
<https://github.com/settings/emails>:

```sh
git config user.email "<id>+<username>@users.noreply.github.com"
```

## AI use and conduct

AI-assisted contributions are welcome; [AGENTS.md](AGENTS.md) has the policy. Everyone
taking part follows the [code of conduct](CODE_OF_CONDUCT.md). Report security problems
as [SECURITY.md](SECURITY.md) describes.
