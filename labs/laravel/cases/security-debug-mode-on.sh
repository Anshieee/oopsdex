entry=security/php/laravel/debug-mode-on

unsafe() {
  sed -i "s/'debug' => .*/'debug' => true,/" config/app.php
  sed -i '/^APP_DEBUG=/d' .env
  write routes/web.php <<'E'
  <?php
  Route::get('/', fn () => 'Welcome');
  Route::get('/pay', function () {
      $url = 'https://internal-payments.example.com'; // only for developers
      throw new Exception('The payment failed');
  });
E
}

works() {
  start_laravel
  page / | shows Welcome
}

attack() {
  start_laravel
  # The error page shows our source code to every visitor.
  page /pay | grep -o 'internal-payments.example.com' | head -1 | shows internal-payments
}

safe() {
  sed -i "s/'debug' => .*/'debug' => (bool) env('APP_DEBUG', false),/" config/app.php
}
