---
title: Laravel can't find a view
match: 'View \[[^\]]+\] not found'
example:
  - 'local.ERROR: View [posts.index] not found.'
  - 'InvalidArgumentException: View [posts.index] not found.'
links: https://laravel.com/docs/views
---

## Cause
Laravel looks for the file in `resources/views`. Each dot is a folder, so `posts.index`
is `resources/views/posts/index.blade.php`. That file isn't there, or has another name.

## Fix
1. Compare the name in the message with the file, letter by letter. The file must end
   with `.blade.php`.
2. If it only fails on the server, look at capital letters. On Linux, `Posts` and `posts`
   are two different folders. On Windows and macOS, they are usually the same.
3. If the file doesn't exist yet, create it: `php artisan make:view posts.index`
4. If the file is there, the saved settings may be from another folder or computer:
   `php artisan config:clear`
   Don't copy `bootstrap/cache/config.php` to the server. Create it there with
   `php artisan config:cache`.
