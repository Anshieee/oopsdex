---
title: PHP sends people to an address from the request
files: '*.php'
match:
  - '(redirect|Redirect::to|Redirect::away|->to|->away)\(\s*(\$request->(input|get|query|post)\(|\$request->\w+\s*[,)?]|request\(\s*["'']|\$_(GET|POST|REQUEST)\[)'
  - '[Hh]eader\s*\(\s*["''][Ll]ocation:\s*(["'']\s*\.\s*|\{?)\$_(GET|POST|REQUEST)\['
unsafe:
  - 'return redirect($request->input(''next''));'
  - 'return redirect()->away($request->url ?? ''/'');'
  - 'header(''Location: '' . $_GET[''next'']);'
  - 'header ("location: " . $_GET[''redirect'']);'
safe:
  - 'return redirect()->intended(''/dashboard'');'
  - 'return redirect($request->url());'
  - 'return redirect()->route(''posts.show'', $post);'
  - 'header(''Location: /dashboard.php'');'
links:
  - https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html
  - https://laravel.com/docs/authentication#authenticating-users
---

## Risk
An attacker sends a link to your real website, like
`shop.com/login?next=https://evil.com`. People trust it, log in, and land on a copy of
your page that asks for the password again. This is called an open redirect.

## Fix
1. After a login in Laravel, let Laravel remember the page:
   `return redirect()->intended('/dashboard');`
2. If the address must come from the request, allow only the pages you know:
   ```php
   $pages = ['orders' => '/orders', 'profile' => '/profile'];
   return redirect($pages[$request->input('next')] ?? '/');
   ```
3. Checking that it starts with `/` isn't enough, because `//evil.com` is another website.
