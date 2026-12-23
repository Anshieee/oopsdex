# Helpers for setup.sh and the cases. Loaded by run.sh before every step.
source "$LABS/$LAB/setup.sh"

# serve <command...> starts the app's web server and waits until it answers on
# $PORT. It is stopped at the end of the step, with all programs that it started.
serve() {
  if answers; then echo "Another program already uses port $PORT."; return 1; fi
  setsid "$@" >server.log 2>&1 &
  local pid=$!
  trap "kill -- -$pid 2>/dev/null; wait $pid 2>/dev/null || true" EXIT
  for _ in $(seq 150); do
    if answers; then return; fi
    if ! kill -0 "$pid" 2>/dev/null; then break; fi
    sleep 0.1
  done
  echo "The web server didn't start:"; cat server.log
  return 1
}

answers() { curl -s -o /dev/null "http://127.0.0.1:$PORT/"; }

# page <path> [curl options] prints a page of the running app.
page() {
  local path=$1; shift
  curl -sS "$@" "http://127.0.0.1:$PORT$path"
}

# shows <text> prints its input, and succeeds only if the text is in it.
shows() {
  local text; text=$(cat)
  printf '%s\n' "$text"
  [[ $text == *"$1"* ]]
}

# as_admin <command...> uses sudo when needed.
as_admin() { if [ "$(id -u)" = 0 ]; then "$@"; else sudo "$@"; fi; }

# write <file> saves its input, without the two spaces that indent it in a case.
write() {
  mkdir -p "$(dirname "$1")"
  sed 's/^  //' >"$1"
}
