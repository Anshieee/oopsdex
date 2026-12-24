---
title: Python loads data from a visitor with pickle
files: '*.py'
match: '\b(c?[pP]ickle|dill)\.loads?\([^#]*\brequest\.'
unsafe:
  - 'cart = pickle.loads(request.data)'
  - 'cart = pickle.loads(base64.b64decode(request.cookies["cart"]))'
  - 'model = pickle.load(request.files["model"])'
safe:
  - 'cart = json.loads(request.data)'
  - 'model = pickle.load(file)'
links: https://docs.python.org/3/library/pickle.html
---

## Risk
pickle can run code while it reads the data. An attacker sends their own data, and it
runs commands on your server, before your code looks at the result.

## Fix
1. Use JSON. It only contains simple values: `cart = json.loads(request.data)`
2. Checking the result doesn't help, because the code has already run.
3. If your server wrote the data itself and the visitor only keeps it, still use JSON,
   and sign it, for example with the package `itsdangerous`.
