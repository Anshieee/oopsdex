---
title: go.sum doesn't list a package you use
match: 'missing go\.sum entry for '
example: 'main.go:2:8: missing go.sum entry for module providing package golang.org/x/text/language (imported by x); to add:'
links: https://go.dev/ref/mod#go-sum-files
---

## Cause
`go.sum` holds a checksum for every module the project uses, and one is
missing. Usually `go.mod` was edited by hand, or `go.sum` wasn't committed.

## Fix
1. Run `go mod tidy`
2. Commit both `go.mod` and `go.sum`.
3. In a Dockerfile, copy both files before downloading:
   ```dockerfile
   COPY go.mod go.sum ./
   RUN go mod download
   ```
