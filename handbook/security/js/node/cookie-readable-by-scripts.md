---
title: Scripts in the browser can read this cookie
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match: '\bhttpOnly\s*:\s*false\b'
except: '(?i)(csrf|xsrf|theme)'
unsafe:
  - 'res.cookie(''session'', id, { httpOnly: false });'
  - 'cookie: { httpOnly: false, maxAge: 3600000 },'
safe:
  - 'res.cookie(''session'', id, { httpOnly: true, secure: true });'
  - 'res.cookie(''XSRF-TOKEN'', token, { httpOnly: false });'
links: https://expressjs.com/en/api.html#res.cookie
---

## Risk
If an attacker gets a script into one of your pages, it can read this cookie and send it
away. If it is the login cookie, they are then logged in as that person.

## Fix
1. Switch it on, and send the cookie only over HTTPS:
   `res.cookie('session', id, { httpOnly: true, secure: true })`
2. Does your own JavaScript read the cookie to see who is logged in? Ask the server
   instead, for example with a route like `/api/me`.
3. If scripts must read it and it isn't secret, like a language, say so with a comment:
   `// oopsdex:ignore only the language`
