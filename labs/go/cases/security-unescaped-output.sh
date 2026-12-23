entry=security/go/unescaped-output

unsafe() {
  write main.go <<'E'
  package main

  import (
  	"html/template"
  	"net/http"
  	"os"
  )

  var search = template.Must(template.New("search").Parse("<p>You searched for: {{.}}</p>\n"))

  func main() {
  	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
  		q := r.FormValue("q")
  		search.Execute(w, template.HTML(q))
  	})
  	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
  }
E
}

works() {
  start_go
  page '/search?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  start_go
  page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe() {
  sed -i 's/template.HTML(q)/q/' main.go
}
