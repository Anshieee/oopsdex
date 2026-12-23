---
title: Laravel can't find a class it needs to create
match: 'Target class \[[^\]]+\] does not exist'
example: 'local.ERROR: Target class [App\Http\Controllers\PostControler] does not exist.'
links: https://laravel.com/docs/routing
---

## Cause
A route, middleware or `app()` call names a class that can't be loaded. Usually
the name has a typo, the namespace is missing, or the file is in a folder that
doesn't match its namespace.

## Fix
1. In route files, import the controller and use its class name, not a string:
   ```php
   use App\Http\Controllers\PostController;

   Route::get('/posts', [PostController::class, 'index']);
   ```
2. Check that the `namespace` line in the class matches its folder, including
   upper and lower case. Linux servers care about case, Windows and macOS
   usually don't, so this can fail only after a deploy.
3. If the file is new or was moved: `composer dump-autoload`
4. If routes are cached: `php artisan route:clear`
