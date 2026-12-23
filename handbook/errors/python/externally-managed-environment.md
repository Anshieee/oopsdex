---
title: pip may not change the system's Python
match: 'error: externally-managed-environment'
example: 'error: externally-managed-environment'
links: https://packaging.python.org/en/latest/specifications/externally-managed-environments/
---

## Cause
This Python belongs to the operating system (or Homebrew), which uses it for its
own tools. pip refuses to install into it, because that could break them.

## Fix
1. For a project, use a virtual environment:
   ```sh
   python3 -m venv .venv
   source .venv/bin/activate
   python -m pip install PACKAGE
   ```
   If `venv` is missing on Ubuntu or Debian: `sudo apt install python3-venv`
2. For a command-line tool, use pipx: `pipx install TOOL`

`--break-system-packages` turns the protection off. Only use it where nothing
else depends on that Python, like in a container.
