# Visitors may be able to set every field of a model

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
php artisan make:model Member
sed -i 's/^{$/{\n    protected $guarded = [];\n/' app/Models/Member.php
write routes/web.php <<'E'
<?php
use App\Models\Member;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

Route::get('/join', fn (Request $request) => new Member($request->all()));
E
````

## 2. Attack it
````sh
start_laravel
page '/join?name=Eve&is_admin=1' | shows '"is_admin":"1"'
````

The attack works:
````text
{"name":"Eve","is_admin":"1"}
````

## 3. What Oopsdex finds
````text
app/Models/Member.php:9
  protected $guarded = [];
````

## 4. The safe code
````sh
sed -i "s/\$guarded = \[\]/\$fillable = ['name', 'email']/" app/Models/Member.php
sed -i "s/\$request->all()/\$request->validate(['name' => 'required'])/" routes/web.php
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{"name":"Eve"}
````
