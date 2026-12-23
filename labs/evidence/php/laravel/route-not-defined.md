# A named route doesn't exist

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Route;

Route::get('/', fn () => 'Log in here: '.route('login'));
Route::get('/login', fn () => 'Login page');
E
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-23 13:50:02] local.ERROR: Route [login] not defined. {"exception":"[object] (Symfony\\Component\\Routing\\Exception\\RouteNotFoundException(code: 0): Route [login] not defined. at /app/vendor/laravel/framework/s
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Foundation/helpers.php(870): Illuminate\\Routing\\UrlGenerator->route()
#1 /app/routes/web.php(4): route()
#2 /app/vendor/laravel/framework/src/Illuminate/Routing/CallableDispatcher.php(36): Illuminate\\Routing\\RouteFileRegistrar->{closure}()
````

## 3. What Oopsdex says
````text
❌ A named route doesn't exist
   Route [login] not defined. {"exception":"[object] (Symfony\\Component\\Routing\\Exception\\RouteNotFoundException(code: 0): Route [login] not defined. at /app/v…
````

## 4. Apply the fix
````sh
sed -i "s/'Login page');/'Login page')->name('login');/" routes/web.php
````

## 5. Run it again
The error is gone:
````text
GET /: HTTP 200
````
