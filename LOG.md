# Port log

Python to Go: pytimeparse 1.1.10 (tag `1.1.10`, commit `6d26b2a`), the function
`timeparse()` and its alias `pytimeparse.parse`. Installed from PyPI; the wheel's
`timeparse.py` is byte for byte the file at the tag. Recorded on Python 3.14.7; port built
with Go 1.27.1.

Tapes: suite (233 calls from the project's 62 tests and the doctests), random (5,000
calls, seed 20261203), edge (2,242 hand-picked calls, 2,251 after the mutation check
below), holdout (20,000 calls, seed 7,
recorded after the port matched the first three and never used to fix anything). Every
count below is exact, from `go test`, which compares an int as an int and a float bit for
bit.

| Iteration | Suite | Random | Edge | Holdout | Group fixed |
|---|---|---|---|---|---|
| 1 | 233 of 233 | 5,000 of 5,000 | 2,242 of 2,242 | 20,000 of 20,000 | None. |

The port matched every tape on its first replay. That is because it was written against
the Python behaviour it has to reproduce, read from the source and checked against the
original before the first replay: the Unicode sets behind `\d`, `\s` and `re.IGNORECASE`
(generated from Python by `fuzz/gen_unicode.py`, which also checks that the `re` module
and `str.isdecimal` and `str.isspace` agree), `int()`'s digit limit, `Decimal`'s 28
digits, `sum()`'s compensation, and Python's argument binding. The unit tests in
`timeparse/timeparse_test.go` hold the cases checked by hand.

A first match proves less than a match reached by fixing, so the next section puts faults
in on purpose.

## Fault check

Three one-line changes to the port, each replayed on all four tapes with `go test`, then
undone. Calls that differ, of the tape's total:

| Fault | Suite (233) | Random (5,000) | Edge (2,242) | Holdout (20,000) |
|---|---|---|---|---|
| `decPrec = 29`: Decimal keeps 29 digits instead of 28 | 0 | 51 | 168 | 226 |
| `pySum` drops the Neumaier compensation | 0 | 8 | 179 | 29 |
| `pyInt` without the 4,300-digit limit | 0 | 0 | 14 | 0 |

The same faults replayed with the replay tool, which compares numbers with
`math.isclose(rel_tol=1e-9)`:

| Fault | Suite | Random | Edge | Holdout |
|---|---|---|---|---|
| Decimal keeps 29 digits | 0 | 0 | 5 | 0 |
| no compensation | 0 | 0 | 0 | 0 |
| no digit limit | 0 | 0 | 14 | 0 |

The suite tape catches none of the three. The first two change only digits past the ninth
significant one, or the last bit of a float, which the replay tool's tolerance accepts;
that is why `go test` compares exactly. (The edge counts under the replay tool were taken
with a copy of the replay that compares ints exactly where `math.isclose` raises, see
below.)

## Coverage of the original

`coverage.py 7.18.0 --branch`, measuring `pytimeparse/timeparse.py` while each tape was
recorded:

| Tape | Lines | Branches |
|---|---|---|
| suite | 45 of 47 | 12 of 12 |
| random | 47 of 47 | 12 of 12 |
| edge | 47 of 47 | 12 of 12 |
| holdout | 47 of 47 | 12 of 12 |

The suite never reaches the `except (ValueError, InvalidOperation)` handler, as no test
has a malformed number such as `1.2.3 m`. coverage.py does not see which alternatives
inside the regular expressions ran.

One path in the original is never reached by any tape and, reading the code, cannot be:
the `KeyError` from `mdict["secs"]` after `_interpret_as_minutes` has removed it. That
function runs only when the string holds no dot, so every field is all digits and the
first branch returns before `mdict["secs"]` is read. The port keeps the same path.

## Reproducing the tapes

Running the generators again with the same seeds and pytimeparse 1.1.10 on Python 3.14.7
gave byte-identical random, holdout and edge tapes (same SHA-256 as in
`shadow/verification.json`).

## Problems found in the replay tool

These were found at PGchangeling commit `eeedf30`. Since commit `95919aa` two ints compare
exactly, and `pgchangeling replay` matches every call of every tape, the edge tape
included.

- The replay compared ints with `math.isclose`, which converts them to floats. An int
  result larger than the largest float (about 1.8e308) makes it raise `OverflowError` and
  the whole replay stops: four calls on the edge tape do this. Smaller ints past 2**53 are
  compared only to about nine significant digits (285 results on the edge tape, 166 on
  random, 646 on holdout), so the replay tool cannot see a fault in the last digits of a
  large result.
- The recorder skips results that JSON cannot carry: 16 edge calls (9 ints of more than
  4,300 digits, 7 infinite floats). The port's answers for those are not checked.

## Proof kit (2026-12-03)

The module path became `github.com/Pushkal-Gupta/pgchangeling-timeparse-go`. Then:

1. **Coverage while recording.** Each tape was recorded again with `--coverage` into a
   scratch directory: the suite with `python -m pgchangeling ... --coverage`, the others
   with the generators' new `--coverage` option. All four re-recorded tapes were byte for
   byte the committed ones. Within `pytimeparse/__init__.py` and `timeparse.py`, the four
   tapes run 53 of 57 lines and 12 of 12 branches; the four lines no tape runs read the
   `VERSION` file at import.
2. **Mutants.** `pgchangeling mutate` over `timeparse/*.go` (not the tests or the
   generated tables): 416 mutants, 265 killed, 103 survived, 1 timed out, 47 unviable, a
   score of 72.0%, in 5 min 12 s with `-j 12`.
