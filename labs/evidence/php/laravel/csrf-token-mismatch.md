# Laravel didn't get a valid CSRF token

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write resources/views/order.blade.php <<'E'
<form method="POST" action="/orders">
  <input name="shoes" value="2">
</form>
E
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Route;

Route::view('/', 'order');
Route::post('/orders', fn () => 'Order saved');
E
````

## 2. Run the app
````sh
start_laravel
# Open the form and send it, with the token if the form has one.
token=$(page / -c cookies.txt | sed -n 's/.*name="_token" value="\([^"]*\)".*/\1/p')
page /orders -b cookies.txt -H 'Accept: application/json' -d "_token=$token" -d shoes=2 | shows 'Order saved'
````

It fails with the real error:
````text
{
    "message": "CSRF token mismatch.",
    "exception": "Symfony\\Component\\HttpKernel\\Exception\\HttpException",
    "file": "/app/vendor/laravel/framework/src/Illuminate/Foundation/Exceptions/Handler.php",
    "line": 757,
    "trace": [
        {
            "file": "/app/vendor/laravel/framework/src/Illuminate/Foundation/Exceptions/Handler.php",
            "line": 701,
            "function": "prepareException",
            "class": "Illuminate\\Foundation\\Exceptions\\Handler",
            "type": "->"
        },
… (282 more lines) …
            "line": 20,
            "function": "handleRequest",
            "class": "Illuminate\\Foundation\\Application",
            "type": "->"
        },
        {
            "file": "/app/vendor/laravel/framework/src/Illuminate/Foundation/resources/server.php",
            "line": 23,
            "function": "require_once"
        }
    ]
}
````

## 3. What Oopsdex says
````text
❌ Laravel didn't get a valid CSRF token
   CSRF token mismatch.",
````

## 4. Apply the fix
````sh
sed -i 's/^<form.*/&\n  @csrf/' resources/views/order.blade.php
# Laravel can miss a change that comes less than a second after the last one.
php artisan view:clear
````

## 5. Run it again
The error is gone:
````text
Order saved
````
