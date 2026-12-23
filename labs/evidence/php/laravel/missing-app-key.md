# Laravel has no application key

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
sed -i 's/^APP_KEY=.*/APP_KEY=/' .env
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-23 13:49:55] local.ERROR: No application encryption key has been specified. {"exception":"[object] (Illuminate\\Encryption\\MissingAppKeyException(code: 0): No application encryption key has been specified. at /
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Support/helpers.php(391): Illuminate\\Encryption\\EncryptionServiceProvider->Illuminate\\Encryption\\{closure}()
#1 /app/vendor/laravel/framework/src/Illuminate/Encryption/EncryptionServiceProvider.php(79): tap()
#2 /app/vendor/laravel/framework/src/Illuminate/Encryption/EncryptionServiceProvider.php(63): Illuminate\\Encryption\\EncryptionServiceProvider->key()
````

## 3. What Oopsdex says
````text
❌ Laravel has no application key
   No application encryption key has been specified. {"exception":"[object] (Illuminate\\Encryption\\MissingAppKeyException(code: 0): No application encryption key…
````

## 4. Apply the fix
````sh
php artisan key:generate
````

## 5. Run it again
The error is gone:
````text
GET /: HTTP 200
````
