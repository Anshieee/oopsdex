# Laravel can't reach the database server

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The settings are right, but the database isn't running.
use_mysql right-password
````

## 2. Run the app
````sh
php artisan migrate --force --no-ansi
````

It fails with the real error:
````text
   Illuminate\Database\QueryException 
  SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, Port: 25627, Database: shop, SQL: select exists (select 1 from information_schema.tables where table_schema = schema() and table_name = 'mi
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
❌ Laravel can't reach the database server
   SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, Port: 25627, Database: shop, SQL: select exists (select 1 from information_schema…
````

## 4. Apply the fix
````sh
start_mysql
````

## 5. Run it again
The error is gone:
````text
 INFO Preparing database. 
 Creating migration table .. 6.52ms DONE
 INFO Running migrations. 
 0001_01_01_000000_create_users_table .. 15.55ms DONE
 0001_01_01_000001_create_cache_table .. 13.32ms DONE
 0001_01_01_000002_create_jobs_table .. 34.06ms DONE
````
