---
title: A Python function calls itself too many times
match: 'RecursionError: maximum recursion depth exceeded'
example: 'RecursionError: maximum recursion depth exceeded'
links:
  - https://docs.python.org/3/library/exceptions.html#RecursionError
  - https://docs.python.org/3/library/sys.html#sys.setrecursionlimit
---

## Cause
A function calls itself, directly or through other functions, and doesn't stop in time.
Python allows about 1000 calls inside each other. Most often the function never stops,
because the case that ends it is missing or is never reached.

## Fix
1. Find the function. It is in the lines above `[Previous line repeated ... more times]`.
2. Give it an end, and check that every call gets closer to it. With `if n == 0`, a
   negative number never gets there, so `n <= 0` is safer:
   ```python
   def total(n):
       if n <= 0:
           return 0
       return n + total(n - 1)
   ```
3. In a class, a property must not read itself. Keep the value under another name:
   ```python
   @property
   def name(self):
       return self._name    # not self.name
   ```
4. If the function is right, but the data is very deep, use a loop with your own list:
   ```python
   todo = [root]
   while todo:
       item = todo.pop()
       todo.extend(item.children)
   ```

Don't start with `sys.setrecursionlimit()`. A function without an end still fails, and a
limit that is too high can crash Python.
