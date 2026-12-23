entry=go/missing-go-sum-entry

cause() {
  write main.go <<'E'
  package main

  import (
  	"database/sql"
  	"fmt"

  	_ "modernc.org/sqlite"
  )

  func main() {
  	db, err := sql.Open("sqlite", ":memory:")
  	if err != nil {
  		panic(err)
  	}
  	var version string
  	if err := db.QueryRow("SELECT sqlite_version()").Scan(&version); err != nil {
  		panic(err)
  	}
  	fmt.Println("Connected to SQLite", version)
  }
E
  # As in a fresh clone when go.sum wasn't committed.
  rm go.sum
}

try() {
  go run .
}

fix() {
  go mod tidy
}
