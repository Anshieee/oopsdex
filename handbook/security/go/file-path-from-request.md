---
title: A visitor may be able to choose which file Go opens
files: '*.go'
match:
  - 'os\.(Open|OpenFile|ReadFile|Create|WriteFile|Remove)\(.*\br\.(URL|FormValue|PathValue|PostFormValue)'
  - 'http\.ServeFile\(.*\br\.(FormValue|PathValue|URL\.Query)'
unsafe:
  - 'data, err := os.ReadFile("uploads/" + r.FormValue("name"))'
  - 'http.ServeFile(w, r, filepath.Join("uploads", r.URL.Query().Get("name")))'
safe:
  - 'data, err := os.ReadFile("uploads/logo.png")'
  - 'file, err := root.Open(r.FormValue("name"))'
links: https://go.dev/blog/osroot
---

## Risk
With a name like `../../etc/passwd`, a visitor can leave the folder you meant,
and read or change other files. `filepath.Join` doesn't stop that.

## Fix
1. Open files through `os.Root` (Go 1.24 and newer), which can't leave its
   folder:
   ```go
   root, err := os.OpenRoot("uploads")
   file, err := root.Open(r.FormValue("name"))
   ```
2. Or don't use the visitor's name at all: save files under an ID that you
   create, and keep the original name in the database.
