# PHP is missing the database extension

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# PHP with its database support, but without a driver for any database.
mkdir php-settings
echo 'extension=pdo' > php-settings/pdo.ini
````

## 2. Run the app
````sh
PHP_INI_SCAN_DIR=$PWD/php-settings php -r 'new PDO("sqlite::memory:"); echo "Connected\n";'
````

It fails with the real error:
````text
PHP Fatal error:  Uncaught PDOException: could not find driver in Command line code:1
Stack trace:
#0 Command line code(1): PDO->__construct()
#1 {main}
  thrown in Command line code on line 1
````

## 3. What Oopsdex says
````text
❌ PHP is missing the database extension
   could not find driver in Command line code:1
````

## 4. Apply the fix
````sh
# "apt install php-sqlite3" does this: it adds the driver to PHP's settings.
echo 'extension=pdo_sqlite' > php-settings/sqlite.ini
````

## 5. Run it again
The error is gone:
````text
Connected
````
