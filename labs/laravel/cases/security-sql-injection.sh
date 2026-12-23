entry=security/php/sql-injection

unsafe() {
  add_users
  write routes/web.php <<'E'
  <?php
  use Illuminate\Support\Facades\DB;
  use Illuminate\Support\Facades\Route;

  Route::get('/users', function () {
      $name = request('name');
      return DB::select("select name, email from users where name = '$name'");
  });
E
}

works() {
  start_laravel
  page '/users?name=Ana' | shows ana@example.com
}

attack() {
  start_laravel
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe() {
  sed -i "s/DB::select(.*/DB::select('select name, email from users where name = ?', [\$name]);/" routes/web.php
}

add_users() {
  php artisan tinker --execute='foreach (["Ana" => "ana", "Boss" => "secret-boss"] as $name => $mail)
    DB::table("users")->insert(["name" => $name, "email" => "$mail@example.com", "password" => "-"]);'
}
