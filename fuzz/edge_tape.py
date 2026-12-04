"""Record a tape of hand-picked hard cases for pytimeparse's timeparse().

- every Unicode decimal digit block, in a unit expression, a fraction and a clock
- every character Python counts as a space, between parts, around the sign and at the
  ends, and characters that look like spaces but are not
- every spelling of every unit with each letter swapped for each character
  re.IGNORECASE accepts for it (the Kelvin sign, the long s, the dotted and dotless i)
- signs: doubled, mixed, alone, and the Unicode minus sign
- huge numbers: around int()'s 4,300-digit limit in every place a number goes, around
  Decimal's 28 digits (ties, carries), floats that round, overflow to infinity, and one
  number of a million digits that makes Decimal raise Overflow
- floats whose sum depends on how sum() adds them
- granularity "minutes" on every clock shape, and granularity values that are not
  "minutes"
- line ends, which "$" in the patterns treats specially

    python fuzz/edge_tape.py OUT.jsonl [--coverage]

pytimeparse and the PGchangeling recorder (pgchangeling, or pgoblin.changeling)
must be importable.
"""

from __future__ import annotations

import random
import sys
from contextlib import nullcontext

try:
    from pgchangeling import Recorder, save_tape
    from pgchangeling.cover import CoverageProbe, coverage_path, write_report
except ImportError:  # the same recorder, as PGoblin ships it
    from pgoblin.changeling import Recorder, save_tape
    from pgoblin.changeling.cover import CoverageProbe, coverage_path, write_report

# --coverage: branch coverage of the original, measured inside recorded calls and during
# its import, written to <OUT>.coverage.json. The tape is the same with or without it.
PROBE = None
if "--coverage" in sys.argv:
    sys.argv.remove("--coverage")
    PROBE = CoverageProbe(["pytimeparse.timeparse", "pytimeparse"])
with PROBE.during() if PROBE else nullcontext():
    import pytimeparse.timeparse as tp

UNITS = ["w", "wk", "wks", "week", "weeks", "d", "dy", "dys", "day", "days", "h", "hr",
         "hrs", "hour", "hours", "m", "min", "mins", "minute", "minutes", "s", "sec",
         "secs", "second", "seconds"]
FOLDS = {"k": ["K", "\u212a"], "s": ["S", "\u017f"], "i": ["I", "\u0130", "\u0131"]}


def all_chars() -> list[str]:
    return [chr(c) for c in range(sys.maxunicode + 1) if not 0xD800 <= c <= 0xDFFF]


