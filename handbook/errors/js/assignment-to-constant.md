---
title: JavaScript cannot reassign a const variable
match: 'TypeError: Assignment to constant variable\.'
example: 'TypeError: Assignment to constant variable.'
---

## Cause

A line tried to give an existing `const` variable a new value. `const` keeps
that variable bound to the value used when it was declared.

## Fix

1. If the variable is meant to change, declare it with `let`. For example,
   use `let count = 0` before `count += 1`.
2. If both values are useful, keep the original and assign the result to a
   new variable such as `const nextCount = count + 1`.
3. For an object held by a `const`, you can update a writable property such as
   `settings.theme = "dark"` without reassigning `settings`.
