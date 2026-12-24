---
title: The server got too many requests in a short time (429)
match:
  - 'responded with a status of 429 \('
  - 'Request failed with status code 429'
  - '(GET|HEAD|POST|PUT|PATCH|DELETE) https?://\S+ 429 \('
example:
  - 'Failed to load resource: the server responded with a status of 429 (Too Many Requests)'
  - 'AxiosError: Request failed with status code 429'
  - 'GET http://localhost:5173/api/posts 429 (Too Many Requests)'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/429
---

## Cause
The server limits how often you may ask, and you asked too often. In a web page the
reason is often your own code, which sends many more requests than you think.

## Fix
1. Open the Network tab (F12) and count the requests. Many of the same one point to a
   loop or an event that fires too often.
2. In React, give `useEffect` a list of values. Without it, it runs after every render:
   `useEffect(() => { load(id); }, [id])`
3. For a search box, wait until the user stops typing:
   `clearTimeout(t); t = setTimeout(search, 300)`
4. Don't retry at once. Wait first. The `Retry-After` header of the answer can say how
   many seconds, or give a date.
5. If it is another company's API, read its limits, and save answers that you need again.
