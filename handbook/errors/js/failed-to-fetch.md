---
title: The browser got no answer to a request
match:
  - 'TypeError: Failed to fetch\s*($|[^\sa-z])'
  - 'AxiosError: Network Error'
example:
  - 'TypeError: Failed to fetch'
  - 'AxiosError: Network Error'
links:
  - https://developer.mozilla.org/en-US/docs/Web/API/Window/fetch
  - https://axios-http.com/docs/handling_errors
---

## Cause
The request failed before your code could read an answer. The server isn't running, the
address is wrong, or the browser blocked it, often because of CORS. A status like 404 or
500 is an answer, so `fetch` doesn't give this error for it.

## Fix
1. Read the other messages in the browser's console, and the request in the Network tab.
   If they say "CORS", allow your page's address in the API.
2. Check that the server is running, and open the address in the browser yourself.
3. Check the whole address, including the port and `http` or `https`. A local server
   usually has no `https`.
4. On a page that uses `https`, call the API with `https` too. Browsers block `http`.
5. Turn off ad blockers for a moment. They can stop requests.
