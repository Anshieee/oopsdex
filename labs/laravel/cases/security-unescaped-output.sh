entry=security/php/laravel/unescaped-output

unsafe() {
  echo "<?php Route::view('/search', 'search');" > routes/web.php
  echo "<p>You searched for: {!! request('q') !!}</p>" > resources/views/search.blade.php
}

works() {
  start_laravel
  page '/search?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  start_laravel
  page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe() {
  echo "<p>You searched for: {{ request('q') }}</p>" > resources/views/search.blade.php
  php artisan view:clear
}
