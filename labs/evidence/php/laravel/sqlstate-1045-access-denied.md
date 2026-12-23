# The database rejected the username or password

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
use_mysql wrong-password
````

## 2. Run the app
````sh
php artisan migrate --force --no-ansi
````

It fails with the real error:
````text
   Illuminate\Database\QueryException 
  SQLSTATE[HY000] [1045] Access denied for user 'shop'@'localhost' (using password: YES) (Connection: mysql, Host: 127.0.0.1, Port: 25625, Database: shop, SQL: select exists (select 1 from information_schema.tables where
  at vendor/laravel/framework/src/Illuminate/Database/Connection.php:862
    858▕             $exceptionType = ($isUniqueConstraintError = $this->isUniqueConstraintError($e))
    859▕                 ? UniqueConstraintViolationException::class
    860▕                 : QueryException::class;
    861▕ 
  ➜ 862▕             $exception = new $exceptionType(
    863▕                 $this->getNameWithReadWriteType(),
    864▕                 $query,
    865▕                 $this->prepareBindings($bindings),
    866▕                 $e,
      +40 vendor frames
  41  artisan:16
      Illuminate\Foundation\Application::handleCommand()
````

## 3. What Oopsdex says
````text
❌ The database rejected the username or password
   SQLSTATE[HY000] [1045] Access denied for user 'shop'@'localhost' (using password: YES) (Connection: mysql, Host: 127.0.0.1, Port: 25625, Database: shop, SQL: se…
````

## 4. Apply the fix
````sh
sed -i 's/^DB_PASSWORD=.*/DB_PASSWORD="right-password"/' .env
php artisan config:clear
````

## 5. Run it again
The error is gone:
````text
 INFO Preparing database. 
 Creating migration table .. 5.99ms DONE
 INFO Running migrations. 
 0001_01_01_000000_create_users_table .. 15.42ms DONE
 0001_01_01_000001_create_cache_table .. 13.55ms DONE
 0001_01_01_000002_create_jobs_table .. 11.71ms DONE
````
