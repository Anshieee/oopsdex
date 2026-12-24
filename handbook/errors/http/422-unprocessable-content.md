---
title: The server didn't accept a value you sent (422)
match:
  - 'responded with a status of 422 \('
  - 'Request failed with status code 422'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 422 \('
example:
  - 'Failed to load resource: the server responded with a status of 422 (Unprocessable Content)'
  - 'AxiosError: Request failed with status code 422'
  - 'POST http://localhost:8000/api/posts 422 (Unprocessable Content)'
links:
  - https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/422
  - https://laravel.com/docs/validation
  - https://fastapi.tiangolo.com/tutorial/handling-errors/
---

## Cause
The server understood the request, but a value isn't right. A field is missing, has
another name, or has the wrong type or form, like an email address without `@`.

## Fix
1. Open the Network tab (F12), click the red request and read its answer. It often names
   the field, in `errors` (Laravel) or `detail` (FastAPI).
2. Compare the names you send with the names the server expects, letter by letter.
3. Check the types. `"20"` is text and `20` is a number.
4. Show the server's message next to the field, so the person can correct the value.
