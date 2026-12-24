---
title: The server doesn't read this kind of data (415)
match:
  - 'responded with a status of 415 \('
  - 'Request failed with status code 415'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 415 \('
example:
  - 'Failed to load resource: the server responded with a status of 415 (Unsupported Media Type)'
  - 'AxiosError: Request failed with status code 415'
  - 'POST http://localhost:8000/api/posts 415 (Unsupported Media Type)'
links:
  - https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/415
  - https://developer.mozilla.org/en-US/docs/Web/API/Window/fetch
---

## Cause
The server doesn't read the type of data you sent. Often the `Content-Type` header is
missing or wrong. `fetch` doesn't set it to JSON for you, not even with `JSON.stringify`.

## Fix
1. Open the Network tab (F12), click the red request and read its `Content-Type` header.
2. To send JSON, say so:
   `headers: { "Content-Type": "application/json" }`
   and `body: JSON.stringify(data)`
3. If the server wants a form or files, send a `FormData` body and don't set the header
   yourself. The browser adds it.
