---
title: The server doesn't know who is asking (401)
match:
  - 'responded with a status of 401 \('
  - 'Request failed with status code 401'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 401 \('
example:
  - 'Failed to load resource: the server responded with a status of 401 (Unauthorized)'
  - 'AxiosError: Request failed with status code 401'
  - 'GET http://localhost:5173/api/me 401 (Unauthorized)'
links:
  - https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/401
  - https://developer.mozilla.org/en-US/docs/Web/API/Request/credentials
---

## Cause
The request needs a login, and the server got none that it accepts. The token or cookie
is missing, too old or wrong.

## Fix
1. Open the Network tab (F12), click the red request and read its request headers.
2. If the API wants a token, send it with `Bearer` and a space in front:
   `headers: { Authorization: "Bearer " + token }`
3. If the header ends in `undefined` or `null`, your code reads the token before it has
   one. Read it after the login.
4. If the login uses a cookie and the API has another address, send the cookie with
   `credentials: "include"`. The API must allow that in its CORS settings too.
5. If it worked before, the token may be too old. Log in again.
