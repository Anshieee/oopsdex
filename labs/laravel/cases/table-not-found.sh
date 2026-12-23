entry=php/laravel/table-not-found

cause() {
  start_mysql
  use_mysql right-password
  php artisan make:model Post --migration
  write routes/web.php <<'E'
  <?php
  use App\Models\Post;
  use Illuminate\Support\Facades\Route;

  Route::get('/', fn () => 'Posts: '.Post::count());
E
}

try() {
  visit /
}

fix() {
  php artisan migrate --no-interaction
}
