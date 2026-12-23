entry=security/go/sql-injection

unsafe() {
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
}

works() {
  start_go
  page '/users?name=Ana' | shows ana@example.com
}

attack() {
  start_go
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe() {
  sed -i 's/db.Query(.*/db.Query("SELECT email FROM users WHERE name = ?", name)/' main.go
}

add_users() {
  write shop.go <<'E'
  package main

  import (
  	"database/sql"

  	_ "modernc.org/sqlite"
  )

  func openShop() *sql.DB {
  	db, err := sql.Open("sqlite", "shop.db")
  	if err != nil {
  		panic(err)
  	}
  	_, err = db.Exec(`DROP TABLE IF EXISTS users;
  		CREATE TABLE users (name TEXT, email TEXT);
  		INSERT INTO users VALUES ('Ana', 'ana@example.com'), ('Boss', 'secret-boss@example.com')`)
  	if err != nil {
  		panic(err)
  	}
  	return db
  }
E
}
