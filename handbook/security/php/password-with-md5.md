---
title: PHP saves passwords with md5 or sha1
files: '*.php'
match:
  - '\b(md5|sha1)\s*\([^;)]*(?i:password|passwd|\$pass\b|\$pwd\b|[''"](pass|pwd)[''"])'
  - '\bhash\s*\(\s*[''"](md5|sha1)[''"]\s*,[^;)]*(?i:password|passwd|\$pass\b|\$pwd\b)'
unsafe:
  - '$hash = md5($password);'
  - '$hash = sha1($salt . $_POST[''password'']);'
  - 'if (md5($_POST[''pass'']) === $user[''hash'']) {'
  - '$hash = hash(''sha1'', $password);'
safe:
  - '$hash = password_hash($password, PASSWORD_DEFAULT);'
  - 'if (password_verify($password, $user[''hash''])) {'
  - '$name = md5($file) . ''.jpg'';'
links:
  - https://www.php.net/manual/en/function.password-hash.php
  - https://www.php.net/manual/en/faq.passwords.php
---

## Risk
`md5` and `sha1` are made to be fast. Somebody who steals the database can try billions
of passwords per second, and finds most of them. Many people use the same password for
their email too.

## Fix
1. Save new passwords with `password_hash`. It is slow on purpose and adds a salt:
   `$hash = password_hash($password, PASSWORD_DEFAULT);`
   The column in the database needs room for 255 characters.
2. Check them with `password_verify`, and never with `===`:
   `if (password_verify($password, $user['hash'])) {`
3. You can't turn the old values back into passwords. When somebody logs in, check the
   old way once, and then save the password they typed with `password_hash`.
