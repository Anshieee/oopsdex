---
title: A JavaScript variable is put into a system command
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match:
  - '(^|[^\w.]|child_process\.|cp\.)exec\(\s*`[^`]*\$\{'
  - '(^|[^\w.]|child_process\.|cp\.)execSync\(\s*`[^`]*\$\{'
  - '(^|[^\w.]|child_process\.|cp\.)exec\(\s*(''[^'']*''|"[^"]*")\s*\+'
  - '(^|[^\w.]|child_process\.|cp\.)execSync\(\s*(''[^'']*''|"[^"]*")\s*\+'
unsafe:
  - 'exec(`convert ${file} out.png`, done);'
  - 'child_process.exec("ping " + host, done);'
  - 'execSync("ping " + host);'
  - 'const out = cp.execSync(`ping ${host}`);'
safe:
  - 'execFile("convert", [file, "out.png"], done);'
  - 'const m = pattern.exec(`${a}-${b}`);'
  - 'execSync("npm run build");'
links: https://nodejs.org/api/child_process.html
---

## Risk
If the variable comes from a visitor, they can add their own command, like
`photo.png; rm -rf .`, and it runs on your server.

## Fix
1. Use `execFile` or `spawn` and pass the parts as a list. No shell reads them:
   `execFile("convert", [file, "out.png"], done)`
2. Don't add `shell: true` to them. That brings the problem back.
