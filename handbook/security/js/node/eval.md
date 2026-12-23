---
title: Text is run as JavaScript code
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match:
  - '(^|[^\w.$])eval\(\s*[^)\s''"]'
  - 'new Function\(\s*[^)\s''"]'
unsafe:
  - 'const total = eval(req.body.formula);'
  - 'const run = new Function(code);'
safe:
  - 'const data = JSON.parse(text);'
  - 'await page.eval(selector);'
links: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/eval
---

## Risk
Whoever controls the text controls the program. On a server, they could read
its secrets and files.

## Fix
1. To read data, use `JSON.parse(text)`.
2. To choose an action by name, use an object or a `Map`:
   `const actions = { add, remove }; actions[name]?.();`
3. To calculate formulas, use a math library that doesn't run code.
