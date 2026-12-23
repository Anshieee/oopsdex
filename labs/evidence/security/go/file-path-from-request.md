# A visitor may be able to choose which file Go opens

Tested on 2026-12-23 with Go 1.27.5, modernc.org/sqlite 1.64.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
mkdir uploads
echo 'A photo of a cat' > uploads/cat.txt
echo 'API_KEY=my-secret-key' > .env
write main.go <<'E'
package main

import (
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("uploads/" + r.FormValue("name"))
		if err != nil {
			http.Error(w, "There is no such file", 404)
			return
		}
		w.Write(data)
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

## 2. Attack it
````sh
start_go
page '/file?name=../.env' | shows my-secret-key
````

The attack works:
````text
API_KEY=my-secret-key
````

## 3. What Oopsdex finds
````text
main.go:10
  data, err := os.ReadFile("uploads/" + r.FormValue("name"))
````

## 4. The safe code
````sh
write main.go <<'E'
package main

import (
	"io"
	"net/http"
	"os"
)

func main() {
	root, err := os.OpenRoot("uploads")
	if err != nil {
		panic(err)
	}
	http.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		file, err := root.Open(r.FormValue("name"))
		if err != nil {
			http.Error(w, "There is no such file", 404)
			return
		}
		defer file.Close()
		io.Copy(w, file)
	})
	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
}
E
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
There is no such file
````