def cases() -> list[tuple[object, ...]]:
    out: list[tuple[object, ...]] = []
    add = out.append
    chars = all_chars()

    # Unicode digits: one call per block, in every place a digit goes.
    zeros = [ord(c) for c in chars if c.isdecimal() and int(c) == 0]
    for z in zeros:
        d = [chr(z + i) for i in range(10)]
        add((d[1] + d[2] + " m",))
        add((d[1] + "." + d[5] + " h",))
        add((d[3] + d[0] + "." + d[2] + d[5] + "s",))
        add((d[1] + ":" + d[3] + d[0],))
        add((d[1] + ":" + d[3] + d[0], "minutes"))
        add((d[1] + "-" + d[0] + d[2] + ":" + d[0] + d[3] + ":" + d[0] + d[4] + "." + d[5],))
        add((":" + d[4] + d[2],))
    # digits that are not decimal: superscripts, fractions, Roman numerals, CJK numerals
    for c in ["\u00b2", "\u00bd", "\u2155", "\u2160", "\u4e00", "\u2460", "\U0001f100"]:
        add((c + " s",))
        add(("1" + c + " s",))

    # Spaces: every character str.isspace() accepts, and some it does not.
    spaces = [c for c in chars if c.isspace()]
    for sp in spaces + ["\u200b", "\ufeff", "\u180e", "\u2060", "\x00"]:
        add(("1h" + sp + "2m",))
        add((sp + "-" + sp + "5s" + sp,))
        add(("3" + sp + "days" + sp + "," + sp + "4" + sp + "hours",))
        add((sp,))
        add(("1:30" + sp, "minutes"))
        add(("1" + sp + "week" + sp + "2:03:04",))

    # Case folding: each letter of each unit, replaced by each of its variants.
    for u in UNITS:
        add(("7 " + u.upper(),))
        for i, c in enumerate(u):
            for f in FOLDS.get(c, []):
                add(("7 " + u[:i] + f + u[i + 1:],))
                add(("1.5 " + u[:i] + f + u[i + 1:] + " 2s",))
    for c in "\u0130\u0131\u212a\u017f\u1e9e\u00df\u03c3\u03c2":
        add(("2 " + c,))

    # Signs.
    for s in ["+", "-", "+-", "-+", "--", "++", "- -", "+ +", "\u2212", "\uff0d", "\u2013",
              "- \n", "\t+\t", "-\u3000"]:
        for body in ["5s", "1:30", "1.5 m", ":05", "", "1 day 2:03:04"]:
            add((s + body,))
    add(("+",))
    add(("-",))

    # Huge numbers around int()'s 4,300-digit limit, in every place a number goes.
    for n in [4299, 4300, 4301]:
        big = "1" * n
        zpad = "0" * (n - 1) + "7"
        for u in ["s", "m", "h", "d", "w"]:
            add((big + " " + u,))
            add((zpad + " " + u,))
        add((zpad + ":00:00",))
        add((zpad + "-00:00:00",))
        add((zpad + ":00:00:00",))
        add(("1.5 m " + zpad + " s",))  # Decimal path, int() of the seconds
        add(("1 m " + zpad + ".5 s",))  # float path
        add((big + ".5 m",))  # Decimal path, a result past 4,300 digits is skipped
        add(("0." + big + " m",))
    # Decimal's 28 digits: lengths around it, ties, and carries.
    r = random.Random(28)
    for n in range(24, 34):
        for u in ["m", "h", "d", "w"]:
            for _ in range(4):
                whole = "".join(r.choice("0123456789") for _ in range(n))
                add((whole + "." + str(r.randint(0, 99)) + u,))
            add(("9" * n + ".9" + u,))
            add(("0." + "9" * n + " " + u,))
            add(("1" + "0" * (n - 2) + "5." + "0" + u,))
            add(("4" * n + ".5 " + u + " 3 s",))
    for frac in ["5", "25", "75", "125", "0416666666666666666666666666666667", "05"]:
        add(("0." + frac + " w 0." + frac + " d 0." + frac + " h 0." + frac + " m",))
    # Floats: rounding, overflow to infinity, underflow, signed zero.
    for n in [15, 16, 17, 18, 22, 300, 308, 309, 310, 400]:
        add(("9" * n + ".5 s",))
        add(("1" + "0" * n + ".1 m 0.5 s",))
    add(("0." + "0" * 330 + "1 s",))
    add(("0." + "0" * 400 + "1 s",))
    add(("1.7976931348623157" + "0" * 292 + ".0 s",))
    add(("-0.0 s",))
    add(("-0 s",))
    add(("-0.0 m 0.0 s",))
    add(("+0.000 s",))
    # Floats where the order and compensation of sum() show.
    r = random.Random(1)
    for _ in range(600):
        parts = []
        for u in ["w", "d", "h", "m", "s"]:
            if r.random() < 0.8 or u == "s":
                parts.append(f"{r.random() * 10 ** r.randint(-3, 6):.{r.randint(1, 17)}f}{u}")
        add((" ".join(parts),))
    for e in ["0.1w 0.1d 0.1h 0.1m 0.1s", "1e16", "10000000000000000 s"]:
        add((e,))
    add(("100000000000000000 h 0.1 m 1.1 s",))
    add(("0.3 h 0.0000000000000001 m 0.1 s",))

    # Granularity "minutes" on every clock shape, and other granularity values.
    for t in ["1:30", "01:30", "1:30.5", "-1:30", "1:3", "12:34", "123:45", ":30",
              "1:30:00", "1-02:03:04", "1:02:03:04", "1 day 1:30", "1 week 2:03:04",
              "1h 1:30", "1:30 ", "1:30\n", "1.0:30", "1 m", "1.5 m", ":30.5", "0:00",
              "99:99", "+ 7:07"]:
        for g in ["minutes", "seconds", "Minutes", "MINUTES", " minutes", "minute", "",
                  None, 1, True, ["minutes"]]:
            add((t, g))
    # Line ends.
    for t in ["5s\n", "5s\n\n", "\n5s", "5s\r", "5s\r\n", "1:30\n", "1\n:30", "5\ns",
              "5s\nx", "x\n5s", "1 day\n2:03:04", "\n", "\n\n"]:
        add((t,))
    return out


