---
title: Laravel can't reach the database server
match: 'SQLSTATE\[HY000\] \[2002\] Connection refused'
example: 'SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, Port: 3306, Database: laravel, SQL: select * from `users`)'
---

## Cause
Nothing is listening on the database host and port from your settings. The
database is stopped, or `DB_HOST` or `DB_PORT` is wrong.

## Fix
1. Check that the database is running.
2. Check `DB_HOST` and `DB_PORT` in `.env`. The error message shows the values
   Laravel really used.
3. If they differ from `.env`, the settings are cached:
   `php artisan config:clear`
4. In Docker, `DB_HOST` must be the name of the database service from your
   compose file (like `mysql`), not `127.0.0.1`. Inside a container,
   `127.0.0.1` is the container itself.
