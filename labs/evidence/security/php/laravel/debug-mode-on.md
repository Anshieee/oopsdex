# Laravel's debug mode is switched on in the code

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
sed -i "s/'debug' => .*/'debug' => true,/" config/app.php
sed -i '/^APP_DEBUG=/d' .env
write routes/web.php <<'E'
<?php
Route::get('/', fn () => 'Welcome');
Route::get('/pay', function () {
    $url = 'https://internal-payments.example.com'; // only for developers
    throw new Exception('The payment failed');
});
E
````

## 2. Attack it
````sh
start_laravel
# The error page shows our source code to every visitor.
page /pay | grep -o 'internal-payments.example.com' | head -1 | shows internal-payments
````

The attack works:
````text
internal-payments.example.com
````

## 3. What Oopsdex finds
````text
config/app.php:42
  'debug' => true,
````

## 4. The safe code
````sh
sed -i "s/'debug' => .*/'debug' => (bool) env('APP_DEBUG', false),/" config/app.php
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
