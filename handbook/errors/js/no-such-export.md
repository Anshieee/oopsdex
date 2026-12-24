---
title: The other file doesn't export the name that you import
match: 'The requested module .+ does not provide an export named'
example:
  - 'SyntaxError: The requested module ''./src/price.js'' does not provide an export named ''formatPrice'''
  - 'SyntaxError: The requested module ''./src/price.js'' does not provide an export named ''default'''
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/export
  - https://nodejs.org/api/typescript.html#importing-types-without-type-keyword
---

## Cause
JavaScript found the file, but the file doesn't export this name. Often `import { x }` and
`import x` are mixed up. The first one needs `export const x` or `export function x`, and
the second one needs `export default`.

## Fix
1. Open the file from the message and look at its `export` lines. If there is none, write
   `export` before the function. If the name is a bit different, use the same name.
2. If the file says `export default`, import it without `{ }`:
   ```js
   export default function formatPrice() {}     // in price.js
   import formatPrice from "./price.js";        // in your file
   ```
3. If the message says `'default'`, it's the other way round. The file has no
   `export default`, so use `{ }`:
   ```js
   export function formatPrice() {}             // in price.js
   import { formatPrice } from "./price.js";    // in your file
   ```
4. In TypeScript, a type doesn't exist anymore when the code runs. Import it with `type`:
   `import type { Price } from "./price.ts";`
