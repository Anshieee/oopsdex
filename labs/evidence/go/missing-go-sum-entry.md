# go.sum doesn't list a package you use

Tested on 2026-12-23 with Go 1.27.5, modernc.org/sqlite 1.64.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
go run .
````

It fails with the real error:
````text
main.go:7:2: missing go.sum entry for module providing package modernc.org/sqlite (imported by shop); to add:
	go get shop
````

## 3. What Oopsdex says
````text
❌ go.sum doesn't list a package you use
   missing go.sum entry for module providing package modernc.org/sqlite (imported by shop); to add:
````

## 4. Apply the fix
````sh
go mod tidy
````

## 5. Run it again
The error is gone:
````text
Connected to SQLite 3.54.1
````
