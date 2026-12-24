---
title: An Express redirect goes to an address from the request
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match: '\.redirect\(\s*(\d+\s*,\s*)?((String|decodeURIComponent)\()?(`\$\{)?\s*req(uest)?\.(query|body|params)\b'
unsafe:
  - 'res.redirect(req.query.next);'
  - 'res.redirect(302, req.query.next || "/");'
  - 'return res.status(301).redirect(decodeURIComponent(req.query.url));'
safe:
  - 'res.redirect("/dashboard");'
  - 'res.redirect(pages.includes(req.query.next) ? req.query.next : "/");'
  - 'res.redirect(`/orders/${req.params.id}`);'
  - 'res.redirect(sites.get(req.query.site) ?? "/");'
links:
  - https://expressjs.com/en/security/untrusted-input/
  - https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html
---

## Risk
An attacker sends a link to your real website, like
`shop.com/login?next=https://evil.com`. People trust it, log in, and land on a copy of
your page that asks for the password again. This is called an open redirect.

## Fix
1. Allow only the pages you know, and use a fixed page for everything else:
   ```js
   const pages = ["/dashboard", "/orders", "/profile"];
   res.redirect(pages.includes(req.query.next) ? req.query.next : "/");
   ```
2. If you must send people to other websites, take only a short name from the request, and
   write the addresses yourself:
   ```js
   const sites = new Map([["docs", "https://docs.example.com"]]);
   res.redirect(sites.get(req.query.site) ?? "/");
   ```
3. Checking that it starts with `/` isn't enough, because `//evil.com` is another website.
