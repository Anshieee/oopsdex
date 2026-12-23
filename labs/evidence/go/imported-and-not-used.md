# A Go file imports a package that it doesn't use

Tested on 2026-12-23 with Go 1.26.0, modernc.org/sqlite 1.64.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
go run .
````

It fails with the real error:
````text
# shop
./main.go:5:2: "os" imported and not used
````

## 3. What Oopsdex says
````text
❌ A Go file imports a package that it doesn't use
   "os" imported and not used
````

## 4. Apply the fix
````sh
sed -i '/"os"/d' main.go
````

## 5. Run it again
The error is gone:
````text
Welcome
````