def odd_calls(f) -> None:
    for args, kwargs in [
        ((), {}), ((5,), {}), ((5.5,), {}), ((None,), {}), ((True,), {}), ((["1s"],), {}),
        (({"s": 1},), {}), (("1s", "minutes", "x"), {}), (("1s",), {"unit": "s"}),
        (("1s",), {"sval": "2s"}), ((), {"sval": "1:30", "granularity": "minutes"}),
        ((), {"granularity": "minutes"}), (("1s",), {"granularity": "minutes"}),
    ]:
        try:
            f(*args, **kwargs)
        except Exception:
            pass


def mutant_cases() -> list[tuple[object, ...]]:
    """Calls that the first mutation check showed missing (see the README's "Proof")."""
    k = "166666666666666666666666666"  # 60 * k has 28 digits
    out: list[tuple[object, ...]] = []
    for sign in ["", "-"]:
        # Decimal rounds the product to 28 digits, ties to even: 60 * k + 7.5 rounds up
        # (7 is odd), 60 * k + 22.5 stays (22 is even).
        out.append((sign + k + ".125 m",))
        out.append((sign + k + ".375 m",))
        # 60 * this is 9999999999999999999999999999.99975: rounding carries to 10**28.
        out.append((sign + k + ".6666625 m",))
    # int() refuses more than 4,300 digits, so the pattern is skipped and the answer is
    # None, also with a minus sign in front.
    out.append(("-" + "1" * 4301 + " s",))
    out.append(("-1.5 m " + "1" * 4301 + " s",))
    # A product whose adjusted exponent is exactly 1,000,000, one past Emax: Overflow.
    out.append(("2" + "0" * 999_998 + ".5 m",))
    return out


def finish(out: str) -> None:
    if PROBE:
        report = PROBE.report()
        write_report(coverage_path(out), report)
        print(f"coverage: lines {report['lines'][0]} of {report['lines'][1]}, branches "
              f"{report['branches'][0]} of {report['branches'][1]}", file=sys.stderr)


def main() -> int:
    out = sys.argv[1]
    with Recorder(["pytimeparse.timeparse:timeparse"],
                  around=PROBE.during if PROBE else None) as rec:
        for c in cases():
            try:
                tp.timeparse(*c)
            except Exception:
                pass
        odd_calls(tp.timeparse)
        # A million digits: Decimal raises Overflow, which timeparse does not catch.
        try:
            tp.timeparse("1" * 1_000_001 + ".5 m")
        except Exception:
            pass
        # Added after the mutation check (README, "Proof"): calls that kill mutants the
        # calls above let through. Recorded last, so the earlier calls keep their order.
        for c in mutant_cases():
            try:
                tp.timeparse(*c)
            except Exception:
                pass
    save_tape(out, rec.calls)
    finish(out)
    print(f"recorded {len(rec.calls)} call(s), skipped {rec.skipped} that do not fit in "
          f"JSON", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
