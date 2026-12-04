# Release testing: pgchangeling-timeparse-go 0.1.0

Port of pytimeparse 1.1.10 to go. Verdict: **pass**, 2026-12-04.

| Technique | Family | Result | Cases | Passed | Measure |
|---|---|---|---:|---:|---|
| ep | black | ok | 73 | 73 | cases matching the original: 73 of 73 |
| bva | black | ok | 46 | 46 | cases matching the original: 46 of 46 |
| decision | black | ok | 8 | 8 | cases matching the original: 8 of 8 |
| state | black | not applicable | 0 | 0 |  |
| usecase | black | ok | 13 | 13 | cases matching the original: 13 of 13 |
| errorguess | black | ok | 24 | 24 | cases matching the original: 24 of 24 |
| pairwise | black | ok | 36 | 36 | value pairs covered by the rows: 36 of 36 |
| fuzz | black | ok | 200 | 200 | cases matching the original: 200 of 200 |
| statement | white | ok | 25599 | 25599 | lines of the ported functions run on the original: 25 of 25 |
| branch | white | ok | 25599 | 25599 | branches of the ported functions taken on the original: 12 of 12 |
| path | white | ok | 25599 | 25599 | basis paths taken (V = cyclomatic complexity per function): 9 of 9 |
| condition | white | ok | 25599 | 25599 | condition outcomes seen (each atomic condition true and false): 38 of 50 |
| mcc | white | ok | 25599 | 25599 | condition combinations seen (short-circuit vectors, decisions with at most 4 conditions): 24 of 26 |
| mcdc | white | ok | 25599 | 25599 | conditions shown to independently affect their decision: 16 of 25 |
| loop | white | ok | 25599 | 25599 | loop iteration classes reached (0, 1, 2, many): 3 of 4 |
| dataflow | white | ok | 25599 | 25599 | def-use pairs exercised (all-uses: c-uses, and p-uses per branch): 38 of 38 |
| mutation | white | ok | 436 | 300 | mutants killed: 300 of 383 |
| static | white | ok | 2 | 2 | open findings (of all findings): 0 of 0 |
| matrix | gray | ok | 1 | 1 | functions at the depth their risk requires: 1 of 1 |
| regression | gray | ok | 28032 | 28032 | calls matching on every tape: 28032 of 28032 |
| pattern | gray | ok | 139 | 139 | cases matching the original: 139 of 139 |
| oat | gray | ok | 9 | 9 | cases matching the original: 9 of 9 |
| artifact | gray | ok | 28033 | 28033 | tape calls and examples passing on the installed artifact: 28033 of 28033 |
| security | gray | ok | 22 | 22 | security checks passed: 4 of 4 |

## Details

### ep

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/ep.jsonl`. Side: both.


### bva

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/bva.jsonl`. Side: both.


### decision

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/decision.jsonl`. Side: both.


### state

Not applicable: timeparse() keeps no state between calls: its patterns and multipliers are module constants built at import, and each answer depends only on the arguments.

### usecase

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/usecase.jsonl`. Side: both.


### errorguess

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/errorguess.jsonl`. Side: both.


### pairwise

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/pairwise.jsonl`. Side: both.

- the rows cover 36 of 36 value pairs

