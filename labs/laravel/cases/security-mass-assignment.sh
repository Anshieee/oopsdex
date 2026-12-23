entry=security/php/laravel/mass-assignment

unsafe() {
  php artisan make:model Member
  sed -i 's/^{$/{\n    protected $guarded = [];\n/' app/Models/Member.php
  write routes/web.php <<'E'
  <?php
  use App\Models\Member;
  use Illuminate\Http\Request;
  use Illuminate\Support\Facades\Route;

  Route::get('/join', fn (Request $request) => new Member($request->all()));
E
}

works() {
  start_laravel
  page '/join?name=Eve' | shows '"name":"Eve"'
}

attack() {
  start_laravel
  page '/join?name=Eve&is_admin=1' | shows '"is_admin":"1"'
}

safe() {
  sed -i "s/\$guarded = \[\]/\$fillable = ['name', 'email']/" app/Models/Member.php
  sed -i "s/\$request->all()/\$request->validate(['name' => 'required'])/" routes/web.php
}
