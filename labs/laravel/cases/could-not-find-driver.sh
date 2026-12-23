entry=php/could-not-find-driver

cause() {
  # PHP with its database support, but without a driver for any database.
  mkdir php-settings
  echo 'extension=pdo' > php-settings/pdo.ini
}

try() {
  PHP_INI_SCAN_DIR=$PWD/php-settings php -r 'new PDO("sqlite::memory:"); echo "Connected\n";'
}

fix() {
  # "apt install php-sqlite3" does this: it adds the driver to PHP's settings.
  echo 'extension=pdo_sqlite' > php-settings/sqlite.ini
}
