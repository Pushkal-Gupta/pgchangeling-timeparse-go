# pgchangeling-timeparse-go

[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue.svg)](LICENSE)

A Go port of `timeparse()` from the Python package
[pytimeparse](https://pypi.org/project/pytimeparse/) 1.1.10 (tag `1.1.10`, commit
`6d26b2a`), proved by replaying 27,534 calls recorded from the Python original. It uses
the Go standard library only. It is a worked example of
[PGchangeling](https://github.com/Pushkal-Gupta/pgchangeling), the replay tool used by
[pgremlin](https://pgremlin.com): record what the old code really did, replay it on the
new code, fix the biggest group of differences, repeat. The port's page, with its match
rate and how to replay the tapes, is <https://changeling.pgremlin.com/ports/timeparse-go>.
The sibling examples are
[pgchangeling-humanize-go](https://github.com/Pushkal-Gupta/pgchangeling-humanize-go)
(Python to Go),
[pgchangeling-semver-ts](https://github.com/Pushkal-Gupta/pgchangeling-semver-ts) (Python
to TypeScript) and
[pgchangeling-inflection](https://github.com/Pushkal-Gupta/pgchangeling-inflection)
(Python to Rust).

## Use it

The module asks for Go 1.22 (`go.mod`); it was built and tested with Go 1.27.1.

```sh
go get github.com/Pushkal-Gupta/pgchangeling-timeparse-go@v0.1.2
```

```go
import "github.com/Pushkal-Gupta/pgchangeling-timeparse-go/timeparse"

r, _ := timeparse.Parse("1h30m")
fmt.Println(r)                     // 5400, an int, as in Python
r, _ = timeparse.Parse("2 days, 5 hours, 34 minutes, 56.5 seconds")
fmt.Println(r, r.IsFloat)          // 192896.5 true: a float when the seconds are fractional
r, _ = timeparse.Timeparse("1:30", "minutes")
fmt.Println(r.Seconds())           // 5400
r, _ = timeparse.Parse("next tuesday")
fmt.Println(r == nil)              // true: Python's None
```

These lines are checked by `go test` (`timeparse/example_test.go`).

- `Parse(s)` is `timeparse(s)`, and `Timeparse(s, granularity)` is
  `timeparse(s, granularity=...)`. With `"minutes"`, a lone `m:ss` clock is read as hours
  and minutes, as in Python.
- The answer is a `*Result`: `Int` (a `*big.Int`) when Python returns an int, `Float` with
  `IsFloat` set when it returns a float, `nil` when it returns None. `String()` gives
  Python's `repr()` and `Seconds()` a `float64`.
- The error is a `*PyError` naming the Python exception. The only one `Timeparse` can
  return is `Overflow`, which pytimeparse raises from `decimal` for a number of about a
  million digits.
- `Call(fn, args, kwargs)` takes JSON-style arguments and binds them as Python does, with
  the same `TypeError` for a missing, extra or non-string argument. The adapter uses it.

## What was ported

`pytimeparse.timeparse.timeparse(sval, granularity='seconds')`, also exported as
`pytimeparse.parse`. It accepts:

- unit expressions: weeks, days, hours, minutes and seconds in that order, each optional,
  each number written with digits and dots, each unit in any of its spellings (`w`, `wk`,
  `wks`, `week`, `weeks`, and so on) in any case, with optional `,` or `/` between parts;
- clocks: `m:ss`, `h:mm:ss`, `d:hh:mm:ss`, `d-hh:mm:ss` (Slurm), `:ss`, with fractional
  seconds, and weeks and days written as units before `h:mm:ss`;
- a leading `+` or `-`, and space anywhere the patterns allow it.

`OPT` and `OPTSEP`, the two helpers pytimeparse builds its patterns with, are not ported as
public names: the port has them as the private `opt` and `optsep` and builds the same
pattern text. API coverage: 2 of 4 public callables of the original ported, 2 called by
name on a tape; not ported: OPT, OPTSEP.

The work is in matching Python where Go behaves differently:

- **The regular expressions.** pytimeparse compiles its patterns with `re.IGNORECASE` on
  `str`, so `\d` is every Unicode decimal digit, `\s` every Unicode space, and the unit
  letters also match the Kelvin sign (k), the long s (s) and both the dotted capital and
  the dotless i (i). Go's `regexp` has other Unicode tables and folds case differently, so
  the port keeps pytimeparse's pattern text and spells those sets out from tables generated
  by Python itself (`fuzz/gen_unicode.py`, Unicode 16.0 from Python 3.14.7). Go's
  `regexp` documents leftmost-first submatches, the rule Python's backtracking engine
  follows, and no call on the tapes captured different groups.
- **Numbers.** `int()` refuses more than 4,300 digits, which makes pytimeparse skip to the
  next pattern. Fractional minutes and larger units go through `decimal.Decimal` with 28
  significant digits, ties to even, before `int()` truncates; the port has a small decimal
  type for this, and raises `Overflow` where Python does. Fractional seconds go through
  `float()` and `sum()`, which since Python 3.12 adds floats with Neumaier compensation;
  the port adds them the same way.
- **Types.** An int stays an int of any size (`math/big`), a float stays a float, and
  `-0.0` stays `-0.0`.

## Proof

A tape is a file of calls recorded from the original Python library while it ran: each
line holds one call with its arguments and either its result or the name of the exception
it raised. Replaying a tape sends every call to the port and compares the answers. The
tapes are the specification: when the port and the original disagree, the original's
recorded answer is the right one. Everything below is recorded in
[`shadow/verification.json`](shadow/verification.json), and one command checks it:

```sh
./verify.sh
```

It runs `gofmt` and `go vet`, builds the adapter, and runs `go test ./...`, which replays
every tape through the port and through the adapter's JSON layer and checks each tape's
SHA-256 and call count against `shadow/verification.json`. `./verify.sh --pgchangeling`
also replays every tape with PGchangeling and checks the manifest with it
(`pip install pgchangeling`).

### Release testing

`pgchangeling qa` applied 24 testing techniques to this release (`qa/run.sh` runs them all
and the gate; the spec is [`qa/spec.toml`](qa/spec.toml), the full report
[`qa/REPORT.md`](qa/REPORT.md) and [`qa/report.json`](qa/report.json)). Every black-box
and gray-box case was called on pytimeparse 1.1.10 under Python 3.14.7, saved as a tape
under `shadow/qa/`, and replayed on the port. White-box measures were taken on the
original while it replayed those tapes (coverage.py 7.18.0 and the engine's
instrumenter, including `_interpret_as_minutes`), and on the port with
`go test -coverprofile` (311 of 356 statements). The artifact technique zipped the module
as the Go proxy would serve it, built it in a fresh folder and replayed every tape there.

| Technique | Cases | Result | Metric |
|---|---:|---|---|
| Equivalence partitioning (`ep`) | 73 | pass | cases matching the original: 73 of 73 |
| Boundary values (`bva`) | 46 | pass | cases matching the original: 46 of 46 |
| Decision table (`decision`) | 8 | pass | cases matching the original: 8 of 8 |
| State transitions (`state`) | 0 | not applicable | timeparse() keeps no state between calls: its patterns and multipliers are module constants built at import, and each answer depends only on the arguments. |
| Use cases (`usecase`) | 13 | pass | cases matching the original: 13 of 13 |
| Error guessing (`errorguess`) | 24 | pass | cases matching the original: 24 of 24 |
| Pairwise (IPOG) (`pairwise`) | 36 | pass | value pairs covered by the rows: 36 of 36 |
| Fuzzing (`fuzz`) | 200 | pass | cases matching the original: 200 of 200 |
| Statement coverage (`statement`) | 25,599 | pass | lines of the ported functions run on the original: 25 of 25 |
| Branch coverage (`branch`) | 25,599 | pass | branches of the ported functions taken on the original: 12 of 12 |
| Basis paths (McCabe) (`path`) | 25,599 | pass | basis paths taken (V = cyclomatic complexity per function): 9 of 9 |
| Condition coverage (`condition`) | 25,599 | pass | condition outcomes seen (each atomic condition true and false): 38 of 50; the other 12 listed with a reason |
| Multiple condition coverage (`mcc`) | 25,599 | pass | condition combinations seen (short-circuit vectors, decisions with at most 4 conditions): 24 of 26; the other 2 listed with a reason |
| MC/DC (unique-cause) (`mcdc`) | 25,599 | pass | conditions shown to independently affect their decision: 16 of 25; the other 9 listed with a reason |
| Loop testing (`loop`) | 25,599 | pass | loop iteration classes reached (0, 1, 2, many): 3 of 4; the other 1 listed with a reason |
| Data flow (all-uses) (`dataflow`) | 25,599 | pass | def-use pairs exercised (all-uses: c-uses, and p-uses per branch): 38 of 38 |
| Mutation (`mutation`) | 436 | pass | mutants killed: 300 of 383; the other 83 classified with a reason |
| Static analysis (`static`) | 2 | pass | open findings (of all findings): 0 of 0 |
| Risk matrix (`matrix`) | 1 | pass | functions at the depth their risk requires: 1 of 1 |
| Targeted regression (`regression`) | 28,032 | pass | calls matching on every tape: 28,032 of 28,032 |
| Defect patterns (`pattern`) | 139 | pass | cases matching the original: 139 of 139 |
| Orthogonal arrays (`oat`) | 9 | pass | cases matching the original: 9 of 9 |
| Installed artifact (`artifact`) | 28,033 | pass | tape calls and examples passing on the installed artifact: 28,033 of 28,033 |
| Security (`security`) | 22 | pass | security checks passed: 4 of 4 |

Verdict: **pass** (2026-12-04): all 24 techniques meet the gate.

The coverage items no tape reaches are infeasible in pytimeparse itself, each with the
reason in `qa/spec.toml` (`[white.reasons]`): the sign pattern matches every string, the
loop runs over five patterns, and `_interpret_as_minutes` only sees text that one of the two
clock patterns without hours, days or weeks matched.

**Mutation, and how floats are compared exactly.** The replay compares numbers within a
relative 1e-9, so 8 mutants of `pySum` (`timeparse/py.go` lines 106 and 114) that drop or
alter Neumaier's compensation, or let an infinite compensation through, passed every tape:
they move a float by its last bit, or turn an overflowing sum into NaN. The oracle
[`qa/oracle/exact_repr.py`](qa/oracle/exact_repr.py) records `repr()` of the original's
answer as text under the name `exact_repr:timeparse_repr`, and the adapter answers that
name with `Result.String()`, so the defect pattern "floats compared exactly, as repr()
text" (22 calls in `shadow/qa/pattern.jsonl`) compares digit for digit. It kills all 8,
including the `c != 1` mutant, which needs a compensation of exactly 1
(`25450516009 w 0.016666666666666666 m 2.0 s`), and 7 `floatRepr` mutants that were
earlier classified as equivalent at the adapter. Of 436 mutants, 300 are killed, 83 survive
and are each classified in `qa/spec.toml` (equivalent, or unreachable by any call a tape can
hold), 51 do not build and 2 timed out.

No port bug was found: every generated case matched the original on the first replay,
and so did 300,000 extra grammar-aware random strings checked outside the tapes.
Tools: Go 1.27.1, staticcheck 2026.2.2, govulncheck v1.10.0 (no vulnerability in code the
port calls), coverage.py 7.18.0, PGchangeling 0.3.0.

### Known divergences

None on the tapes. The port and the original differ only where no tape can look; see
[What the tapes do not cover](#what-the-tapes-do-not-cover).

### Tapes

All five tapes were recorded from pytimeparse 1.1.10 on Python 3.14.7. Replayed with
`go test`, and again with `pgchangeling replay`:

| Tape | Calls | Where the calls came from | Match |
|---|---|---|---|
| `shadow/suite.jsonl` | 233 | pytimeparse's own tests (62) and the doctests of `timeparse.py` | 233 of 233 |
| `shadow/random.jsonl` | 5,000 | `fuzz/gen_tape.py`, seed 20261203: durations in every grammar above, written with random case, spacing, Unicode digits and spaces, plus near misses (unknown units, parts out of order, clocks with the wrong widths, numbers with two dots, stray text) and arguments that are not strings | 5,000 of 5,000 |
| `shadow/edge.jsonl` | 2,251 | `fuzz/edge_tape.py`: every Unicode digit block, every Python space character, every case variant of every unit letter, doubled and Unicode signs, numbers around the 4,300-digit limit and Decimal's 28 digits, floats that round or overflow, one million-digit number, every granularity value, line ends; then 9 calls added after the mutation check (below) | 2,251 of 2,251 |
| `shadow/kill.jsonl` | 50 | `fuzz/kill_tape.py`, recorded on 2026-12-09 to kill the mutants the other tapes let through: float sums whose last bits depend on the compensation, a compensation of exactly 1, sums and numbers that overflow to infinity, the points where `repr()` switches notation, and Decimal products at adjusted exponents 999,998, 999,999 and 1,000,000; all through `exact_repr:timeparse_repr` (below) | 50 of 50 |
| `shadow/holdout.jsonl` | 20,000 | the random generator, seed 7, recorded after the port matched the other tapes and never used to change it | 20,000 of 20,000 |

Of these 27,534 calls, 11,973 return None, 10,419 an int, 3,605 a float, 49 a string (the
`repr()` text the kill tape records), 1,485 raise `TypeError` and 3 raise `Overflow`. The first 2,242 lines of the edge tape are the earlier edge tape,
byte for byte; the 9 new calls come after them.

### Comparison rules

- `go test` compares exactly: an int must be an int of the same value (`math/big`), a
  float the same 64 bits, so `-0.0` differs from `0.0`.
- The PGchangeling replay (`pgchangeling replay`, and `pgchangeling mutate` below)
  compares two ints exactly, and an int and a float, or two floats, within `math.isclose`
  (relative 1e-9). It lets an int answered for a float pass, and a float off in its last
  bits.
- None must be None. Exceptions match by type name (`TypeError`, `Overflow`), not by
  message.

### Coverage of the original

Each tape was recorded again with `--coverage` (branch coverage with coverage.py 7.18.0,
measured only inside recorded calls and during the import) into a scratch directory, and
each re-recorded tape was byte for byte the committed one. `fuzz/coverage_scope.py` keeps
`pytimeparse/__init__.py` and `pytimeparse/timeparse.py` and drops pytimeparse's own tests
from the count.

| Tape | Lines | Branches |
|---|---|---|
| suite | 51 of 57 | 12 of 12 |
| random | 53 of 57 | 12 of 12 |
| edge | 53 of 57 | 12 of 12 |
| holdout | 53 of 57 | 12 of 12 |
| all four | 53 of 57 | 12 of 12 |

Branches run: 12 of 12 in the measured modules of the original, 12 of 12 in ported code.
Nothing in the measured modules is declared not ported, so the two figures are the same.

`timeparse.py` is covered in full by every tape but the suite, which never reaches the
`except (ValueError, InvalidOperation)` handler. The four lines no tape runs are in
`__init__.py`: the `except` clauses around reading the `VERSION` file at import.
coverage.py counts lines and branches of the Python code, not which alternatives inside
the regular expressions were used. The reports are `shadow/*.coverage.json`.

### Mutation testing

`pgchangeling mutate` changed the port's source one place at a time (`timeparse/*.go`
except the tests and the generated `unicode_tables.go`: 416 mutants), rebuilt the adapter
and replayed every tape. A mutant is killed when a call that matched now differs.

| | Killed | Survived | Timed out | Unviable | Score |
|---|---|---|---|---|---|
| Before (edge tape of 2,242 calls) | 265 | 103 | 1 | 47 | 72.0% |
| After (edge tape of 2,251 calls) | 278 | 90 | 1 | 47 | 75.5% |
| With `shadow/kill.jsonl` (2026-12-09) | 302 | 66 | 1 | 47 | 82.1% |

Each run took between 5 and 6 minutes with `-j 12` on an Apple M5 Max that other jobs
were also using (5 min 12 s and 5 min 40 s). Every survivor of the first run was looked
at and classified:

- **Missed, now killed (13).** Calls the tapes lacked: a Decimal product whose rounding
  to 28 digits is an exact tie on an odd and on an even digit, a product that rounds up to
  10\*\*28, a number of more than 4,300 digits behind a minus sign (twice), and a product
  whose adjusted exponent is exactly 1,000,000, one past Decimal's limit. Each was
  recorded from the original and added at the end of the edge tape.
- **Equivalent (66).** The change cannot alter any answer. Examples: the bit-length
  estimate in `numDigits` is never too low, so its correction branch never runs;
  `translate` only sees pytimeparse's fixed patterns; the sign is only ever 1 or -1.
- **Caught only by the exact comparison (15).** Seven drop or alter the compensation in
  `sum()` of floats, and so move a result by a last bit, which PGchangeling's tolerance
  lets pass and `go test` does not. Seven move where `repr()` switches to an exponent:
  the adapter's JSON text changes but not the number it denotes, so the replay passes;
  `timeparse/repr_test.go` checks the text against Python's `repr()`, and also catches
  the eighth, which prints minus infinity as `inf`. Applying each of these 15 mutants and
  running `go test` fails it.

The timeout is a pattern translation that never ends; it counts neither as killed nor as
a survivor.
- **Need a call the recorder cannot write (7).** Overflowing Decimal one or two
  exponents early, treating an overflow to infinity as no match, or adding a compensation
  of minus infinity changes only answers that are ints of about a million digits or
  infinite floats.
- **Names only the port accepts (2).** `Call` also takes the bare names `timeparse` and
  `parse`, which the original does not have.

**2026-12-09.** The 15 mutants caught only by the exact comparison and the 7 that needed
an answer the recorder could not write are now killed by the replay itself, by
`shadow/kill.jsonl` (50 calls through `exact_repr:timeparse_repr`, every answer recorded
from the original), and so are the two `numDigits` mutants at line 47, first thought
equivalent: a product that Decimal rounds to a coefficient of exactly 10\*\*27 at adjusted
exponent 1,000,000 overflows in the original and not in them. The oracle lifts Python's
4,300-digit limit for its `repr()` only, so an int of a million digits is carried as text.
The port matched all 50 calls on the first replay: no port bug. The 66 survivors are all
equivalent, each with its reason in `shadow/verification.json`; the timeout is a
`translate` loop that never ends at start-up, so the port answers no call, and counts as
detected. Score without the equivalent mutants: 303 of 303 (302 killed and the timeout).

`shadow/verification.json` lists every survivor with its reason.

### Faults put in on purpose

A replay that always passes proves little, so three one-line faults were put into the port
and every tape replayed, then the faults were taken out. Calls that differ, of each tape's
total, with `go test` (edge tape of 2,242 calls):

| Fault | Suite (233) | Random (5,000) | Edge (2,242) | Holdout (20,000) |
|---|---|---|---|---|
| Decimal keeps 29 digits instead of 28 | 0 | 51 | 168 | 226 |
| floats summed without compensation | 0 | 8 | 179 | 29 |
| `int()` without the 4,300-digit limit | 0 | 0 | 14 | 0 |

The suite tape catches none of them. Under PGchangeling's tolerance the first fault shows
on 5 edge calls and the second on none, which is why `go test` compares exactly.
[LOG.md](LOG.md) has the details.

### What the tapes do not cover

- Results that JSON cannot carry as numbers, so the recorder skipped them on the plain
  calls: ints of more than 4,300 digits and infinite floats (16 edge calls). Since
  2026-12-09 `shadow/kill.jsonl` checks such answers as `repr()` text.
- Decimal's lower exponent limit. The port models rounding to 28 digits and the `Overflow`
  above `Emax`, not subnormal results below `Emin`; those need a number with about a
  million digits after the point, and `int()` turns any of them into 0.
- `bytes` arguments, which JSON cannot carry. The Go functions take a `string`.
- Other Python versions. The character tables are Python 3.14.7's (Unicode 16.0); a Python
  with an older Unicode accepts fewer digits and letters. Python 3.11 and older add floats
  in `sum()` without compensation, so their last bit can differ; the port follows 3.12 and
  later.
- Other platforms: the tapes were recorded and replayed on one arm64 machine under macOS.
- A clean replay is evidence, not a guarantee: 66 mutants still pass every tape, each
  equivalent for the reason the manifest gives.

### Recording a tape

The suite tape was recorded with the PGchangeling recorder while pytimeparse's tests ran:

```
python -m pgchangeling --tape shadow/suite.jsonl \
    --target pytimeparse.timeparse:timeparse --target pytimeparse:parse [--coverage] \
    -- -q -o "python_files=test*.py" <site-packages>/pytimeparse/tests \
    --doctest-modules <site-packages>/pytimeparse/timeparse.py
```

and the others with `python fuzz/gen_tape.py OUT N SEED [--coverage]` and
`python fuzz/edge_tape.py OUT [--coverage]`, and the kill tape with
`PYTHONPATH=qa/oracle python fuzz/kill_tape.py shadow/kill.jsonl`, with pytimeparse 1.1.10 and the recorder
installed. The generators import the recorder from `pgchangeling`, or from
`pgoblin.changeling`, the same recorder as PGoblin ships it. With `--coverage` they also
write `OUT.coverage.json`; `python fuzz/coverage_scope.py shadow/*.coverage.json` then
keeps pytimeparse's own files.

To measure everything again and rewrite the manifest (fields a person wrote are kept):

```sh
go build -o adapter ./cmd/adapter
pgchangeling mutate --src 'timeparse/*.go' --exclude 'timeparse/*_test.go' \
    --exclude timeparse/unicode_tables.go --build "go build -o adapter ./cmd/adapter" \
    -j 12 --timeout 30 --out mutation.json -- ./adapter
pgchangeling manifest write --port timeparse-go --coverage --mutation mutation.json \
    -- ./adapter
```

## Speed

100,000 calls on the same 1,000 strings (`bench/inputs.json`, the first 1,000
one-argument calls of the random tape, cycled), best of five runs, run three times on one
Apple M5 Max under macOS:

| | Python 3.14.7, pytimeparse 1.1.10 | Go 1.27.1, this port |
|---|---|---|
| `timeparse` | 274.2 to 318.6 ms | 183.8 to 232.1 ms |

The port was written to match, not for speed: its patterns carry Python's full Unicode
classes. To reproduce, run `python bench/bench.py` with pytimeparse 1.1.10 installed and
`go run ./bench`, both from the repository root.

Replaying the 20,000 holdout calls through the adapter with PGchangeling took 2.24 to
3.02 s of wall time (three runs, start-up included); `go test` replays the same calls in
process in 0.11 to 0.12 s.

## Project layout

```
timeparse/timeparse.go        timeparse(), the patterns and the three ways to add up a match
timeparse/decimal.go          the part of decimal.Decimal it uses
timeparse/py.go               pattern translation, str.isspace, digit values, sum(), repr()
timeparse/call.go             Call(fn, args, kwargs) with Python's argument binding
timeparse/unicode_tables.go   digits, spaces and case variants, from Python 3.14.7
timeparse/tape_test.go        replays every tape in shadow/
timeparse/verification_test.go checks the tapes against shadow/verification.json
timeparse/repr_test.go        floatRepr against Python's repr()
timeparse/example_test.go     the example in "Use it"
cmd/adapter/                  the JSON-lines program the replay talks to, and its replay test
shadow/                       the tapes, their coverage reports, verification.json
fuzz/                         the random and edge generators, the coverage filter
bench/                        the speed comparison
verify.sh                     build, replay every tape, check hashes
LOG.md                        each iteration of the replay loop
```

## Contributing

Fixes, new recorded cases and clearer documentation are all welcome.
[CONTRIBUTING.md](CONTRIBUTING.md) has the setup, the checks and the counts a change must
keep. In short: pick an issue, comment on it to say you are taking it, write a test that
fails on `main`, fix the port, run `./verify.sh`, and open a pull request that says
`Closes #N`. Never edit a tape to make it match. Everyone taking part follows the
[code of conduct](CODE_OF_CONDUCT.md).

**AI policy:** AI-assisted contributions are welcome with disclosure in the pull request;
see [AGENTS.md](AGENTS.md).

## Security

Please report a vulnerability privately, as [SECURITY.md](SECURITY.md) describes, not in a
public issue.

## Licence

MIT. pytimeparse is distributed under the MIT licence; its copyright notice is kept in
[LICENSE](LICENSE) next to the port's, and this port is distributed under the same terms.

## About pgremlin

pgremlin is the bot of PGoblin, made by Pushkal Gupta. Its PGchangeling records what old
code does and replays it on a port, as this repository shows. Install it and read more at
[pgremlin.com](https://pgremlin.com).
