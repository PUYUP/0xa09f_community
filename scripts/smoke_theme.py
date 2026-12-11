#!/usr/bin/env python3
"""
Dark mode: the server renders <html class> from the a09f_theme cookie
(system by default), and the footer's Light / Dark / System switch works
without JavaScript and only redirects within the site.
  python3 scripts/smoke_theme.py
"""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Browser, check  # noqa: E402


def html_class(page):
    m = re.search(r'<html[^>]*class="([^"]*)"', page)
    return m.group(1) if m else None


b = Browser()
st, _, page = b.get("/terms")
check("no choice yet: the page follows the device (class=system)", html_class(page) == "system", html_class(page))
check("the page declares both colour schemes", 'name="color-scheme" content="light dark"' in page, st)
check("the footer offers Light, Dark and System", all(f'value="{t}"' in page for t in ("light", "dark", "system")) and 'aria-pressed="true"' in page, st)

for choice in ("dark", "light", "system"):
    st, loc, _ = b.post("/theme", theme=choice, back="/terms")
    check(f"choosing {choice} goes back to the same page", st == 303 and loc.endswith("/terms"), (st, loc))
    st, _, page = b.get("/terms")
    check(f"...and the server now renders class={choice}", html_class(page) == choice, html_class(page))

st, loc, _ = b.post("/theme", theme="neon", back="/terms")
st, _, page = b.get("/terms")
check("an unknown theme is ignored", html_class(page) == "system", html_class(page))
st, loc, _ = b.post("/theme", theme="dark", back="//evil.example/")
check("the switch never redirects to another site", st == 303 and "evil.example" not in loc, loc)

print("all theme checks passed")
