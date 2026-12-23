entry=php/laravel/sqlstate-2002-connection-refused

cause() {
  # The settings are right, but the database isn't running.
  use_mysql right-password
}

try() {
  php artisan migrate --force --no-ansi
}

fix() {
  start_mysql
}
