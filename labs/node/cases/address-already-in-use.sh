entry=js/node/address-already-in-use

cause() {
  # An earlier run of the shop that is still open.
  node server.js >/dev/null 2>&1 &
  echo $! >"$APP/../earlier.pid"
  page / --retry 10 --retry-connrefused
}

try() {
  # Stop after 5 seconds. A shop that is still open then has started well.
  timeout 5 npm start || [ $? -eq 124 ]
}

fix() {
  lsof -i ":$PORT"
  kill "$(lsof -t -i ":$PORT")"
  rm "$APP/../earlier.pid"
}
