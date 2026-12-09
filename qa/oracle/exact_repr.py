"""The release-testing oracle for exact floats.

The replay compares numbers within a relative 1e-9, which cannot see a float that differs
in its last bit. timeparse_repr() records repr() of the original's answer as text, so the
replay compares it digit for digit; the port's adapter answers the same name with
Result.String(). qa/run.sh copies this file next to the original in qa/work/orig.

repr() of an int of more than 4,300 digits raises ValueError under Python's default limit
on int-to-text conversion; that limit belongs to repr(), not to timeparse(), so it is lifted
for the repr() only (timeparse() itself runs under the default limit, which its int() calls
depend on). The text then holds every digit of the original's answer.
"""

import importlib
import sys


def timeparse_repr(*args, **kwargs):
    """repr(timeparse(*args, **kwargs)); an exception passes through unchanged."""
    # Looked up on each call, so a reloaded or instrumented timeparse is the one called.
    module = importlib.import_module("pytimeparse.timeparse")
    result = module.timeparse(*args, **kwargs)
    limit = sys.get_int_max_str_digits()
    sys.set_int_max_str_digits(0)
    try:
        return repr(result)
    finally:
        sys.set_int_max_str_digits(limit)