### fuzz

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/fuzz.jsonl`. Side: both.

- seed 0, 200 case(s) per function

### statement

Bar: Every reachable line of each ported function runs on the original under the tapes, or is listed with a reason; the port's unreached lines are listed.
Tape: `shadow/qa/*.jsonl`. Side: both.

- 25 of 25 lines of the ported functions run on the original. On the port (go version go1.27.1 darwin/arm64 test -coverprofile): 311 of 356 statements
- 35 unreached block(s) listed in the detail. Detail: qa/white/statement.json.

### branch

Bar: Every branch of each ported function is taken on the original, or listed with a reason; the port's branch coverage is reported where its tool has it.
Tape: `shadow/qa/*.jsonl`. Side: both.

- 12 of 12 branches of the ported functions taken on the original. On the port (go version go1.27.1 darwin/arm64 test -coverprofile): 311 of 356 statements
- 35 unreached block(s) listed in the detail. Detail: qa/white/branch.json.

### path

Bar: Each ported function's basis set (V linearly independent paths, McCabe) is taken, or each path not taken is listed with a reason. Full path coverage is infinite once a loop can repeat, so the basis set is the measure.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 9 of 9 basis paths taken (V = cyclomatic complexity per function). 438 call(s) left through an exception or a finally block and are not counted as paths. Detail: qa/white/path.json.

### condition

Bar: Every atomic condition in the ported functions is seen both true and false on the original, or listed with a reason.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 38 of 50 condition outcomes seen (each atomic condition true and false). Unreached, 0 without a reason: pytimeparse.timeparse:timeparse@L165d0c0:false, pytimeparse.timeparse:timeparse@L186d7c0:true, pytimeparse.timeparse:_interpret_as_minutes@L109d0c2:false, pytimeparse.timeparse:_interpret_as_minutes@L109d0c3:true, pytimeparse.timeparse:_interpret_as_minutes@L109d0c3:false, pytimeparse.timeparse:_interpret_as_minutes@L109d0c4:false, pytimeparse.timeparse:_interpret_as_minutes@L109d0c5:true, pytimeparse.timeparse:_interpret_as_minutes@L109d0c5:false, and 4 more. Detail: qa/white/condition.json.

### mcc

Bar: Every feasible combination of condition values (as Python's short-circuit evaluation can produce them) is seen for each decision with at most 4 conditions, or listed with a reason; larger decisions are reported.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 24 of 26 condition combinations seen (short-circuit vectors, decisions with at most 4 conditions). Unreached, 0 without a reason: pytimeparse.timeparse:timeparse@L165d0:F, pytimeparse.timeparse:timeparse@L186d7:T--. 1 decision(s) with more than 4 conditions are reported, not required. A vector shows T, F or - (not evaluated) per condition. Detail: qa/white/mcc.json.

### mcdc

Bar: Each atomic condition has an independence pair on the original: unique-cause MC/DC (other conditions equal, short-circuited ones as don't-care), else masking MC/DC; or it is listed with a reason. Measured on the original only.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 16 of 25 conditions shown to independently affect their decision. Unreached, 0 without a reason: pytimeparse.timeparse:timeparse@L165d0c0:mcdc, pytimeparse.timeparse:timeparse@L186d7c0:mcdc, pytimeparse.timeparse:_interpret_as_minutes@L109d0c2:mcdc, pytimeparse.timeparse:_interpret_as_minutes@L109d0c3:mcdc, pytimeparse.timeparse:_interpret_as_minutes@L109d0c4:mcdc, pytimeparse.timeparse:_interpret_as_minutes@L109d0c5:mcdc, pytimeparse.timeparse:_interpret_as_minutes@L109d0c6:mcdc, pytimeparse.timeparse:_interpret_as_minutes@L109d0c7:mcdc, and 1 more. 16 unique-cause, 0 masking. Measured on the original only: no MC/DC tool for the port's language is wired in. Detail: qa/white/mcdc.json.

### loop

Bar: Each for and while loop in the ported functions runs 0, 1, 2 and many (3 or more) times on the original where feasible; an infeasible class is listed with a reason. Comprehensions are not counted as loops.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 3 of 4 loop iteration classes reached (0, 1, 2, many). Unreached, 0 without a reason: pytimeparse.timeparse:timeparse@L168:0. Most iterations seen in one entry: 5. Detail: qa/white/loop.json.

### dataflow

Bar: All-uses: every def-use pair of a local variable in the ported functions is exercised on the original, or listed with a reason (all-defs follows).
Tape: `shadow/qa/*.jsonl`. Side: original.

- 38 of 38 def-use pairs exercised (all-uses: c-uses, and p-uses per branch). All-defs: 11 of 11 definitions reach a use. Detail: qa/white/dataflow.json.

### mutation

Bar: the mutation score is reported and every surviving mutant is classified as equivalent or unreachable with a reason.
Tape: `shadow/qa/*.jsonl`. Side: port.

- 436 mutant(s): 300 killed, 83 survived, 51 unviable, 2 timed out; score 78.3%
- classified survivor cmd/adapter/main.go:23 '1' -> '2': equivalent, The size of the input buffer only; ReadBytes grows past it, so every line is read whole whatever the size.
- classified survivor cmd/adapter/main.go:23 '1' -> '0': equivalent, The size of the input buffer only; bufio raises a size below 16 to 16 and ReadBytes grows past it, so every line is read whole.
- classified survivor cmd/adapter/main.go:23 '20' -> '21': equivalent, The size of the input buffer only; ReadBytes grows past it, so every line is read whole whatever the size.
- classified survivor cmd/adapter/main.go:23 '20' -> '19': equivalent, The size of the input buffer only; ReadBytes grows past it, so every line is read whole whatever the size.
- classified survivor cmd/adapter/main.go:27 '>' -> '>=': unreachable, Changes only what the adapter does with a blank line (it would answer one); the replay sends exactly one non-empty JSON request per line and never a blank one.
- classified survivor cmd/adapter/main.go:27 '0' -> '1': unreachable, Changes only lines of one non-space byte; every request the replay sends is a JSON object, at least two bytes long.
- classified survivor cmd/adapter/main.go:66 '0' -> '1': unreachable, Changes only how an infinite number is written for the plain names; the recorder cannot write an infinite number to a tape, so no recorded call has one to compare. (exact_repr:timeparse_repr answers before this line, with the text 'inf', and its tape does hold infinite sums.)
- classified survivor cmd/adapter/main.go:68 '>' -> '>=': unreachable, Changes only the sign written for an infinite number from the plain names, which the recorder cannot write to a tape; exact_repr:timeparse_repr answers before this line.
- classified survivor cmd/adapter/main.go:68 '0' -> '1': unreachable, Changes only the sign written for an infinite number from the plain names, which the recorder cannot write to a tape; exact_repr:timeparse_repr answers before this line.
- classified survivor timeparse/call.go:10 'true' -> 'false': unreachable, No recorded call can reach it: drops the bare name 'timeparse', which the port accepts for Go callers; the original has no function by that name, so no tape can record a call to it
- classified survivor timeparse/call.go:11 'true' -> 'false': unreachable, No recorded call can reach it: drops the bare name 'parse'; as above, the original has no such name to record
- classified survivor timeparse/decimal.go:18 '999999' -> '999998': unreachable, No recordable call can show it: Emax one lower overflows where Python returns an int of about a million digits, which the recorder cannot write as JSON, so no recorded call can tell
- classified survivor timeparse/decimal.go:30 '||' -> '&&': equivalent, A second dot or an empty number also fails big.Int.SetString on the next line, so parseDecimal still answers false (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:35 'false' -> 'true': equivalent, Unreachable: the patterns only capture digits and dots, and the line above has removed the dots, so SetString never fails here (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:42 '1' -> '2': equivalent, NumDigits(0) is only compared with 28 and only used for a non-zero coefficient in the overflow check; 1, 2 and 0 give the same answers (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:42 '1' -> '0': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:45 '1' -> '0': equivalent, The estimate one lower is corrected by the d + 1 branch, so numDigits still returns the right count (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:47 '<' -> '<=': equivalent, Differs only for an exact power of ten, where it counts one digit fewer; the value kept is the same (10**28 is not rounded, which loses nothing), and only the Emax check at about a million digits could see it (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:47 '0' -> '1': equivalent, Differs only for an exact power of ten, where it counts one digit fewer; the value kept is the same (10**28 is not rounded, which loses nothing), and only the Emax check at about a million digits could see it. (Reason from the hand review in shadow/verification.json; it passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:50 '>=' -> '>': equivalent, Unreachable branch: the bit-length estimate is never below the true digit count, so the + 1 correction never applies (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:50 '0' -> '1': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:51 '+' -> '-': equivalent, In the branch that is never taken (see line 50) (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:51 '1' -> '2': equivalent, In the branch that is never taken (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:51 '1' -> '0': equivalent, In the branch that is never taken (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:60 '>' -> '>=': equivalent, Rounding a 28-digit coefficient to 28 digits drops nothing (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:73 '-' -> '+': unreachable, No recordable call can show it: overflows two exponents early, where Python returns an int of about a million digits that the recorder cannot write
- classified survivor timeparse/decimal.go:73 '1' -> '0': unreachable, No recordable call can show it: overflows one exponent early; Python's answer there cannot be recorded (see line 18)
- classified survivor timeparse/decimal.go:73 '>' -> '>=': unreachable, No recordable call can show it: overflows one exponent early; Python's answer there cannot be recorded
- classified survivor timeparse/decimal.go:80 '+' -> '-': equivalent, The other factor is always a multiplier with exponent 0 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:85 '>' -> '>=': equivalent, With equal exponents the two operands are only swapped, and addition commutes (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:94 '>=' -> '>': equivalent, At exponent 0 the other branch divides by 10**0, the same integer (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/decimal.go:94 '0' -> '1': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:21 '+' -> '-': equivalent, Translate only runs on pytimeparse's fixed patterns, where no backslash is the last character (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:21 '1' -> '2': equivalent, As above: no backslash is among the last two characters of a pattern (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:21 '1' -> '0': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:21 '<' -> '<=': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:42 '<=' -> '<': equivalent, No unit or pattern letter outside a group name is 'z' (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:70 '0' -> '1': equivalent, The branch is for one-rune ranges, where r[0] equals r[1] (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:91 '<' -> '<=': equivalent, U+0080 is not a decimal digit either way (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:91 '||' -> '&&': equivalent, DigitValue only sees text the patterns captured as digits and dots, so a non-ASCII rune here is always a digit (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:92 '0' -> '1': equivalent, The value is ignored when the second result is false (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:102 '0' -> '1': equivalent, Unreachable: the float path always has the seconds term (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:107 '>=' -> '>': equivalent, When |f| equals |x| both formulas give the same compensation (0) (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:126 '1' -> '2': equivalent, Math.IsInf only looks at the sign of its second argument (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:128 '1' -> '2': equivalent, Math.IsInf only looks at the sign of its second argument (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:128 '1' -> '0': equivalent, Unreachable: the case above already took every infinity (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:131 '1' -> '2': equivalent, Any negative precision asks strconv for the shortest digits (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:136 '1' -> '2': equivalent, The mantissa has one dot (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:147 '<' -> '<=': equivalent, The exponent branch never sees exponent 0 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/py.go:147 '0' -> '1': equivalent, The exponent branch of floatRepr runs only for exponents below -4 or from 16 up, so it never sees exponent 0, the one value where exp < 0 and exp < 1 differ.
- classified survivor timeparse/timeparse.go:135 '<' -> '<=': equivalent, sign is only ever 1 or -1, so sign < 0 and sign <= 0 agree.
- classified survivor timeparse/timeparse.go:135 '0' -> '1': equivalent, Sign is only ever 1 or -1 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:150 '1' -> '2': equivalent, Only the sign of sign is used (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:150 '1' -> '0': equivalent, Only sign < 0 is tested, and 0 is not below 0 either (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:153 '1' -> '2': equivalent, Only sign < 0 is tested (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:174 '1' -> '2': equivalent, Callers only test the index against 0 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:185 '||' -> '&&': equivalent, A string with exactly one colon and a minutes field can only match the m:ss pattern, which has no hours, days or weeks, so those three tests never decide (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:185 '||' -> '&&': equivalent, A string with exactly one colon and a minutes field can only match the m:ss pattern, which has no hours, days or weeks, so those three tests never decide (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:191 '>=' -> '>': equivalent, In the m:ss pattern the seconds field is second, never at index 0 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:191 '0' -> '1': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:195 '>=' -> '>': equivalent, The m:ss pattern has no hours field, so the lookup is -1 either way (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:195 '0' -> '1': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:201 '>=' -> '>': equivalent, The seconds field is at index 1 here, never 0 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:201 '0' -> '1': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:209 'false' -> 'true': equivalent, IsDigits never sees an empty string: every captured field has at least one character (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:256 'false' -> 'true': equivalent, The caller returns the error before it looks at ok (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:264 'false' -> 'true': equivalent, The caller returns the error before it looks at ok (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:268 '<' -> '<=': equivalent, The Decimal path never has the seconds field at index 0: the only pattern where it is first (:ss) has no other field (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:268 '0' -> '1': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:271 'false' -> 'true': equivalent, Unreachable, as the comment above it says (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:311 '1' -> '2': equivalent, Strconv.ParseFloat refuses two dots and a lone dot too (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:311 '||' -> '&&': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:312 '0' -> '1': equivalent, The value is ignored when the second result is false (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:314 '64' -> '65': equivalent, ParseFloat treats every bit size other than 32 as 64 (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:314 '64' -> '63': equivalent, As above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:316 '&&' -> '||': equivalent, ParseFloat's error is always a *NumError, so ok is always true (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:316 '==' -> '!=': unreachable, No recordable call can show it: turns an overflow to infinity into a skipped pattern (None); Python's answer, an infinite float, is one the recorder cannot write
- classified survivor timeparse/timeparse.go:317 'true' -> 'false': unreachable, No recordable call can show it: as above: only an infinite result changes
- classified survivor timeparse/timeparse.go:319 '0' -> '1': equivalent, The value is ignored when the second result is false (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:319 'false' -> 'true': equivalent, Unreachable: the dot checks above leave ParseFloat only overflow to report (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:326 'true' -> 'false': equivalent, Always takes the slow path, which gives the same text (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:327 '0' -> '1': equivalent, A non-ASCII rune is at least two bytes, all 0x80 or above, so starting at the second byte still finds it (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- classified survivor timeparse/timeparse.go:328 '>=' -> '>': equivalent, A non-ASCII rune has a lead byte of 0xC2 or above (Reason from the hand review recorded in shadow/verification.json; the mutant also passes go test's exact replay of every tape.)
- timed-out mutants count as neither killed nor survived

### static

Bar: Zero findings at the strict setting on the port, or each one suppressed with a reason; every tool ran.

- 0 open finding(s) of 0. Tools: go vet go version go1.27.1 darwin/arm64, staticcheck staticcheck 2026.2.2 (0.8.2). Detail: qa/white/static.json.

### matrix

Bar: each function has at least the cases its risk level requires (low 5, medium 20, high 50), and every one of them matches.

- pytimeparse.timeparse:timeparse risk 3x3=9 high: needs 50, has 25599, 25599 match

### regression

Bar: the impacted functions' calls replay first, then every tape replays, and every call matches.
Tape: `shadow/qa/*.jsonl`. Side: both.

- no release tag yet: every function counts as impacted
- impacted: pytimeparse.timeparse:timeparse
- impacted first: 25599 of 25599 call(s) match
- then everything: 28032 of 28032 call(s) on 13 tape(s) match

### pattern

Bar: every generated case runs on the original and the port gives the same answer.
Tape: `shadow/qa/pattern.jsonl`. Side: both.

- float from LOG.md: 'count below is exact, from `go test`, which compares an int as an int and a float bit for'
- unicode from LOG.md: 'original before the first replay: the Unicode sets behind `\\d`, `\\s` and `re.IGNORECASE`'
- regex from LOG.md: 'original before the first replay: the Unicode sets behind `\\d`, `\\s` and `re.IGNORECASE`'
- bigint from LOG.md: 'result larger than the largest float (about 1.8e308) makes it raise `OverflowError` and'

### oat

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/oat.jsonl`. Side: both.

- pytimeparse.timeparse:timeparse: L9, 9 runs for levels [3, 3]

### artifact

Bar: the release artifact builds, installs in a fresh environment, and the installed copy passes every tape and README example.
Tape: `shadow/qa/*.jsonl`. Side: artifact.

- build: Go module zip from the files git tracks
- prepare: go build -o adapter ./cmd/adapter -> exit 0
- tapes on the installed copy: 28032 of 28032 call(s) match
- go test -run ^Example in the module zip -> exit 0
- README examples: 1 of 1 pass

### security

Bar: no known vulnerable dependency, no input taking over 1 s on a 100 KB adversarial string, no crash or hang on a 10 MB input within the time and memory limits, no secret or stray file in the package.

- govulncheck ./... -> exit 0
- pytimeparse.timeparse:timeparse sval at about 10 MB: answered in 0.1s, peak 55 MiB
- pytimeparse.timeparse:timeparse granularity at about 10 MB: answered in 0.1s, peak 55 MiB
- backtracking probe: 16 of 16 adversarial 100 KB input(s) answered within 1s
- scanned github.com_Pushkal-Gupta_pgchangeling-timeparse-go@v0.0.0-qa.zip: no secrets or stray files

## Tools

- coverage: 7.18.0
- coverage.py: 7.18.0
- git: git version 2.50.1 (Apple Git-155)
- go: go version go1.27.1 darwin/arm64 test -coverprofile
- go vet: go version go1.27.1 darwin/arm64
- govulncheck: Go: go1.27.1
- pgchangeling: 0.3.0
- pydantic: 2.14.4
- python: 3.14.7
- staticcheck: staticcheck 2026.2.2 (0.8.2)
- uv: uv 0.13.6 (329bf9448 2026-10-26 aarch64-apple-darwin)
