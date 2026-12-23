# A variable is put directly into an SQL query

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
add_users
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

Route::get('/users', function () {
    $name = request('name');
    return DB::select("select name, email from users where name = '$name'");
});
E
````

## 2. Attack it
````sh
start_laravel
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
[{"name":"Ana","email":"ana@example.com"},{"name":"Boss","email":"secret-boss@example.com"}]
````

## 3. What Oopsdex finds
````text
routes/web.php:7
  return DB::select("select name, email from users where name = '$name'");
````

## 4. The safe code
````sh
sed -i "s/DB::select(.*/DB::select('select name, email from users where name = ?', [\$name]);/" routes/web.php
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````
