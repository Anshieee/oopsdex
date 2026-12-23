entry=go/imported-and-not-used

cause() {
  write main.go <<'E'
  package main

  import (
  	"fmt"
  	"os"
  )

  func main() {
  	fmt.Println("Welcome")
  }
E
}

try() {
  go run .
}

fix() {
  sed -i '/"os"/d' main.go
}
