---
title: A file uses require, but Node.js reads it as an ES module
match: 'require is not defined in ES module scope'
example: 'ReferenceError: require is not defined in ES module scope, you can use import instead'
links:
  - https://nodejs.org/api/esm.html#differences-between-es-modules-and-commonjs
  - https://nodejs.org/api/packages.html#determining-module-system
---

## Cause
Node.js has two kinds of files. CommonJS files use `require`, and ES modules use `import`.
This file is an ES module, because `package.json` has `"type": "module"`, its name ends
with `.mjs`, or it uses `import` or `export` itself. There, `require` doesn't exist.

## Fix
1. Use `import` instead. This is the best way for new code:
   ```js
   import fs from "node:fs";              // const fs = require("fs")
   import { price } from "./shop.js";     // const { price } = require("./shop")
   ```
   For your own files, write the whole name, with `.js` at the end.
2. In the same file, change `module.exports = ...` to `export default ...`, and
   `__dirname` to `import.meta.dirname` (Node.js 20.11 or newer).
3. If only this file is old code, like a config file, rename it so that it ends with
   `.cjs`. Then `require` works in it.
4. If you still need `require` in an ES module, make it yourself:
   ```js
   import { createRequire } from "node:module";
   const require = createRequire(import.meta.url);
   ```

Don't just delete `"type": "module"`. Then the `.js` files that use `import` can break.
