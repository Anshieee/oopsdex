---
title: The database rejected the username or password
match: 'SQLSTATE\[HY000\] \[1045\] Access denied for user'
example: 'SQLSTATE[HY000] [1045] Access denied for user ''root''@''localhost'' (using password: NO)'
---

## Cause
The database server is running, but it doesn't accept this user with this
password from this host. `using password: NO` means that no password was sent.

## Fix
1. Check `DB_USERNAME` and `DB_PASSWORD` in `.env`. Put the password in quotes
   if it contains `#` or spaces: `DB_PASSWORD="my#pass"`
2. Clear cached settings: `php artisan config:clear`
3. Try the same login without Laravel: `mysql -h 127.0.0.1 -u USER -p`
4. If that fails too, the user doesn't exist, has another password, or may not
   connect from the host after the `@` in the error. Fix the user in the
   database.
