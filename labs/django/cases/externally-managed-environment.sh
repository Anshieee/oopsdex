entry=python/externally-managed-environment

cause() {
  # A project without a virtual environment, so pip uses the system's Python.
  rm -rf .venv
  system_python
}

try() {
  if [ -d .venv ]; then source .venv/bin/activate; else python() { "$(system_python)" "$@"; }; fi
  # Some computers switch pip's protection off, so switch it on. "--dry-run" makes
  # sure that nothing is ever installed into the system.
  export PIP_BREAK_SYSTEM_PACKAGES=0
  python -m pip install --dry-run Django
}

fix() {
  "$(system_python)" -m venv .venv
  source .venv/bin/activate
  python -m pip install Django
}
