---
title: An Express redirect goes to an address from the request
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match: '\.redirect\(\s*(\d+\s*,\s*)?(decodeURIComponent\(\s*|`\$\{\s*)?(req|request)\.(query|body|params|cookies)\b'
unsafe:
  - 'res.redirect(req.query.next);'
  - 'res.redirect(302, req.body.url || "/");'
  - 'res.redirect(decodeURIComponent(req.query.next));'
safe:
  - 'res.redirect("/dashboard");'
  - 'res.redirect(`/posts/${req.params.id}`);'
  - 'res.redirect(pages.get(req.query.next) ?? "/");'
links:
  - https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html
  - https://expressjs.com/en/api.html#res.redirect
---

## Risk
An attacker sends a link to your real website, like
`shop.com/login?next=https://evil.com`. People trust it, log in, and land on a copy of
your page that asks for the password again. This is called an open redirect.

## Fix
1. Allow only the pages you know:
   ```js
   const pages = new Map([["orders", "/orders"], ["profile", "/profile"]]);
   res.redirect(pages.get(req.query.next) ?? "/");
   ```
2. After a login, save the page in the session before you ask for the password, and
   not in the address.
3. Checking that it starts with `/` isn't enough, because `//evil.com` is another website.
