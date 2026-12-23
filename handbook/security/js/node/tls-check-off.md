---
title: Node.js doesn't check who it is talking to
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match:
  - 'rejectUnauthorized[''"]?\s*:\s*false'
  - 'NODE_TLS_REJECT_UNAUTHORIZED[''"\]]*\s*=\s*[''"]?0'
unsafe:
  - 'const agent = new https.Agent({ rejectUnauthorized: false });'
  - 'process.env.NODE_TLS_REJECT_UNAUTHORIZED = "0";'
safe:
  - 'const agent = new https.Agent({ ca: fs.readFileSync("company-ca.pem") });'
links: https://nodejs.org/api/tls.html
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the
network can pretend to be the other server, and read or change everything,
including passwords.

## Fix
1. Remove the setting. If the certificate is out of date, renew it.
2. If the other server uses your company's own certificate, trust only that one:
   `new https.Agent({ ca: fs.readFileSync("company-ca.pem") })`
