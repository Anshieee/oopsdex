entry=php/allowed-memory-size-exhausted

cause() {
  php -r 'for ($i = 0; $i < 400000; $i++) echo "order $i;", str_repeat("x", 100), "\n";' > orders.csv
  write count.php <<'E'
  <?php
  $orders = file('orders.csv');
  echo count($orders), " orders\n";
E
}

try() {
  php -d memory_limit=32M count.php
}

fix() {
  # Read one line at a time instead of the whole file.
  write count.php <<'E'
  <?php
  $count = 0;
  foreach (new SplFileObject('orders.csv') as $line) {
      if ($line !== '') $count++;
  }
  echo $count, " orders\n";
E
}