3. **Survivors.** All 103 were read. 13 were calls missing from the tapes; the other 90
   are equivalent, need a call the recorder cannot write, are caught only by `go test`'s
   exact comparison, or concern names only the port accepts (README, "Proof").
4. **New edge calls.** 9 calls recorded from the original were added at the end of the
   edge tape (`mutant_cases()` in `fuzz/edge_tape.py`): Decimal ties on an odd and an even
   digit, a carry to 10\*\*28, a minus sign before more than 4,300 digits, and Overflow at
   adjusted exponent exactly 1,000,000. The port matched all 9 without a change. Mutants
   again: 278 killed, 90 survived, a score of 75.5% (5 min 40 s); the 13 missed mutants
   are all killed.
5. **repr().** `timeparse/repr_test.go` checks `floatRepr` against Python's `repr()`: the
   seven mutants that move where it switches to an exponent pass every replay, because the
   JSON number is the same, and fail this test, as does one that prints minus infinity as
   `inf`. Each survivor was then applied and `go test` run: it fails exactly 15 of the
   90, the ones the README lists as caught only by the exact comparison.

## Release testing (2026-12-04)

`pgchangeling qa` (24 techniques) with the spec in `qa/spec.toml`; `qa/run.sh` reruns it.
The original was installed from PyPI into `qa/work/orig` (its `timeparse.py` is the tag's,
byte for byte) and run on Python 3.14.7.

1. **Black and gray box.** 526 generated cases (partitions, boundaries, decision rules,
   use cases, error guesses, an IPOG pairwise array, an L9 orthogonal array, defect
   patterns from this log, 200 fuzz cases) were recorded on the original into
   `shadow/qa/` and all matched on the first replay. Fuzzing with seeds 1 to 3 at 10,000
   cases each, and 300,000 grammar-aware random strings checked outside the tapes, found
   no difference either. `go test` now replays `shadow/qa/*.jsonl` too.
2. **White box.** On the original: 25 of 25 lines, 12 of 12 branches, 9 of 9 basis paths
   and 38 of 38 def-use pairs. The 12 condition outcomes, 2 condition combinations, 9
   MC/DC pairs and 1 loop class no tape reaches are infeasible in pytimeparse itself
   (`[white.reasons]` in the spec). On the port: 305 of 351 statements. staticcheck
   2026.2.2 with every check, and go vet: no findings.
3. **Artifact and security.** The module zip, built and served from a fresh folder,
   matched 28,010 of 28,010 tape calls and its example test passed. govulncheck v1.10.0
   found no vulnerability in code the port calls; 100 KB adversarial strings answered
   within 1 s; 10 MB inputs answered in 0.1 s with a peak of 55 MiB; the zip holds no
   secret or stray file.
4. **Mutation.** 432 mutants (now including `cmd/adapter/main.go`): 270 killed, 92
   survived, 49 unviable, 21 timed out (the machine was shared; a quieter run had 1). 84
   survivors are classified in the spec: 75 that the proof kit reviewed by hand, with
   their reasons, and 9 new ones in the adapter (buffer sizes, blank
   lines and infinite results, none of which a tape can show). An earlier run on a
   heavily loaded machine reported 5 of these as killed; a run under less load showed them
   surviving, so kills under heavy load are not trusted here. The 8 that stay unclassified
   are the `pySum` compensation mutants: they change the last bit of a float, the replay
   compares floats within a relative 1e-9, and `go test`'s exact replay kills 7 of them
   (the eighth needs an infinite sum). The gate therefore fails on mutation alone, for a
   limit of the replay's comparison rather than of the port.

## Release testing, continued (2026-12-04)

The earlier run was cut short by a restart; its last verdict was fail, on mutation only.

1. **Why the 8 `pySum` mutants survived.** The replay compares numbers within a relative
   1e-9, and every term of the float sum has the same sign, so dropping the compensation moves
   the answer by an ulp or two, far below that tolerance. Infinite sums cannot be recorded as
   JSON numbers at all.
2. **Exact oracle.** `qa/oracle/exact_repr.py` (copied into `qa/work/orig` by `qa/run.sh`)
   records `repr(timeparse(...))` as text under `exact_repr:timeparse_repr`; the adapter
   answers that name with `Result.String()` and `timeparse/tape_test.go` compares it the same
   way. Test first: `cmd/adapter/repr_test.go` failed (`unsupported`) before the adapter knew
   the name. The new pattern holds 22 calls: a compensation of exactly 1 (found by a
   300,000-case search), a large compensation, an overflow to plus and minus infinity, the
   repr() switch points 1e-4 and 1e16, ints, None and a TypeError.
3. **Each mutant checked by hand.** Before the run, each of the 8 was applied to a copy of
   the port and run on 5,006 float-path strings with the original's repr(): all 8 differ.
   In the run all 8 are killed, and so are 7 `floatRepr` mutants and one minus-infinity
   mutant that the spec had classified; those 8 entries were removed from the spec, and the
   adapter survivors renumbered (the adapter grew by 12 lines).
4. **Result.** `qa/run.sh`, full: all 24 techniques pass, verdict pass. Mutation: 436
   mutants, 300 killed, 83 survived (all classified), 51 unviable, 2 timed out; score 78.3%.
   No port bug was found; the new calls matched on the first replay.

## The release gate (2026-12-10)

The README check of `pgchangeling release-check` found 5 stale or missing claims: the
install line named v0.1.0, the call total and the result counts left out the 50 calls of
`shadow/kill.jsonl` (27,484 against 27,534), and `OPT` and `OPTSEP`, the two pattern
helpers pytimeparse exports, were not declared as not ported, nor was the API coverage
line there. The README was corrected; the install line names v0.1.2, the next tag, because
the README is part of the module. No source changed.
