---
title: Node.js already sent the HTTP response headers
match: 'Error \[ERR_HTTP_HEADERS_SENT\]:'
example:
  - 'Error [ERR_HTTP_HEADERS_SENT]: Cannot set headers after they are sent to the client'
links: https://nodejs.org/api/errors.html#err_http_headers_sent
---

## Cause

The server already started sending the response, and later code tried to set a
header on it. `writeHead()`, `write()` and `end()` can all send the headers.

## Fix

1. Call `res.setHeader()` before writing or ending the response.
2. Return from branches that finish the response. For example, set
   `res.statusCode = 404`, call `res.end("Not found")`, and return before
   reaching the success response.
3. Check that concurrent callbacks cannot both respond. Await the work you need
   and send the response from a single place when it finishes.
