#!/usr/bin/env python3
"""The reserved handles in Django (appdata/rules.py) must match the Go API's."""

import pathlib
import re
import sys

root = pathlib.Path(__file__).resolve().parent.parent
go = (root / "services/api/internal/httpapi/profiles.go").read_text()
block = re.search(r"var reservedHandles = map\[string\]bool\{(.*?)\n\}", go, re.S)
go_set = set(re.findall(r'"([a-z0-9_]+)":\s*true', block.group(1))) if block else set()

py = (root / "services/auth/appdata/rules.py").read_text()
py_block = re.search(r'RESERVED_HANDLES = frozenset\(\s*"""(.*?)"""', py, re.S)
py_set = set(py_block.group(1).split()) if py_block else set()

if not go_set or go_set != py_set:
    print("Reserved handles differ between Go and Django:")
    print("  only in Go:    ", sorted(go_set - py_set))
    print("  only in Django:", sorted(py_set - go_set))
    sys.exit(1)
print(f"reserved handles match ({len(go_set)})")
