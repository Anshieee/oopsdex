# A Blade page prints a variable without escaping it

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo "<?php Route::view('/search', 'search');" > routes/web.php
echo "<p>You searched for: {!! request('q') !!}</p>" > resources/views/search.blade.php
````

## 2. Attack it
````sh
start_laravel
page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
<p>You searched for: <script>steal()</script></p>
````

## 3. What Oopsdex finds
````text
resources/views/search.blade.php:1
  <p>You searched for: {!! request('q') !!}</p>
````

## 4. The safe code
````sh
echo "<p>You searched for: {{ request('q') }}</p>" > resources/views/search.blade.php
php artisan view:clear
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
````
