entry=security/php/unescaped-output

unsafe() {
  # Plain PHP, without Laravel.
  write public/search.php <<'E'
  <p>You searched for: <?= $_GET['q'] ?? '' ?></p>
  <input name="q" value="<?= $_GET['q'] ?? '' ?>">
E
}

works() {
  serve php -S "127.0.0.1:$PORT" -t public
  page '/search.php?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  serve php -S "127.0.0.1:$PORT" -t public
  # Search for: "><script>steal()</script>
  page '/search.php?q="><script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe() {
  sed -i "s/\$_GET\['q'\] ?? ''/htmlspecialchars(&)/" public/search.php
}
