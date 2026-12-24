---
title: A password is written in the code
files:
  - '*.php'
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
  - '*.py'
  - '*.go'
  - '*.rs'
  - '*.java'
  - '*.kt'
  - '*.cs'
  - '*.rb'
  - '*.json'
  - '*.sh'
  - '*.ps1'
match: '(?:[Pp]ass(?:word|wd|wort)?|PASS(?:WORD|WD)?)["'']?\]?\s*(?:=>|:=|[:=])\s*["'']([^"''\s$<{%:/][^"''\s]*(?:[A-Za-z!-,.@^][0-9]|[0-9][A-Za-z!-,.@^])[^"''\s]*)["'']'
except:
  - '\bmin:\d|\bmax:\d|\brequired\b|\$\{|\{\{'
  - '(?i)example|change_?me|your[_-]?pass|["'']test'
  - '["''][~^>=]*\d+\.\d+\.\d+'
unsafe:
  - 'const db = mysql.createConnection({ host: "db", user: "root", password: "Winter2024!" });'
  - '$password = ''geheim99'';'
  - '''password'' => ''Kx7-rosen-bad'','
  - 'DB_PASSWORD = "hunter22"'
safe:
  - 'password: process.env.DB_PASSWORD,'
  - '''password'' => ''required|string|min:8'','
  - '''password'' => ''hashed'','
  - '''password'' => env(''DB_PASSWORD'', ''''),'
  - 'password: "Your password must have 8 letters"'
  - 'password = "changeme123"'
  - '"@inquirer/password": "^5.3.0",'
  - '<input type="password" id="password1" name="password">'
links: https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html
---

## Risk
Everybody who sees the code has the password: colleagues, people with an old copy, and
the whole world if the repository is ever public.

## Fix
1. Change the password now. Removing it from the code isn't enough, because Git still has
   it.
2. Write the new one into a setting on the server and read it from there:
   - Node.js: `process.env.DB_PASSWORD`
   - Laravel: `env('DB_PASSWORD')`, but only in files in `config/`
   - Python: `os.environ["DB_PASSWORD"]`
3. On your computer, keep it in a file like `.env`, and let Git ignore that file.

If it is only made up, for example for a demo, add `oopsdex:ignore` and the reason.
