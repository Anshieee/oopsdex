## What does this change?

<!-- One or two sentences. Link the issue: "Closes #123" -->

## Checklist

- [ ] `go test ./...` passes (no Go installed? CI runs it for you)

For an error entry:

- [ ] The example is a real error line, without private data
- [ ] I tried the fix, or it comes from the official docs (link it in `links`)

For a security check:

- [ ] I tried it on a real project, and it doesn't report a lot of good code
- [ ] The fix comes from the official docs (link it in `links`)

For code:

- [ ] Code is formatted (`gofmt -w .`)
- [ ] For a new service: `<Page>/api/v2/status.json` returns real status JSON
