entry=php/laravel/class-not-found

cause() {
  php artisan make:model Post --migration
  php artisan migrate --force
  write app/Http/Controllers/PostController.php <<'E'
  <?php
  namespace App\Http\Controllers;

  class PostController extends Controller
  {
      public function index() { return 'Posts: '.Post::count(); }
  }
E
  write routes/web.php <<'E'
  <?php
  use App\Http\Controllers\PostController;
  use Illuminate\Support\Facades\Route;

  Route::get('/', [PostController::class, 'index']);
E
}

try() {
  visit /
}

fix() {
  sed -i 's/^namespace .*;$/&\n\nuse App\\Models\\Post;/' app/Http/Controllers/PostController.php
}
