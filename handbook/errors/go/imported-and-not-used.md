---
title: A Go file imports a package that it doesn't use
match: '"[^"]+" imported (as \w+ )?and not used'
example:
  - './main.go:5:2: "os" imported and not used'
  - './main.go:6:2: "strings" imported as str and not used'
links:
  - https://go.dev/doc/faq#unused_variables_and_imports
  - https://pkg.go.dev/golang.org/x/tools/cmd/goimports
---

## Cause
Go doesn't build a file with an import that nothing in it uses. Often you deleted the
code that needed it, or you haven't written it yet.

## Fix
1. Delete the line with this import. The error shows the file and the line.
2. Or let a tool do it. It also adds imports that are missing:
   `go run golang.org/x/tools/cmd/goimports@latest -w .`
   Most editors with Go support do this each time you save.
3. If you need the package only because it does something when it is loaded, like a
   database driver, put `_` in front:
   ```go
   import _ "modernc.org/sqlite"
   ```
