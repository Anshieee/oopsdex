---
title: PHP is missing the database extension
match: 'could not find driver'
example: 'PDOException: could not find driver'
links: https://www.php.net/manual/en/pdo.drivers.php
---

## Cause
PHP talks to each kind of database through an extension, and the one for your
database isn't installed or enabled.

## Fix
1. See what is loaded: `php -m`. You need `pdo_mysql` for MySQL and MariaDB,
   `pdo_pgsql` for PostgreSQL or `pdo_sqlite` for SQLite.
2. Install it:
   - Ubuntu and Debian: `sudo apt install php-mysql` (or `php-pgsql`,
     `php-sqlite3`)
   - Official PHP Docker image: `docker-php-ext-install pdo_mysql`
   - Windows: remove the `;` before `extension=pdo_mysql` in `php.ini`
3. Restart PHP-FPM or the web server.

If it works in the terminal but not in the browser, they use different
`php.ini` files. `php --ini` shows the one for the terminal.
