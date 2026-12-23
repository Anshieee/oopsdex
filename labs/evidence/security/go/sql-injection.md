# A Go variable is put directly into an SQL query

Tested on 2026-12-23 with Go 1.27.5, modernc.org/sqlite 1.64.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
add_users
write main.go <<'E'
package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	db := openShop()
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		name := r.FormValue("name")
		rows, err := db.Query("SELECT email FROM users WHERE name = '" + name + "'")
		if err != nil {
			http.Error(w, "Something went wrong", 500)
			return
		}
		defer rows.Close()
		fmt.Fprintln(w, "Users found:")
		for rows.Next() {
			var email string
			rows.Scan(&email)
			fmt.Fprintln(w, email)
		}
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

## 2. Attack it
````sh
start_go
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
Users found:
ana@example.com
secret-boss@example.com
````

## 3. What Oopsdex finds
````text
main.go:13
  rows, err := db.Query("SELECT email FROM users WHERE name = '" + name + "'")
````

## 4. The safe code
````sh
sed -i 's/db.Query(.*/db.Query("SELECT email FROM users WHERE name = ?", name)/' main.go
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Users found:
````
