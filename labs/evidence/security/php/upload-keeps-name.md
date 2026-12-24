# PHP saves an uploaded file under the name from the visitor

Tested on 2026-12-24 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
start_laravel
page /api/photo -F photo=@shell.php
# Open the uploaded file. The server runs it.
page /photos/shell.php | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
````

The attack works:
````text
SavedAPP_KEY=(the secret key)
````

## 3. What Oopsdex finds
````text
routes/api.php:4
  $file->move(public_path('photos'), $file->getClientOriginalName());
````

## 4. The safe code
````sh
rm -r public/photos
sed -i "s/  \$file = .*/  request()->validate(['photo' => ['required', 'image']]);\n      \$file = request()->file('photo');/" routes/api.php
sed -i "s/  \$file->move(.*/  \$file->store('photos', 'public');/" routes/api.php
php artisan storage:link
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{"message":"The photo field must be an image.","errors":{"photo":["The photo field must be an image."]}}
````
