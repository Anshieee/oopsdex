---
title: Python saves passwords with md5 or sha1
files: '*.py'
match:
  - '\b(md5|sha1)\([^#)]*(?i:password|passwd)'
  - 'hashlib\.new\(\s*[''"](md5|sha1)[''"]\s*,[^#)]*(?i:password|passwd)'
unsafe:
  - 'password_hash = hashlib.md5(password.encode()).hexdigest()'
  - 'digest = sha1(salt + form["password"].encode()).hexdigest()'
  - 'digest = hashlib.new("md5", password.encode()).hexdigest()'
safe:
  - 'password_hash = generate_password_hash(password)'
  - 'user.set_password(password)'
  - 'checksum = hashlib.md5(data).hexdigest()'
links: https://docs.python.org/3/library/hashlib.html#key-derivation
---

## Risk
`md5` and `sha1` are made to be fast. Somebody who steals the database can try billions
of passwords per second, and finds most of them. Many people use the same password for
their email too.

## Fix
1. In Django, let Django do it: `user.set_password(password)`, and
   `user.check_password(password)` for the login.
2. In Flask, use Werkzeug, which is already installed:
   ```python
   from werkzeug.security import check_password_hash, generate_password_hash

   password_hash = generate_password_hash(password)
   if check_password_hash(password_hash, password):
   ```
3. You can't turn the old values back into passwords. When somebody logs in, check the
   old way once, and then save the password they typed the new way.
