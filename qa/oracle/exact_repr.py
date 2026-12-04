"""The release-testing oracle for exact floats.

The replay compares numbers within a relative 1e-9, which cannot see a float that differs
in its last bit. timeparse_repr() records repr() of the original's answer as text, so the
replay compares it digit for digit; the port's adapter answers the same name with
Result.String(). qa/run.sh copies this file next to the original in qa/work/orig.
"""

import importlib


def timeparse_repr(*args, **kwargs):
    """repr(timeparse(*args, **kwargs)); an exception passes through unchanged."""
    # Looked up on each call, so a reloaded or instrumented timeparse is the one called.
    module = importlib.import_module("pytimeparse.timeparse")
    return repr(module.timeparse(*args, **kwargs))
