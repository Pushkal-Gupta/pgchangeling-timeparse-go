"""Record shadow/kill.jsonl: calls that kill mutants of the port the other tapes let through.

Every expected answer is recorded from the original, pytimeparse 1.1.10, with the
PGchangeling recorder; nothing here is written by hand. Two kinds of call:

- `pytimeparse.timeparse:timeparse`, recorded as the other tapes are;
- `exact_repr:timeparse_repr` (qa/oracle/exact_repr.py): repr() of the original's answer
  as text, so the replay compares a float digit for digit (the replay's own number
  comparison allows a relative 1e-9), sees an infinite float (which JSON cannot hold), and
  sees an int of more than 4,300 digits (which the recorder cannot write as a number).

    PYTHONPATH=qa/oracle:<dir holding pytimeparse 1.1.10> python fuzz/kill_tape.py OUT.jsonl

The groups below say which mutants of the port each one is for (see
shadow/verification.json, "mutation").
"""

from __future__ import annotations

import sys

try:
    from pgchangeling import Recorder, save_tape
except ImportError:  # the same recorder, as PGoblin ships it
    from pgoblin.changeling import Recorder, save_tape

import exact_repr
import pytimeparse.timeparse as tp

PLAIN = "pytimeparse.timeparse:timeparse"
EXACT = "exact_repr:timeparse_repr"


def cases() -> list[tuple[str, tuple[object, ...]]]:
    out: list[tuple[str, tuple[object, ...]]] = []

    def exact(*args: object) -> None:
        out.append((EXACT, args))

    # Float sums, compared exactly (timeparse/py.go pySum). Neumaier's compensation moves
    # these answers by a last bit or two: t := f - x instead of f + x (line 106), and the
    # compensation dropped (line 114: c == 0, IsInf instead of !IsInf, IsNaN instead of
    # !IsNaN). Found by a search over random float sums; the answers are the original's.
    for s in ["0.6 d 55327.8 h 57394.4198878367200394 m 744020906463.61686932 s",
              "23.9109153008 h 794120449492.73169764747261017 s",
              "4.36056483 h 79.361153 m 9330196.167379 s",
              "56688231833028549.61 h 97482.6456078907032 m 810550810327562711.481407712633 s",
              "2264110472458389.795914 w 9492800.317 d 99836799.436388 s",
              "74130845.769508583152 w 12245929272164428.9930 h "
              "434879352572497501.163346 m 57277802.9554915 s"]:
        exact(s)
        exact("-" + s)
    # A compensation of exactly 1 (line 114, c != 1): the weeks term is an even number
    # between 2**53 and 2**54, where floats are 2 apart; 60 * 0.016666666666666666 is 1.0,
    # which rounds away as a tie, and the final + c rounds up to the next float.
    for s in ["21863165612 w 0.016666666666666666 m 6.0 s",
              "29317656099 w 0.016666666666666666 m 6.0 s",
              "20784663526 w 0.016666666666666666 m 2.0 s"]:
        exact(s)
    # A sum of finite terms that overflows: the compensation is minus infinity and must
    # not be added (line 114: || for &&, IsInf(c, 1)); Python answers inf, not nan.
    big_w = "2" + "0" * 302 + ".0 w "  # 1.2096e308 seconds
    big_d = "1" + "0" * 303 + ".0 d "  # 8.64e307 seconds
    # In the first the overflow comes before the last term, so the compensation ends as nan.
    for s in [big_w + big_d + "1.5 s", big_w + "6" + "0" * 307 + ".0 s",
              big_d + "1" + "0" * 308 + ".0 s"]:
        exact(s)
        exact("-" + s)
    # One number that overflows float() to infinity (timeparse.go pyFloat, lines 316 and
    # 317), and minus infinity written as repr() writes it (py.go floatRepr, line 126).
    for s in ["1" * 400 + ".5 s", "1" * 309 + ".5 s", "1 m " + "9" * 400 + ".25 s"]:
        exact(s)
        exact("-" + s)
    # Where repr() switches between positional and exponent notation (py.go line 141):
    # exponents -5 and -4, 15 and 16.
    for s in ["0.0001 s", "0.00001 s", "0.00012 s", "0.000099 s", "9999999999999999.5 s",
              "99999999999999999.5 s", "1234567890123456.5 s", "1000000000000000.5 s",
              "10000000000000000.5 s", "0.5 m 1666666666666666.5 s"]:
        exact(s)
        exact("-" + s)
    # Decimal's Emax 999999 (decimal.go lines 18 and 73): products whose adjusted exponent
    # is exactly 999999 and 999998 do not overflow; the answer is an int of about a
    # million digits, which only repr() text can carry.
    exact("1" + "0" * 999_998 + ".5 m")
    exact("1" + "0" * 999_997 + ".5 m")
    # A product that Decimal rounds to a coefficient of exactly 10**27, at adjusted
    # exponent 1,000,000: Overflow (decimal.go numDigits line 47 counts a power of ten one
    # digit short when < becomes <=, which hides the overflow).
    exact("1" + "6" * 999_997 + "7.0 m")
    return out


def main() -> int:
    out = sys.argv[1]
    with Recorder([PLAIN, EXACT]) as rec:
        for fn, args in cases():
            f = exact_repr.timeparse_repr if fn == EXACT else tp.timeparse
            try:
                f(*args)
            except Exception:
                pass
    save_tape(out, rec.calls)
    print(f"recorded {len(rec.calls)} call(s), skipped {rec.skipped} that do not fit in "
          f"JSON", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
