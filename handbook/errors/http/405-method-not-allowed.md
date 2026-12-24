---
title: The address exists, but not for this method (405)
match:
  - 'responded with a status of 405 \('
  - 'Request failed with status code 405'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 405 \('
example:
  - 'Failed to load resource: the server responded with a status of 405 (Method Not Allowed)'
  - 'AxiosError: Request failed with status code 405'
  - 'POST http://localhost:5173/api/posts 405 (Method Not Allowed)'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/405
---

## Cause
The server has this address, but it doesn't take this method there. For example, you send
`POST` to a route that only knows `GET`.

## Fix
1. Open the Network tab (F12) and check the method and address of the red request. The
   `Allow` header of the answer can list the methods that work.
2. Use the method that the route expects, or add a route for your method on the server.
3. Look for a redirect just before it. After a 301 or 302, a `POST` becomes a `GET`. Use
   the final address, and check the `/` at its end.
4. An HTML form only knows `GET` and `POST`. In Laravel, add `@method('PUT')` inside the
   form for `PUT`.
