---
title: The JSON text is empty or stops too early
match: 'Unexpected end of JSON input'
example: 'SyntaxError: Unexpected end of JSON input'
links:
  - https://developer.mozilla.org/en-US/docs/Web/API/Response/json
  - https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/204
---

## Cause
`response.json()` or `JSON.parse()` came to the end of the text, but the JSON wasn't
complete. Often there is no text at all: the server sent an answer without a body, or a
file is empty.

## Fix
1. Look at what really arrived. For a moment, replace `response.json()` with this line:
   `console.log(response.status, await response.text())`
2. If the status is 204, everything worked, and the server has nothing to send. This is
   normal after you delete something. Then don't read any JSON:
   ```js
   const data = response.status === 204 ? null : await response.json();
   ```
3. If the text is empty but the status isn't 204, the server forgot to send the data. In
   Express, use `res.json(data)` and not `res.end()`.
4. If the text stops in the middle, the problem is on the server. Read its log.
5. If the text comes from a file, open it. If it's empty, write `{}` or `[]` into it.

Don't hide the error with an empty `catch`. Then nobody sees that the data is missing.
