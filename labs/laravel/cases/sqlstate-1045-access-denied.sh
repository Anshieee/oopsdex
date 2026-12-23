entry=php/laravel/sqlstate-1045-access-denied

cause() {
  start_mysql
  use_mysql wrong-password
}

try() {
  php artisan migrate --force --no-ansi
}

fix() {
  sed -i 's/^DB_PASSWORD=.*/DB_PASSWORD="right-password"/' .env
  php artisan config:clear
}
