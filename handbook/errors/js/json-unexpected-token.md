---
title: JavaScript got an HTML page and not JSON
match: 'Unexpected token ''<'', .*is not valid JSON'
example: 'SyntaxError: Unexpected token ''<'', "<!DOCTYPE "... is not valid JSON'
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Errors/JSON_bad_parse
  - https://developer.mozilla.org/en-US/docs/Web/API/Response/ok
---

## Cause
The code calls `response.json()`, but the server sent a web page. The `<` is the first
character of its HTML. Usually it's a "not found" page because the address is wrong,
an error page, or a login page.

## Fix
1. Look at what the server really sent. Open the Network tab in the browser's developer
   tools and click the request, or print it: `console.log(await response.text())`
2. If the status is 404, correct the address in `fetch()`. Check the port and the start
   of the path, like `/api`.
3. If the status is 500, the problem is on the server. Read its log.
4. If it's a login page, log in first, or send the token that the API needs.
5. Check the status before you read the JSON. The next error is easier to understand:
   `if (!response.ok) throw new Error("HTTP " + response.status)`
