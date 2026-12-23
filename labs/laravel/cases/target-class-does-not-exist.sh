entry=php/laravel/target-class-does-not-exist

cause() {
  php artisan make:controller PostController
  sed -i 's/^}$/    public function index() { return "All posts"; }\n}/' app/Http/Controllers/PostController.php
  write routes/web.php <<'E'
  <?php
  use Illuminate\Support\Facades\Route;

  Route::get('/', 'PostController@index');
E
}

try() {
  visit /
}

fix() {
  write routes/web.php <<'E'
  <?php
  use App\Http\Controllers\PostController;
  use Illuminate\Support\Facades\Route;

  Route::get('/', [PostController::class, 'index']);
E
}
