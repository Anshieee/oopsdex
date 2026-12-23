entry=security/go/tls-check-off

unsafe() {
  add_banks
  # This program sends our password to the bank.
  write main.go <<'E'
  package main

  import (
  	"crypto/tls"
  	"fmt"
  	"io"
  	"net/http"
  	"net/url"
  	"os"
  )

  func main() {
  	client := http.Client{Transport: &http.Transport{
  		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
  	}}
  	answer, err := client.PostForm("https://127.0.0.1:"+os.Getenv("PORT"), url.Values{"password": {"my-password"}})
  	if err != nil {
  		fmt.Println(err)
  		os.Exit(1)
  	}
  	defer answer.Body.Close()
  	io.Copy(os.Stdout, answer.Body)
  }
E
}

works() {
  serve env -C real-bank ../bank/server
  go run . | shows 'real-bank got the password my-password'
}

attack() {
  # Somebody else answers instead of the bank, with their own certificate.
  serve env -C impostor ../bank/server
  go run . | shows 'impostor got the password my-password'
}

safe() {
  sed -i 's/InsecureSkipVerify: true/RootCAs: onlyOurBank()/' main.go
  write trust.go <<'E'
  package main

  import (
  	"crypto/x509"
  	"os"
  )

  func onlyOurBank() *x509.CertPool {
  	pem, err := os.ReadFile("real-bank/cert.pem")
  	if err != nil {
  		panic(err)
  	}
  	pool := x509.NewCertPool()
  	pool.AppendCertsFromPEM(pem)
  	return pool
  }
E
}

# add_banks makes an HTTPS server, and two folders to run it in. Each folder has its
# own self-signed certificate for the same address.
add_banks() {
  write bank/main.go <<'E'
  package main

  import (
  	"fmt"
  	"net/http"
  	"os"
  	"path/filepath"
  )

  func main() {
  	folder, _ := os.Getwd()
  	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  		fmt.Fprintln(w, filepath.Base(folder), "got the password", r.FormValue("password"))
  	})
  	panic(http.ListenAndServeTLS("127.0.0.1:"+os.Getenv("PORT"), "cert.pem", "key.pem", nil))
  }
E
  go build -o bank/server ./bank
  local folder
  for folder in real-bank impostor; do
    mkdir "$folder"
    (cd "$folder" && go run "$(go env GOROOT)/src/crypto/tls/generate_cert.go" --host 127.0.0.1)
  done
}
