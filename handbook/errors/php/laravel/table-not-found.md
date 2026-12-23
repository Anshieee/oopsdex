---
title: Laravel can't find a database table
match:
  - 'SQLSTATE\[42S02\]: Base table or view not found'
  - 'SQLSTATE\[HY000\]: General error: 1 no such table: '
example:
  - 'SQLSTATE[42S02]: Base table or view not found: 1146 Table ''app.posts'' doesn''t exist'
  - 'local.ERROR: SQLSTATE[HY000]: General error: 1 no such table: sessions (Connection: sqlite, Database: /app/database/database.sqlite'
links:
  - https://laravel.com/docs/migrations
  - https://laravel.com/docs/eloquent#table-names
---

## Cause
The database works, but it doesn't have this table. Usually the migration that
creates it hasn't run on this database. A new project needs this too, because
Laravel keeps its sessions in a table.

## Fix
1. Create the missing tables: `php artisan migrate`
   Don't use `migrate:fresh` on data that you need: it deletes all tables first.
2. If the table is still missing, look for its migration in the list:
   `php artisan migrate:status`
   If there is none, make one: `php artisan make:migration create_posts_table`
3. If the table has another name, tell the model. Laravel expects the plural, so
   `Post` uses `posts`:
   ```php
   protected $table = 'blog_posts';
   ```
4. Check that the error names the right database, and compare it with
   `DB_DATABASE` in `.env`. If they differ, clear the cached settings:
   `php artisan config:clear`
