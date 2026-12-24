---
title: The server knows you but doesn't allow this (403)
match:
  - 'responded with a status of 403 \('
  - 'Request failed with status code 403'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 403 \('
example:
  - 'Failed to load resource: the server responded with a status of 403 (Forbidden)'
  - 'AxiosError: Request failed with status code 403'
  - 'GET http://localhost:5173/api/admin 403 (Forbidden)'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/403
---

## Cause
The server understood the request and refuses it. Often your account isn't allowed to do
this. Logging in again with the same account doesn't help.

## Fix
1. Open the Network tab (F12), click the red request and read its answer. It often says
   what is missing.
2. Check which account you're logged in with, and whether it has the right role.
3. Check the server's rule for this address. It may be stricter than you meant.
4. With an API key or token, check what it may do. A key that may only read can't change
   anything.
5. If it happens when you send a form, the server may miss a CSRF token.
