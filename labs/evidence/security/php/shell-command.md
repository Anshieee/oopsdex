# A PHP variable is put into a system command

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Process;

Route::get('/size', function () {
    $file = request('file');
    return shell_exec("wc -c $file");
});
E
````

## 2. Attack it
````sh
start_laravel
# Ask for: robots.txt; cat ../.env
page '/size?file=robots.txt;+cat+../.env' | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
````

The attack works:
````text
APP_KEY=(the secret key)
````

## 3. What Oopsdex finds
````text
routes/web.php:6
  return shell_exec("wc -c $file");
````

## 4. The safe code
````sh
sed -i "s/shell_exec(.*/Process::run(['wc', '-c', \$file])->output();/" routes/web.php
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
