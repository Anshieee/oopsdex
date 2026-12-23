---
title: A Go variable is put into a shell command
files: '*.go'
match: 'exec\.Command(Context)?\(\s*(\w+,\s*)?"(/bin/)?(sh|bash|zsh|cmd|cmd\.exe|powershell)",\s*"[-/]\w+",\s*([a-zA-Z_]|"[^"]*"\s*\+)'
unsafe:
  - 'cmd := exec.Command("sh", "-c", command)'
  - 'cmd := exec.CommandContext(ctx, "bash", "-c", "ping "+host)'
  - 'cmd := exec.Command("sh", "-c", fmt.Sprintf("ping %s", host))'
safe:
  - 'cmd := exec.Command("ping", "-c", "1", host)'
  - 'cmd := exec.Command("sh", "-c", "uptime")'
links: https://pkg.go.dev/os/exec
---

## Risk
If the variable comes from a visitor, they can add their own command, like
`example.com; rm -rf .`, and it runs on your server.

## Fix
1. Start the program directly, with each part as its own argument. No shell
   reads them then: `exec.Command("ping", "-c", "1", host)`
2. Check values that could start with `-`. The program could read them as an
   option.
