---
title: JavaScript calls something that isn't a function
match: 'TypeError: .+ is not a function'
example:
  - 'TypeError: users.map is not a function'
  - 'Uncaught TypeError: user.save is not a function'
links: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Errors/Not_a_function
---

## Cause
The code has `( )` after something that isn't a function. With `users.map`, the problem is
usually `users`: only a list has `.map` and `.filter`, and `users` is something else, like
an object.

## Fix
1. Look at what it really is, just before that line: `console.log(users)`
2. If it's an object with the list inside, use the list. Many APIs answer
   `{ "data": [...] }`: `users.data.map(...)`
3. If it's an error from the API, like `{ "message": "Unauthorized" }`, check the answer
   first: `if (!response.ok) throw new Error(response.status);`
4. If it's a `Promise`, an `await` is missing: `const users = await response.json();`
5. If it's your own function, check the spelling and the `import`. A function that is
   exported by name needs braces: `import { save } from "./user.js"`

`users?.map(...)` doesn't help here. It only checks for `null` and `undefined`.
