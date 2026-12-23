---
title: PHP used all the memory it is allowed
match: 'Allowed memory size of \d+ bytes exhausted'
example: 'PHP Fatal error:  Allowed memory size of 134217728 bytes exhausted (tried to allocate 20480 bytes) in /var/www/app/export.php on line 12'
links: https://www.php.net/manual/en/ini.core.php#ini.memory-limit
---

## Cause
The script needed more than `memory_limit` allows (134217728 bytes is 128 MB).
It is usually loading too much at once, like a whole table or a big file, or it
is stuck in endless recursion.

## Fix
1. Look at the file and line in the error, and load less at a time. In
   Laravel, use `Model::lazy()` or `chunk()` instead of `all()`.
2. For a single command, raise the limit just for that run:
   `php -d memory_limit=512M script.php`
3. If the script really needs more, raise `memory_limit` in `php.ini` and
   restart PHP.
