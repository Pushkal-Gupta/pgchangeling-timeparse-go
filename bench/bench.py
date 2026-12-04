"""Time 100,000 calls of pytimeparse's timeparse() in Python.

The inputs are the 1,000 strings in bench/inputs.json (the first 1,000 one-argument calls
on shadow/random.jsonl), cycled. Best of five runs.

    python bench/bench.py
"""

from __future__ import annotations

import json
import pathlib
import platform
import time

import pytimeparse
from pytimeparse.timeparse import timeparse

N = 100_000
INPUTS = json.loads((pathlib.Path(__file__).parent / "inputs.json").read_text("utf-8"))


def best() -> float:
    xs = (INPUTS * (N // len(INPUTS) + 1))[:N]
    runs = []
    for _ in range(5):
        t = time.perf_counter()
        for x in xs:
            timeparse(x)
        runs.append(time.perf_counter() - t)
    return min(runs)


if __name__ == "__main__":
    print(f"Python {platform.python_version()}, pytimeparse {pytimeparse.__version__}")
    print(f"timeparse {best() * 1000:8.1f} ms for {N:,} calls")
