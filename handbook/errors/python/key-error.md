---
title: Python can't find this key in a dictionary
match: '\bKeyError: \S'
example:
  - 'KeyError: ''name'''
  - 'KeyError: 5'
links:
  - https://docs.python.org/3/library/exceptions.html#KeyError
  - https://docs.python.org/3/library/stdtypes.html#dict.get
---

## Cause
The code reads `user["name"]`, but the dictionary has no key `name`. The word after
`KeyError:` is the missing key. It has a typo or other capital letters, the data doesn't
always have it, or the key is the text `"5"` and not the number `5`.

## Fix
1. Go to the last line of your own code in the error, and look at the keys that exist:
   `print(user.keys())`
2. If the key can be missing, use a default: `user.get("name", "Guest")`
3. If the key must be there, say so in a clear message:
   ```python
   if "name" not in user:
       raise ValueError("The user has no name")
   ```
4. If it comes from `os.environ["API_KEY"]`, the environment variable isn't set. Set it
   before you start the program.

Don't use `.get()` everywhere. Without a default it returns `None`, and that causes an
error somewhere else that is harder to find.
