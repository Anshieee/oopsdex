#!/usr/bin/env bash
# Writes labs/evidence/README.md: which handbook files are proven, and which aren't.
set -euo pipefail
cd "$(dirname "$0")/evidence"

title() { sed -n 's/^title: //p' "$1" | head -1; }

table() { # table <handbook folder> <evidence folder>
  local file id
  while read -r file; do
    id=${file#"$1/"}; id=${id%.md}
    if [ -f "$2$id.md" ]; then
      echo "| ✓ [Evidence]($2$id.md) | $id | $(title "$file") |"
    else
      echo "| Not tested yet | $id | $(title "$file") |"
    fi
  done < <(find "$1" -name '*.md' ! -name '_*' | LC_ALL=C sort)
}

{
  echo "# What is proven"
  echo
  echo "Each evidence page shows the commands, the real output and the versions of a test on a"
  echo "real app. \"Not tested yet\" means that the entry comes from experience or the official"
  echo "docs. This file is written by \`labs/index.sh\`."
  echo
  echo "## Errors"
  echo
  echo "| | Entry | Problem |"
  echo "| --- | --- | --- |"
  table ../../handbook/errors ""
  echo
  echo "## Security checks"
  echo
  echo "| | Check | Problem |"
  echo "| --- | --- | --- |"
  table ../../handbook/security security/
} > README.md
