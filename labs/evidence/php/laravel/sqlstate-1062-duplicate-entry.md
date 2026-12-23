# The database already has a row with this value

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
use_mysql right-password
php artisan migrate --force
# The seeder of a new project makes a test user. It works only once.
php artisan db:seed --force
````

## 2. Run the app
````sh
php artisan db:seed --force --no-ansi
````

It fails with the real error:
````text
   INFO  Seeding database.  
   Illuminate\Database\UniqueConstraintViolationException 
  SQLSTATE[23000]: Integrity constraint violation: 1062 Duplicate entry 'test@example.com' for key 'users.users_email_unique' (Connection: mysql, Host: 127.0.0.1, Port: 25635, Database: shop, SQL: insert into `users` (`n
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
      +16 vendor frames
  17  database/seeders/DatabaseSeeder.php:20
      Illuminate\Database\Eloquent\Factories\Factory::create()
      +25 vendor frames
  43  artisan:16
      Illuminate\Foundation\Application::handleCommand()
````

## 3. What Oopsdex says
````text
❌ The database already has a row with this value
   SQLSTATE[23000]: Integrity constraint violation: 1062 Duplicate entry 'test@example.com' for key 'users.users_email_unique' (Connection: mysql, Host: 127.0.0.1,…
````

## 4. Apply the fix
````sh
write database/seeders/DatabaseSeeder.php <<'E'
<?php
namespace Database\Seeders;

use App\Models\User;
use Illuminate\Database\Seeder;

class DatabaseSeeder extends Seeder
{
    public function run(): void
    {
        User::firstOrCreate(
            ['email' => 'test@example.com'],
            ['name' => 'Test User', 'password' => 'only-for-tests'],
        );
    }
}
E
````

## 5. Run it again
The error is gone:
````text
   INFO  Seeding database.  
````
