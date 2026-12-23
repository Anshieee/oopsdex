entry=php/laravel/mass-assignment

cause() {
  php artisan make:model Post
  write routes/web.php <<'E'
  <?php
  use App\Models\Post;
  use Illuminate\Support\Facades\Route;

  Route::get('/', fn () => new Post(['title' => 'Hello']));
E
}

try() {
  visit /
}

fix() {
  sed -i "s/^{\$/{\n    protected \$fillable = ['title'];\n/" app/Models/Post.php
}
