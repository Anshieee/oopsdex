---
title: A secret key is written in the code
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
  - '*.sh'
  - '*.ps1'
match: '(?:SECRET(?:_KEY)?|[Ss]ecret_?[Kk]ey|[Cc]lient_?[Ss]ecret|[Aa]pi_?[Ss]ecret|API_?KEY|[Aa]pi_?[Kk]ey|ACCESS_TOKEN|[Aa]ccess_?[Tt]oken)["'']?\]?\s*(?:=>|:=|[:=])\s*["'']([^"''\s$<{][^"''\s]{19,})["'']'
except:
  - 'AIza|pk_(?:live|test)_|\$\{|\{\$|\{\{|://'
  - '(?i)example|change_?me|your[_-]|x{8}|test|mock'
  - '[=:>]\s*["''](?:[a-z][a-z0-9]*(?:[._][a-z0-9]+)+|[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+)["'']'
unsafe:
  - 'SECRET_KEY = "django-insecure-3k9!x2m#p7q$w8e5r1t4y6u0"'
  - 'const apiKey = "9f8e7d6c5b4a39281706f5e4d3c2b1a0";'
  - '''client_secret'' => ''Zk4mQ9vR2xT7pL1nB6wY8sD3'','
safe:
  - 'secret_key = os.environ["SECRET_KEY"]'
  - 'const apiKey = "your-api-key-goes-here-1234";'
  - 'apiKey: "AIzaSyA0123456789abcdefghijklmnopqrstuv",'
  - 'const ACCESS_TOKEN = "dashboard_access_token_name";'
  - '''client_secret'' => ''services.auth0.client_secret'','
  - 'GithubClientSecret => ''SERVICES_GITHUB_CLIENT_SECRET'','
links: https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html
---

## Risk
Everybody who sees the code can use the key. With a key that signs cookies, like
Django's `SECRET_KEY`, an attacker can also log in as another user.

## Fix
1. Make a new key where the old one came from, and delete the old one there. Removing it
   from the code isn't enough, because Git still has it.
2. Write the new one into a setting on the server and read it from there:
   - Node.js: `process.env.API_KEY`
   - Laravel: `env('API_KEY')`, but only in files in `config/`
   - Python: `os.environ["SECRET_KEY"]`
3. Code that runs in the browser can't keep a secret. Let the page ask your own server,
   and let that use the key.

Some keys are meant to be public, for example for a map or a search. If the service says
so, add `oopsdex:ignore` and the reason.
