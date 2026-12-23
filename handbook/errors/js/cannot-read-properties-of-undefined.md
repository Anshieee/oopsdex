---
title: JavaScript code uses a value that isn't there
match: 'Cannot read properties of (undefined|null)'
example:
  - 'TypeError: Cannot read properties of undefined (reading ''name'')'
  - 'TypeError: Cannot read properties of null (reading ''name'')'
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Errors/Cant_access_property
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Optional_chaining
---

## Cause
The code reads something like `user.name`, but `user` is `undefined` or `null`. The
word after "reading" is what it wanted to read. The value before it is the problem.
Often the data isn't loaded yet, an `await` is missing, or a search found nothing.

## Fix
1. Go to the first line of your own code under the error, and print the value before
   the dot: `console.log(user)`
2. If it comes from an `async` function, wait for it: `const user = await loadUser()`
3. If it can really be missing, for example after `find()`, handle that first:
   `if (!user) return "User not found"`
4. If a missing value is fine, use `?.` and a default: `user?.name ?? "Guest"`

Don't put `?.` everywhere. The error goes away, but the missing value stays and causes
a problem somewhere else that is harder to find.
