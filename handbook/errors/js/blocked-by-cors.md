---
title: The browser blocks a request to another address (CORS)
match: 'blocked by CORS policy: .*No ''Access-Control-Allow-Origin'' header is present'
example:
  - 'Access to fetch at ''http://localhost:8000/api/posts'' from origin ''http://localhost:3000'' has been blocked by CORS policy: No ''Access-Control-Allow-Origin'' header is present on the requested resource.'
  - 'Access to fetch at ''http://localhost:8000/api/posts'' from origin ''http://localhost:3000'' has been blocked by CORS policy: Response to preflight request doesn''t pass access control check: No ''Access-Control-Allow-Origin'' header is present on the requested resource.'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS/Errors/CORSMissingAllowOrigin
---

## Cause
The page and the API have different addresses. Another port is enough, like 3000 and
8000. The browser then only shows the answer to the page if the API allows it with a
header, and that header is missing. The change belongs in the API, not in the page.

## Fix
1. Read the log of the API first. If it crashed or the path is wrong, its error page
   often has no such header, and the browser shows this message instead.
2. In the API, allow the address of your page:
   `Access-Control-Allow-Origin: http://localhost:3000`
   - Express, with the package `cors`:
     `app.use(cors({ origin: "http://localhost:3000" }))`
   - Laravel: `php artisan config:publish cors`, then edit `config/cors.php`
3. If the message says "preflight", the browser first sends an `OPTIONS` request. The API
   must answer it with the same header, and allow the headers that you send.
4. If the API isn't yours, call it from your own server, and let the page ask that.

`mode: "no-cors"` doesn't help: the message goes away, but your code can't read the
answer. Allow `*` only if every website may read the data.
