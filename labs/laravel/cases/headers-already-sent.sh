entry=php/headers-already-sent

cause() {
  # Plain PHP, without Laravel. There are empty lines after the ?> in config.php.
  printf '<?php\n$home = "/home";\n?>\n\n\n' > public/config.php
  write public/login.php <<'E'
  <?php
  require 'config.php';
  header("Location: $home");
  exit;
E
}

try() {
  serve php -d display_errors=1 -d output_buffering=0 -S "127.0.0.1:$PORT" -t public
  page /login.php -i | shows '302 Found' # a redirect
}

fix() {
  # Delete the ?> and the empty lines after it.
  sed -i '/^?>/,$d' public/config.php
}
