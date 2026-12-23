# pip may not change the system's Python

Tested on 2026-12-23 with Django 6.1.4, Python 3.12.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A project without a virtual environment, so pip uses the system's Python.
rm -rf .venv
system_python
````

## 2. Run the app
````sh
if [ -d .venv ]; then source .venv/bin/activate; else python() { "$(system_python)" "$@"; }; fi
# Some computers switch pip's protection off, so switch it on. "--dry-run" makes
# sure that nothing is ever installed into the system.
export PIP_BREAK_SYSTEM_PACKAGES=0
python -m pip install --dry-run Django
````

It fails with the real error:
````text
error: externally-managed-environment
× This environment is externally managed
╰─> To install Python packages system-wide, try apt install
    python3-xyz, where xyz is the package you are trying to
    install.
    If you wish to install a non-Debian-packaged Python package,
    create a virtual environment using python3 -m venv path/to/venv.
    Then use path/to/venv/bin/python and path/to/venv/bin/pip. Make
    sure you have python3-full installed.
    If you wish to install a non-Debian packaged Python application,
    it may be easiest to use pipx install xyz, which will manage a
    virtual environment for you. Make sure you have pipx installed.
    See /usr/share/doc/python3.12/README.venv for more information.
note: If you believe this is a mistake, please contact your Python installation or OS distribution provider. You can override this, at the risk of breaking your Python installation or OS, by passing --break-system-packag
hint: See PEP 668 for the detailed specification.
````

## 3. What Oopsdex says
````text
❌ pip may not change the system's Python
   error: externally-managed-environment
````

## 4. Apply the fix
````sh
"$(system_python)" -m venv .venv
source .venv/bin/activate
python -m pip install Django
````

## 5. Run it again
The error is gone:
````text
Requirement already satisfied: Django in ./.venv/lib/python3.12/site-packages (6.1.4)
Requirement already satisfied: asgiref>=3.9.1 in ./.venv/lib/python3.12/site-packages (from Django) (3.14.0)
Requirement already satisfied: sqlparse>=0.5.0 in ./.venv/lib/python3.12/site-packages (from Django) (0.6.1)
````
