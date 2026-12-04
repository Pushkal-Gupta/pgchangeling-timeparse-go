"""Record a tape of random calls to pytimeparse's timeparse().

The original is called inside the PGchangeling recorder, so the tape holds what
pytimeparse really answered. Inputs are built from random parts: durations in every
grammar the patterns accept (unit words in every spelling, clocks of every shape, signs,
separators, fractions), written with random case, spacing, Unicode digits and spaces, and
near misses of each (a unit it does not know, a part out of order, a clock with the wrong
number of digits, two dots in a number, stray text). A few calls pass something that is
not a string, or bind the arguments in unusual ways.

    python fuzz/gen_tape.py OUT.jsonl [N] [SEED] [--coverage]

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
    import pytimeparse
    import pytimeparse.timeparse as tp

UNITS = {
    "weeks": ["w", "wk", "wks", "week", "weeks"],
    "days": ["d", "dy", "dys", "day", "days"],
    "hours": ["h", "hr", "hrs", "hour", "hours"],
    "mins": ["m", "min", "mins", "minute", "minutes"],
    "secs": ["s", "sec", "secs", "second", "seconds"],
}
ORDER = list(UNITS)
WRONG_UNITS = ["y", "yr", "yrs", "year", "mo", "mos", "month", "ms", "us", "ns", "sx",
               "minz", "hourss", "dd", "weekss", "mn", "hs", "sek", "\u00b5s"]
# Characters re.IGNORECASE also accepts for some letters: the Kelvin sign for k, the
# long s for s, the dotted capital I and the dotless i for i.
FOLDS = {"k": "\u212a", "s": "\u017f", "i": "\u0130\u0131"}
SPACES = [" ", " ", " ", "  ", "\t", "\n", "\r\n", "\u00a0", "\u2003", "\u3000",
          "\x0b", "\x0c", "\x1c", "\u200b", "\u2028"]
ZEROS = [0x30, 0x660, 0x6F0, 0x966, 0x9E6, 0xE50, 0xFF10, 0x1D7CE, 0x1D7D8, 0x104A0]


def space(r: random.Random) -> str:
    k = r.random()
    if k < 0.45:
        return ""
    if k < 0.85:
        return " "
    return r.choice(SPACES)


def digits(r: random.Random, n: int) -> str:
    s = "".join(r.choice("0123456789") for _ in range(n))
    if r.random() < 0.05:
        z = r.choice(ZEROS)
        s = "".join(chr(z + int(c)) if r.random() < 0.7 else c for c in s)
    return s


def number(r: random.Random) -> str:
    k = r.random()
    if k < 0.45:
        return digits(r, r.randint(1, 3))
    if k < 0.75:
        return digits(r, r.randint(1, 3)) + "." + digits(r, r.randint(1, 4))
    if k < 0.8:
        return "." + digits(r, r.randint(1, 3))
    if k < 0.84:
        return digits(r, r.randint(1, 3)) + "."
    if k < 0.88:
        return digits(r, r.randint(10, 40))
    if k < 0.92:
        return digits(r, r.randint(10, 40)) + "." + digits(r, r.randint(1, 40))
    if k < 0.95:
        return r.choice([".", "..", "1.2.3", "1..2", "0.", ".0", "00", "007"])
    if k < 0.97:
        return digits(r, 1) + r.choice(["e5", "e-3", "_000", ",5", "-3", "+1"])
    return r.choice(["", "x", "one", "\u00bd", "\u00b2", "1\u00bd"])


def word(r: random.Random, w: str) -> str:
    k = r.random()
    if k < 0.6:
        return w
    if k < 0.75:
        return w.upper()
    out = []
    for c in w:
        if c in FOLDS and r.random() < 0.3:
            out.append(r.choice(FOLDS[c]))
        else:
            out.append(c.upper() if r.random() < 0.5 else c)
    return "".join(out)


def unit_expr(r: random.Random) -> str:
    parts = [u for u in ORDER if r.random() < 0.45] or [r.choice(ORDER)]
    if r.random() < 0.08:
        r.shuffle(parts)  # out of order: a near miss
    if r.random() < 0.04:
        parts.append(r.choice(ORDER))  # a unit twice
    out = []
    for i, u in enumerate(parts):
        w = r.choice(UNITS[u]) if r.random() > 0.04 else r.choice(WRONG_UNITS)
        piece = number(r) + space(r) + word(r, w)
        if i < len(parts) - 1:
            sep = r.random()
            if sep < 0.5:
                piece += space(r)
            elif sep < 0.9:
                piece += space(r) + r.choice(",/") + space(r)
            else:
                piece += r.choice([";", "&", " and ", "+", ",,", "-"])
        out.append(piece)
    return "".join(out)


def two(r: random.Random) -> str:
    k = r.random()
    if k < 0.9:
        return digits(r, 2)
    return digits(r, r.choice([1, 3]))  # the wrong width


def secs_part(r: random.Random) -> str:
    s = two(r)
    if r.random() < 0.3:
        s += "." + digits(r, r.randint(1, 6))
    elif r.random() < 0.03:
        s += r.choice([".", ".5.5", ",5"])
    return s


def clock_expr(r: random.Random) -> str:
    k = r.randint(0, 5)
    if k == 0:
        return digits(r, r.randint(1, 2)) + ":" + secs_part(r)
    if k == 1:
        return digits(r, r.randint(1, 4)) + ":" + two(r) + ":" + secs_part(r)
    if k == 2:
        return (digits(r, r.randint(1, 3)) + r.choice(":-") + two(r) + ":" + two(r) + ":"
                + secs_part(r))
    if k == 3:
        return ":" + secs_part(r)
    if k == 4:
        pre = ""
        if r.random() < 0.6:
            pre += number(r) + space(r) + word(r, r.choice(UNITS["weeks"])) + space(r)
            if r.random() < 0.3:
                pre += r.choice(",/") + space(r)
        if r.random() < 0.6:
            pre += number(r) + space(r) + word(r, r.choice(UNITS["days"])) + space(r)
        return pre + digits(r, r.randint(1, 3)) + ":" + two(r) + ":" + secs_part(r)
    # near misses: too many or too few fields, stray separators
    return r.choice([
        digits(r, 2) + "::" + digits(r, 2),
        digits(r, 1) + ":" + digits(r, 2) + ":" + digits(r, 2) + ":" + digits(r, 2) + ":"
        + digits(r, 2),
        digits(r, 2) + ":",
        ":",
        digits(r, 1) + "-" + digits(r, 2) + ":" + digits(r, 2),
        digits(r, 3) + ":" + digits(r, 2),
        digits(r, 1) + ":" + digits(r, 2) + "." ,
        digits(r, 1) + "h" + digits(r, 2) + ":" + digits(r, 2),
    ])


def text(r: random.Random) -> str:
    k = r.random()
    if k < 0.55:
        body = unit_expr(r)
    elif k < 0.9:
        body = clock_expr(r)
    elif k < 0.95:
        body = r.choice(["", " ", "\n", "abc", "1", "12", "+", "-", "now", "1 2", "1h 2",
                         "h", "1 h h", "5 years", "\u00e9", "1\x00s"])
    else:
        body = number(r)
    if r.random() < 0.25:
        sign = r.choice(["+", "-", "-", "+ ", "- ", " -", "--", "+-", "\u2212"])
        body = sign + space(r) + body
    if r.random() < 0.2:
        body = r.choice(SPACES) + body
    if r.random() < 0.2:
        body = body + r.choice(SPACES)
    if r.random() < 0.03:
        body = body + r.choice(["x", ".", "!", " ago", "s"])
    return body


def call(r: random.Random) -> None:
    f = tp.timeparse if r.random() < 0.9 else pytimeparse.parse
    k = r.random()
    if k < 0.02:
        sval = r.choice([5, 1.5, None, True, ["1s"], {"s": 1}, 0])
    else:
        sval = text(r)
    g = r.random()
    try:
        if g < 0.6:
            f(sval)
        elif g < 0.75:
            f(sval, "minutes")
        elif g < 0.85:
            f(sval, granularity="minutes")
        elif g < 0.9:
            f(sval=sval, granularity=r.choice(["seconds", "minutes"]))
        elif g < 0.96:
            f(sval, r.choice(["Minutes", "MINUTES", "minute", "minutes ", "hours", "", None,
                              1, "seconds"]))
        else:
            r.choice([
                lambda: f(),
                lambda: f(sval, "minutes", 1),
                lambda: f(sval, unit="s"),
                lambda: f(sval, sval=sval),
            ])()
    except Exception:
        pass


def finish(out: str) -> None:
    if PROBE:
        report = PROBE.report()
        write_report(coverage_path(out), report)
        print(f"coverage: lines {report['lines'][0]} of {report['lines'][1]}, branches "
              f"{report['branches'][0]} of {report['branches'][1]}", file=sys.stderr)


def main() -> int:
    out = sys.argv[1]
    n = int(sys.argv[2]) if len(sys.argv) > 2 else 5000
    seed = int(sys.argv[3]) if len(sys.argv) > 3 else 20261203
    r = random.Random(seed)
    with Recorder(["pytimeparse.timeparse:timeparse", "pytimeparse:parse"],
                  around=PROBE.during if PROBE else None) as rec:
        for _ in range(n):
            call(r)
    save_tape(out, rec.calls)
    finish(out)
    print(f"recorded {len(rec.calls)} call(s), skipped {rec.skipped}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
