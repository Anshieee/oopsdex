entry=security/php/shell-command

unsafe() {
  write routes/web.php <<'E'
  <?php
  use Illuminate\Support\Facades\Process;

  Route::get('/size', function () {
      $file = request('file');
      return shell_exec("wc -c $file");
  });
E
}

works() {
  start_laravel
  page '/size?file=robots.txt' | shows robots.txt
}

attack() {
  start_laravel
  # Ask for: robots.txt; cat ../.env
  page '/size?file=robots.txt;+cat+../.env' | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
}

safe() {
  sed -i "s/shell_exec(.*/Process::run(['wc', '-c', \$file])->output();/" routes/web.php
}
