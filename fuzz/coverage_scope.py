"""Keep only the original's library files in a coverage report written with --coverage.

The recorder measures every file of the recorded packages, which for pytimeparse includes
its own tests (pytimeparse/tests). Those are not the code the port reproduces, so they are
dropped and the totals recounted.

    python fuzz/coverage_scope.py shadow/*.coverage.json

The files kept are KEEP below.
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

KEEP = ["pytimeparse/__init__.py", "pytimeparse/timeparse.py"]


def scope(report: dict[str, object], keep: list[str]) -> dict[str, object]:
    files = report["files"]
    assert isinstance(files, dict)
    missing = [k for k in keep if k not in files]
    if missing:
        raise SystemExit(f"not in the report: {', '.join(missing)}")
    kept = {k: files[k] for k in keep}
    lines = [sum(f["lines"][i] for f in kept.values()) for i in (0, 1)]
    branches = [sum(f["branches"][i] for f in kept.values()) for i in (0, 1)]
    return {**report, "scope": keep, "lines": lines, "branches": branches, "files": kept}


def main() -> int:
    for name in sys.argv[1:]:
        path = Path(name)
        rep = scope(json.loads(path.read_text(encoding="utf-8")), KEEP)
        path.write_text(json.dumps(rep, indent=2) + "\n", encoding="utf-8")
        print(f"{name}: lines {rep['lines'][0]} of {rep['lines'][1]}, branches "
              f"{rep['branches'][0]} of {rep['branches'][1]}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
