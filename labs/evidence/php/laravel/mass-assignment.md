# Laravel blocked filling a model field

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
php artisan make:model Post
write routes/web.php <<'E'
<?php
use App\Models\Post;
use Illuminate\Support\Facades\Route;

Route::get('/', fn () => new Post(['title' => 'Hello']));
E
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-23 13:49:52] local.ERROR: Add [title] to fillable property to allow mass assignment on [App\Models\Post]. {"exception":"[object] (Illuminate\\Database\\Eloquent\\MassAssignmentException(code: 0): Add [title] to 
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Database/Eloquent/Model.php(353): Illuminate\\Database\\Eloquent\\Model->fill()
#1 /app/routes/web.php(5): Illuminate\\Database\\Eloquent\\Model->__construct()
#2 /app/vendor/laravel/framework/src/Illuminate/Routing/CallableDispatcher.php(36): Illuminate\\Routing\\RouteFileRegistrar->{closure}()
````

## 3. What Oopsdex says
````text
❌ Laravel blocked filling a model field
   to fillable property to allow mass assignment on [App\Models\Post]. {"exception":"[object] (Illuminate\\Database\\Eloquent\\MassAssignmentException(code: 0): Ad…
````

## 4. Apply the fix
````sh
sed -i "s/^{\$/{\n    protected \$fillable = ['title'];\n/" app/Models/Post.php
````

## 5. Run it again
The error is gone:
````text
GET /: HTTP 200
````
