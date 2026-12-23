entry=php/laravel/csrf-token-mismatch

cause() {
  write resources/views/order.blade.php <<'E'
  <form method="POST" action="/orders">
    <input name="shoes" value="2">
  </form>
E
  write routes/web.php <<'E'
  <?php
  use Illuminate\Support\Facades\Route;

  Route::view('/', 'order');
  Route::post('/orders', fn () => 'Order saved');
E
}

try() {
  start_laravel
  # Open the form and send it, with the token if the form has one.
  token=$(page / -c cookies.txt | sed -n 's/.*name="_token" value="\([^"]*\)".*/\1/p')
  page /orders -b cookies.txt -H 'Accept: application/json' -d "_token=$token" -d shoes=2 | shows 'Order saved'
}

fix() {
  sed -i 's/^<form.*/&\n  @csrf/' resources/views/order.blade.php
  # Laravel can miss a change that comes less than a second after the last one.
  php artisan view:clear
}
