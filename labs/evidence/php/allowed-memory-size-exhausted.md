# PHP used all the memory it is allowed

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
php -r 'for ($i = 0; $i < 400000; $i++) echo "order $i;", str_repeat("x", 100), "\n";' > orders.csv
write count.php <<'E'
<?php
$orders = file('orders.csv');
echo count($orders), " orders\n";
E
````

## 2. Run the app
````sh
php -d memory_limit=32M count.php
````

It fails with the real error:
````text
PHP Fatal error:  Allowed memory size of 33554432 bytes exhausted (tried to allocate 45498368 bytes) in /app/count.php on line 2
````

## 3. What Oopsdex says
````text
❌ PHP used all the memory it is allowed
   Allowed memory size of 33554432 bytes exhausted (tried to allocate 45498368 bytes) in /app/count.php on line 2
````

## 4. Apply the fix
````sh
# Read one line at a time instead of the whole file.
write count.php <<'E'
<?php
$count = 0;
foreach (new SplFileObject('orders.csv') as $line) {
    if ($line !== '') $count++;
}
echo $count, " orders\n";
E
````

## 5. Run it again
The error is gone:
````text
400000 orders
````
