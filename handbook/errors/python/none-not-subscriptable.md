---
title: Python tried to index a None value
match: 'TypeError: ''NoneType'' object is not subscriptable'
example: 'TypeError: ''NoneType'' object is not subscriptable'
links: https://docs.python.org/3/library/exceptions.html#TypeError
---

## Cause
You used `[...]` on a variable whose value is `None` instead of a list, dict, or
string. This often happens when a function returns `None` on failure or when
`list.sort()` or `dict.get()` is used where a collection was expected.

## Fix
1. Check for `None` before indexing:
   ```python
   if items is not None:
       first = items[0]
   ```
2. For dictionaries, pass a default or use `.get()` safely:
   ```python
   user = data.get("user") or {}
   name = user.get("name")
   ```
3. If you called `items = items.sort()` or `items.append(x)`, note that those
   methods modify the list in place and return `None`—use `sorted(items)` instead.
