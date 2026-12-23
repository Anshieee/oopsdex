entry=security/go/file-path-from-request

unsafe() {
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
}

works() {
  start_go
  page '/file?name=cat.txt' | shows 'A photo of a cat'
}

attack() {
  start_go
  page '/file?name=../.env' | shows my-secret-key
}

safe() {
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
}
