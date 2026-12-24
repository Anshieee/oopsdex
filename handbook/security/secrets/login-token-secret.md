---
title: The secret for login tokens is written in the code
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
  - '*.py'
  - '*.php'
match: '(?:jwt\.|JWT::)(?:sign|verify|encode|decode)\(\s*(?:\{[^}]*\}|[\w.$>-]+)\s*,\s*["''`]([^"''`$]+)["''`]'
unsafe:
  - 'const token = jwt.sign({ id: user.id }, "mysecret");'
  - 'const user = jwt.verify(token, ''mysecret'');'
  - 'token = jwt.encode(payload, "mysecret", algorithm="HS256")'
  - '$token = JWT::encode($payload, ''mysecret'', ''HS256'');'
safe:
  - 'const token = jwt.sign({ id: user.id }, process.env.JWT_SECRET);'
  - 'token = jwt.encode(payload, settings.JWT_SECRET, algorithm="HS256")'
  - '$token = JWT::encode($payload, $key, ''HS256'');'
links: https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_for_Java_Cheat_Sheet.html#weak-token-secret
---

## Risk
The secret proves that your server made a login token. Whoever knows it can make tokens
for every user, also for the admin. A short word can even be guessed.

## Fix
1. Make a long random secret: `openssl rand -base64 48`
2. Write it into a setting on the server, and read it from there. For example:
   `jwt.sign({ id: user.id }, process.env.JWT_SECRET)`
3. Never use the old one again. When you change it, everybody has to log in once more.
   That is good, because it also stops tokens that somebody else has made.
