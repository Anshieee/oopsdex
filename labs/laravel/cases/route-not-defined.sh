entry=php/laravel/route-not-defined

cause() {
  write routes/web.php <<'E'
  <?php
  use Illuminate\Support\Facades\Route;

  Route::get('/', fn () => 'Log in here: '.route('login'));
  Route::get('/login', fn () => 'Login page');
E
}

try() {
  visit /
}

fix() {
  sed -i "s/'Login page');/'Login page')->name('login');/" routes/web.php
}
