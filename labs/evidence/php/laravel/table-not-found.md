# Laravel can't find a database table

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
use_mysql right-password
php artisan make:model Post --migration
write routes/web.php <<'E'
<?php
use App\Models\Post;
use Illuminate\Support\Facades\Route;

Route::get('/', fn () => 'Posts: '.Post::count());
E
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-23 19:10:46] local.ERROR: SQLSTATE[42S02]: Base table or view not found: 1146 Table 'shop.posts' doesn't exist (Connection: mysql, Host: 127.0.0.1, Port: 25637, Database: shop, SQL: select count(*) as `aggregate
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Database/Connection.php(819): Illuminate\\Database\\Connection->runQueryCallback()
#1 /app/vendor/laravel/framework/src/Illuminate/Database/Connection.php(441): Illuminate\\Database\\Connection->run()
#2 /app/vendor/laravel/framework/src/Illuminate/Database/Query/Builder.php(3687): Illuminate\\Database\\Connection->select()
````

## 3. What Oopsdex says
````text
❌ Laravel can't find a database table
   SQLSTATE[42S02]: Base table or view not found: 1146 Table 'shop.posts' doesn't exist (Connection: mysql, Host: 127.0.0.1, Port: 25637, Database: shop, SQL: sele…
````

## 4. Apply the fix
````sh
php artisan migrate --no-interaction
````

## 5. Run it again
The error is gone:
````text
GET /: HTTP 200
````
