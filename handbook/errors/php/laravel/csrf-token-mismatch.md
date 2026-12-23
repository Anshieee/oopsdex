---
title: Laravel didn't get a valid CSRF token
match:
  - 'CSRF token mismatch'
  - '419 (\| )?Page Expired'
example:
  - '{"message": "CSRF token mismatch."}'
  - '419 Page Expired'
links: https://laravel.com/docs/csrf
---

## Cause
Laravel checks that a form really comes from your website. The token for that is
missing, or it doesn't fit the session. That happens when the page was open for a long
time, or when the browser doesn't send the session cookie.

## Fix
1. Put the token in every form that isn't `GET`:
   ```blade
   <form method="POST" action="/orders">
       @csrf
   ```
   Laravel 13 also accepts a form without it if the browser says that it comes from
   the same website. Browsers say so only with `https://` or on `localhost`.
2. In JavaScript, send it as the header `X-CSRF-TOKEN`. `csrf_token()` gives you the
   value.
3. If every form fails, the session gets lost. Check `SESSION_DOMAIN` in `.env`, and
   that `SESSION_SECURE_COOKIE` isn't `true` on a site without `https://`. Then run
   `php artisan config:clear`
4. If another program sends the request, like a payment service, it can't have a
   token. Leave out only that address, in `bootstrap/app.php`:
   ```php
   $middleware->validateCsrfTokens(except: ['stripe/webhook']);
   ```

Don't switch the check off for the whole app. Other websites could then send forms in
the name of your users.
