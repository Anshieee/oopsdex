---
title: A file uses import, but Node.js doesn't read it as a module
match: 'Cannot use import statement outside a module'
example: 'SyntaxError: Cannot use import statement outside a module'
links:
  - https://nodejs.org/api/packages.html
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Modules
---

## Cause
JavaScript has two ways to load files: `import` (ES modules) and `require`
(CommonJS). Node.js reads this file as CommonJS, where `import` isn't allowed.
Usually `package.json` says `"type": "commonjs"`, which new versions of `npm init` add,
or it has no `type` and Node.js is old.

## Fix
1. To use `import` in the whole project, run `npm pkg set type=module`. Files that use
   `require` stop working then. Change them to `import`, or rename them to `.cjs`.
2. To use it in one file only, rename the file from `.js` to `.mjs`.
3. To stay with CommonJS, load the package the other way:
   `const express = require("express")`
4. If the error is in the browser, add the type to the script tag:
   `<script type="module" src="app.js"></script>`

In ES modules, write the file ending for your own files: `import x from "./utils.js"`
