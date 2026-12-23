---
title: Laravel isn't allowed to write its log file
match: 'could not be opened.*[Ff]ailed to open stream: Permission denied'
example:
  - 'The stream or file "/var/www/app/storage/logs/laravel.log" could not be opened in append mode: Failed to open stream: Permission denied'
  - 'The stream or file "/var/www/app/storage/logs/laravel.log" could not be opened: failed to open stream: Permission denied'
links: https://laravel.com/docs/deployment
---

## Cause
The web server runs as a different user (often `www-data`) than the one that
owns the files. It often starts after running `php artisan` as root, because
root then owns the log file.

## Fix
1. Find the user that PHP runs as, for example with `ps aux | grep php-fpm`
2. Make that user the owner of the two folders Laravel writes to:
   `sudo chown -R www-data:www-data storage bootstrap/cache`
3. Run `artisan` as that user from now on: `sudo -u www-data php artisan ...`

Don't use `chmod 777`. It lets every user on the server change these files.
