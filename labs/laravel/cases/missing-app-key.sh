entry=php/laravel/missing-app-key

cause() {
  sed -i 's/^APP_KEY=.*/APP_KEY=/' .env
}

try() {
  visit /
}

fix() {
  php artisan key:generate
}
