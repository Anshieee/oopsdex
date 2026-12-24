---
title: The server crashed while answering (500)
match:
  - 'responded with a status of 500 \('
  - 'Request failed with status code 500'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 500 \('
example:
  - 'Failed to load resource: the server responded with a status of 500 (Internal Server Error)'
  - 'AxiosError: Request failed with status code 500'
  - 'GET http://localhost:5173/api/posts 500 (Internal Server Error)'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/500
---

## Cause
Something failed inside the server while it handled your request. The browser only gets
the number. The real error is on the server.

## Fix
1. Read the server's log or its terminal at the time of the request. The first error
   line says what failed. In Laravel, it is in `storage/logs/`.
2. Open the Network tab (F12), click the red request and read its answer. In development,
   some servers put the error there.
3. Check what you send. If the server didn't expect an empty or missing value, it can
   crash on it.
4. In your server code, check the input first and answer 400 when it is wrong.
5. If it only fails online, compare the settings, like the environment variables and the
   database address.
