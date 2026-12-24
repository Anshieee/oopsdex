# PHP sends people to an address from the request

Tested on 2026-12-24 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write routes/web.php <<'E'
<?php
Route::get('/login', function () {
    return redirect(request('next'));
});
E
````

## 2. Attack it
````sh
start_laravel
page '/login?next=https://evil.example/login' -o page.html -w '%{redirect_url}' | shows evil.example
````

The attack works:
````text
https://evil.example/login
````

## 3. What Oopsdex finds
````text
routes/web.php:3
  return redirect(request('next'));
````

## 4. The safe code
````sh
# Only the pages that we know.
sed -i "s#return redirect(.*#\$pages = ['/orders' => '/orders', '/profile' => '/profile'];\n      return redirect(\$pages[request('next')] ?? '/');#" routes/web.php
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
http://127.0.0.1:25602/
````
