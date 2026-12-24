entry=security/php/redirect-from-request

unsafe() {
  write routes/web.php <<'E'
  <?php
  Route::get('/login', function () {
      return redirect(request('next'));
  });
E
}

works() {
  start_laravel
  page '/login?next=/orders' -o page.html -w '%{redirect_url}' | shows "127.0.0.1:$PORT/orders"
}

attack() {
  start_laravel
  page '/login?next=https://evil.example/login' -o page.html -w '%{redirect_url}' | shows evil.example
}

safe() {
  # Only the pages that we know.
  sed -i "s#return redirect(.*#\$pages = ['/orders' => '/orders', '/profile' => '/profile'];\n      return redirect(\$pages[request('next')] ?? '/');#" routes/web.php
}
