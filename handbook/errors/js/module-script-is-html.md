---
title: The browser asked for JavaScript and got something else
match: 'Failed to load module script: .*server responded with a MIME type of'
example: 'Failed to load module script: Expected a JavaScript-or-Wasm module script but the server responded with a MIME type of "text/html". Strict MIME type checking is enforced for module scripts per HTML spec.'
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Modules
  - https://vite.dev/guide/build
---

## Cause
The page loads a script with `type="module"`, but the server sent another kind of file.
With "text/html" it is usually a web page: the script isn't at that address, and the
server answered with its start page.

## Fix
1. Open the script's address from the message, or find it in the Network tab. Check what
   comes back.
2. If the path is wrong, correct it. Start it with `/`, like `/assets/app.js`. Without
   it, a page like `/users/5` looks for the file inside `/users/`.
3. If your app isn't at the top of the website, for example `example.com/shop/`, set it
   as the base path. With Vite: `base: "/shop/"` in `vite.config.js`, then build again.
4. After a new deploy, reload the page without the cache. An old page can ask for files
   that are gone.
5. If the file is right and the type is wrong, set up the server to send `.js` files as
   `text/javascript`.
