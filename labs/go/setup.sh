# A small Go module with the newest modernc.org/sqlite: a real SQLite that needs no
# C compiler.
setup() {
  go mod init shop
  go get modernc.org/sqlite@latest
  # Build it once. The cases are much faster then.
  go build modernc.org/sqlite
}

versions() {
  go env GOVERSION | sed 's/^go/Go /'
  go list -m modernc.org/sqlite | sed 's/ v/ /'
}

# start_go builds the app and starts it as the web server.
start_go() {
  go build -o server .
  serve ./server
}
