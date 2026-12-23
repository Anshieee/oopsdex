#!/usr/bin/env bash
# Proves handbook entries on real apps. See labs/README.md.
#
#   labs/run.sh                          every lab
#   labs/run.sh laravel                  one lab
#   labs/run.sh laravel/missing-app-key  one case
#   labs/run.sh --save laravel           also write the evidence to labs/evidence/
set -uo pipefail

LABS=$(cd "$(dirname "$0")" && pwd)
REPO=$(dirname "$LABS")
WORK=${LABS_WORK:-${TMPDIR:-/tmp}/oopsdex-labs}
export LABS REPO WORK

save=no
wanted=()
for arg in "$@"; do
  if [ "$arg" = --save ]; then save=yes; else wanted+=("$arg"); fi
done
if [ ${#wanted[@]} -eq 0 ]; then
  for file in "$LABS"/*/setup.sh; do wanted+=("$(basename "$(dirname "$file")")"); done
fi

mkdir -p "$WORK"
(cd "$REPO" && go build -o "$WORK/oopsdex" .) || exit 2
export OOPSDEX=$WORK/oopsdex

# step <folder> <case file> <function> runs one function of a case in the app.
# Each step is its own process, so "set -e" works and its servers are stopped.
step() {
  (cd "$1" && env -u BASH_ENV bash -euo pipefail -c 'source "$LABS/lib.sh"; source "$1"; "$2"' step "$2" "$3")
}

# run_case <function> runs it in the app of this case and keeps the output in
# $out/<name>.
run_case() {
  local result=0
  step "$app" "$file" "$1" >"$out/$2" 2>&1 || result=$?
  clean "$out/$2"
  return $result
}

# part <case file> <function> prints the commands inside a function.
part() {
  sed -n "/^$2() {\$/,/^}\$/p" "$1" | sed '1d;$d; s/^  //'
}

# clean removes colors, and the paths of this computer.
clean() {
  sed -i -e 's/\x1b\[[0-9;]*[a-zA-Z]//g' -e "s#$app#/app#g" -e "s#$WORK#/labs#g" -e "s#$HOME#~#g" "$1"
}

# shorten keeps the first and the last lines of a long output.
shorten() {
  cat "$1" |
    grep -v '^[[:space:]]*$' | cut -c1-220 | awk -v max="${2:-25}" '
      { line[NR] = $0 }
      END {
        if (NR <= max) { head = NR; tail = 0 } else { tail = int(max / 2); head = max - tail }
        for (i = 1; i <= head; i++) print line[i]
        if (NR > max) print "… (" NR - max " more lines) …"
        for (i = NR - tail + 1; i <= NR; i++) if (tail) print line[i]
      }'
}

block() { # block <language> prints standard input as a Markdown code block
  printf '````%s\n' "$1"; cat; printf '````\n'
}

fail() {
  echo "✗ $lab/$name: $1"
  shorten "${2:-/dev/null}" 40 | sed 's/^/    /'
  return 1
}

# problems prints every possible security problem in the app as JSON. "check" exits
# with 1 when it finds something, which isn't a failure here.
problems() { "$OOPSDEX" check --json "$app" || [ $? -eq 1 ]; }

found_error() { "$OOPSDEX" explain --json "$1" | jq -e --arg id "$entry" 'any(.[]; .id == $id)' >/dev/null; }
found_problem() { problems | jq -e --arg id "$entry" 'any(.[]; .id == $id)' >/dev/null; }

prove_error() {
  run_case cause cause || { fail "the cause didn't work" "$out/cause"; return 1; }
  if run_case try before; then
    fail "there should be an error, but there is none" "$out/before"; return 1
  fi
  found_error "$out/before" || { fail "Oopsdex doesn't recognize this error" "$out/before"; return 1; }
  run_case fix fix || { fail "the fix didn't work" "$out/fix"; return 1; }
  run_case try after || { fail "there is still an error after the fix" "$out/after"; return 1; }
  if found_error "$out/after"; then
    fail "the same error is still there after the fix" "$out/after"; return 1
  fi
}

prove_problem() {
  run_case unsafe unsafe || { fail "the unsafe code couldn't be added" "$out/unsafe"; return 1; }
  run_case works works || { fail "the app doesn't work with the unsafe code" "$out/works"; return 1; }
  run_case attack before || { fail "the attack doesn't work on the unsafe code" "$out/before"; return 1; }
  found_problem || { fail "Oopsdex doesn't find the unsafe code"; return 1; }
  problems | jq -r --arg id "$entry" '.[] | select(.id == $id) | "\(.file):\(.line)\n  \(.text)"' >"$out/found"
  run_case safe safe || { fail "the safe code couldn't be added" "$out/safe"; return 1; }
  run_case works works || { fail "the app doesn't work with the safe code" "$out/works"; return 1; }
  if run_case attack after; then
    fail "the attack still works on the safe code" "$out/after"; return 1
  fi
  if found_problem; then fail "Oopsdex reports the safe code"; return 1; fi
}

write_evidence() {
  local title to="$LABS/evidence/$entry.md"
  title=$("$OOPSDEX" show "$entry" | head -1)
  mkdir -p "$(dirname "$to")"
  {
    echo "# $title"
    echo
    echo "Tested on $(date -u +%F) with $(step "$app" "$file" versions | paste -sd, | sed 's/,/, /g')."
    echo "Written by \`labs/run.sh\`. Don't edit this file, change the case instead."
    if [ "$kind" = error ]; then
      echo; echo "## 1. Cause the error"; part "$file" cause | block sh
      echo; echo "## 2. Run the app"; part "$file" try | block sh
      echo; echo "It fails with the real error:"; shorten "$out/before" | block text
      echo; echo "## 3. What Oopsdex says"
      "$OOPSDEX" explain --json "$out/before" | jq -r '.[] | "❌ \(.title)\n   \(.text)"' >"$out/said"; shorten "$out/said" | block text
      echo; echo "## 4. Apply the fix"; part "$file" fix | block sh
      echo; echo "## 5. Run it again"; echo "The error is gone:"; shorten "$out/after" 12 | block text
    else
      echo; echo "## 1. The unsafe code"; part "$file" unsafe | block sh
      echo; echo "## 2. Attack it"; part "$file" attack | block sh
      echo; echo "The attack works:"; shorten "$out/before" | block text
      echo; echo "## 3. What Oopsdex finds"; shorten "$out/found" | block text
      echo; echo "## 4. The safe code"; part "$file" safe | block sh
      echo; echo "## 5. Attack it again"
      echo "The attack fails, the app still works, and Oopsdex no longer reports the code:"
      { shorten "$out/after"; } | block text
    fi
  } >"$to"
}

passed=0 failed=0
for want in "${wanted[@]}"; do
  lab=${want%%/*}
  export LAB=$lab
  base=$WORK/$lab/app
  export APP=$base PORT=0
  if [ ! -f "$LABS/$lab/setup.sh" ]; then echo "There is no lab called $lab."; exit 2; fi
  if [ ! -d "$base" ]; then
    echo "Setting up the $lab app…"
    mkdir -p "$base"
    if ! step "$base" "$LABS/$lab/setup.sh" setup >"$WORK/$lab/setup.log" 2>&1; then
      tail -30 "$WORK/$lab/setup.log"; rm -rf "$base"; echo "✗ $lab: the app couldn't be set up"; exit 1
    fi
  fi
  if [ "$want" = "$lab" ]; then files=("$LABS/$lab"/cases/*.sh); else files=("$LABS/$lab/cases/${want#*/}.sh"); fi
  number=0
  for file in "${files[@]}"; do
    name=$(basename "$file" .sh)
    [ -f "$file" ] || { echo "There is no case called $lab/$name."; exit 2; }
    number=$((number + 1))
    entry=$(sed -n 's/^entry=//p' "$file")
    kind=error; [[ $entry == security/* ]] && kind=problem
    run=$WORK/$lab/cases/$name app=$run/app out=$run/out
    rm -rf "$run"; mkdir -p "$out"; cp -a "$base" "$app"
    # Every lab has its own ports, so several labs can run at the same time.
    export PORT=$((10000 + $(cksum <<<"$lab" | cut -d' ' -f1) % 200 * 100 + number * 2)) APP=$app
    if "prove_$kind"; then
      echo "✓ $lab/$name"; passed=$((passed + 1))
      if [ "$save" = yes ]; then write_evidence; fi
    else
      failed=$((failed + 1))
    fi
    stop_all() { for pid in "$run"/*.pid; do [ -f "$pid" ] && kill "$(cat "$pid")" 2>/dev/null; done; return 0; }
    stop_all
  done
done

if [ "$save" = yes ]; then "$LABS/index.sh"; fi
echo "$passed proven, $failed failed"
[ "$failed" -eq 0 ]
