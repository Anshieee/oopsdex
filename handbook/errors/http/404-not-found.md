---
title: The server has nothing at this address (404)
match:
  - 'responded with a status of 404 \('
  - 'Request failed with status code 404'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 404 \('
example:
  - 'Failed to load resource: the server responded with a status of 404 (Not Found)'
  - 'AxiosError: Request failed with status code 404'
  - 'GET http://localhost:5173/api/posts 404 (Not Found)'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/404
---

## Cause
The server works and has answered, but it knows nothing at this address. Often the
address is wrong, or the request went to another server than you think.

## Fix
1. Read the full address in the browser: press F12, open "Network" and click the red
   line. Check the port too. `fetch("/api/posts")` asks the server of your page, like
   `localhost:5173`, and not your API on another port.
2. Compare the address with the routes of the server, letter by letter. In Laravel, this
   shows them all: `php artisan route:list`
3. If the address ends with an id, that row may not exist. Then 404 is the right answer,
   and the page should say so. `fetch` doesn't throw an error here, so check it
   yourself: `if (response.status === 404) showNotFound()`
4. If an image or a style is missing only on the real server, check capital letters.
   Linux needs `Logo.png` to be written exactly like the file.
5. If a page of your React or Vue app works until you reload it, the server looks for a
   file with that name. Let it send `index.html` instead. For nginx:
   `try_files $uri $uri/ /index.html;`
