---
title: Node.js can't find a package or file
match:
  - 'Error: Cannot find module '
  - 'ERR_MODULE_NOT_FOUND'
example:
  - 'Error: Cannot find module ''express'''
  - 'Error [ERR_MODULE_NOT_FOUND]: Cannot find package ''express'' imported from /app/index.mjs'
---

## Cause
The code imports something that isn't there. A plain name like `express` is a
package that isn't installed. A path like `./utils` is a file that doesn't
exist at that place.

## Fix
For a package:
1. Install what the project needs: `npm install`
2. If it still isn't found, it isn't in `package.json`: `npm install express`

For a file:
1. Check the path and the upper and lower case. Linux cares about case, so
   `./Utils` can work on your computer and fail on the server.
2. In ES modules, write the file ending: `import x from './utils.js'`
3. If the path is in `dist` or `build`, build the project first.
