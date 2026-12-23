#!/usr/bin/env bash
# Stops a release with a wrong version. Used by .github/workflows/release.yml.
set -euo pipefail

version=${1:-}
if ! [[ $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "::error::\"$version\" is not a version. Write it like v0.1.0."
  exit 1
fi

# Started with the button: the tag must be new, and the code must be on main.
if [ "${GITHUB_EVENT_NAME:-}" = workflow_dispatch ]; then
  if [ "${GITHUB_REF:-}" != refs/heads/main ]; then
    echo "::error::Releases are made from main. Choose main under \"Use workflow from\"."
    exit 1
  fi
  existing=$(git ls-remote --tags origin "refs/tags/$version") # stops here if GitHub can't be reached
  if [ -n "$existing" ]; then
    echo "::error::$version exists already. Published versions can't change, so use the next number."
    exit 1
  fi
fi
echo "Releasing $version"
