entry=security/go/shell-command

unsafe() {
  echo 'Hello robots' > robots.txt
  echo 'API_KEY=my-secret-key' > .env
  write main.go <<'E'
  package main

  import (
  	"net/http"
  	"os"
  	"os/exec"
  )

  func main() {
  	http.HandleFunc("/size", func(w http.ResponseWriter, r *http.Request) {
  		file := r.FormValue("file")
  		size, err := exec.Command("sh", "-c", "wc -c "+file).Output()
  		if err != nil {
  			http.Error(w, "There is no such file", 404)
  			return
  		}
  		w.Write(size)
  	})
  	panic(http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), nil))
  }
E
}

works() {
  start_go
  page '/size?file=robots.txt' | shows '13 robots.txt'
}

attack() {
  start_go
  page /size --get --data-urlencode 'file=robots.txt; cat .env' | shows my-secret-key
}

safe() {
  # After "--", wc doesn't read a name like "--help" as an option.
  sed -i 's/exec.Command(.*)\.Output/exec.Command("wc", "-c", "--", file).Output/' main.go
}
