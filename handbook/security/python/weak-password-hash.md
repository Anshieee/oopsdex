---
title: Python saves passwords with md5 or sha1
files: '*.py'
match:
  - 'hashlib\.(md5|sha1)\(.*([Pp]assw(or)?d|PASSW(OR)?D)'
  - '([Pp]assw(or)?d|PASSW(OR)?D)(_?[Hh]ash)?["'']?\]?\s*(=|==|!=|:)\s*hashlib\.(md5|sha1)\('
except: 'usedforsecurity\s*=\s*False'
unsafe:
  - 'password_hash = hashlib.md5(password.encode()).hexdigest()'
  - 'digest = hashlib.sha1((salt + user.password).encode()).hexdigest()'
  - 'user.password = hashlib.sha1(text.encode()).hexdigest()'
safe:
  - 'password_hash = generate_password_hash(password)'
  - 'key = hashlib.scrypt(password.encode(), salt=salt, n=2**14, r=8, p=5)'
  - 'checksum = hashlib.md5(data).hexdigest()'
  - 'name = hashlib.md5(b"password-reset.html", usedforsecurity=False).hexdigest()'
links:
  - https://docs.python.org/3/library/hashlib.html#key-derivation
  - https://werkzeug.palletsprojects.com/en/stable/utils/
---

## Risk
`md5` and `sha1` are made to be fast. If somebody steals your database, they can try a
huge number of passwords per second, and quickly find the simple ones.

## Fix
1. Use a function that is made for passwords. It is slow on purpose, and gives a different
   result each time, also for the same password. Flask already has one:
   ```python
   from werkzeug.security import check_password_hash, generate_password_hash

   user.password = generate_password_hash(password)         # when they sign up
   correct = check_password_hash(user.password, password)   # when they log in
   ```
   The result has more than 160 characters, so the database column must be long enough.
2. Without a framework, use `hashlib.scrypt` with a new salt for each user:
   ```python
   salt = os.urandom(16)
   key = hashlib.scrypt(password.encode(), salt=salt, n=2**14, r=8, p=5)
   ```
   Save both. To check a login, calculate the key again with the same salt, and compare
   the two keys with `hmac.compare_digest`.
3. `sha256(password)` isn't better, because it is just as fast.
4. The old values can't be turned back into passwords. Save the new kind the next time a
   person logs in, and delete the old one.
