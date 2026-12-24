---
title: PHP saves an uploaded file under the name from the visitor
files: '*.php'
match:
  - 'move_uploaded_file\s*\(.*,.*\$_FILES\s*\[[^\]]+\]\s*\[\s*["'']name["'']\s*\]'
  - '([Dd]ir\w*|DIR\w*|[Pp]ath\w*|[Ff]older\w*|/["''])\s*\.=?\s*(basename\s*\(\s*)?\$_FILES\s*\[[^\]]+\]\s*\[\s*["'']name["'']\s*\]'
  - '->(move|storeAs|storePubliclyAs|putFileAs)\(.*getClientOriginal(Name|Extension)\('
unsafe:
  - 'move_uploaded_file($_FILES[''photo''][''tmp_name''], ''uploads/'' . $_FILES[''photo''][''name'']);'
  - '$target_file = $target_dir . basename($_FILES["fileToUpload"]["name"]);'
  - '$target_path .= basename( $_FILES[ ''uploaded'' ][ ''name'' ] );'
  - '$file->move(public_path(''uploads''), $file->getClientOriginalName());'
safe:
  - 'move_uploaded_file($_FILES[''photo''][''tmp_name''], ''uploads/'' . bin2hex(random_bytes(16)) . ''.jpg'');'
  - '$path = $request->file(''photo'')->store(''photos'');'
  - 'echo ''Thank you for '' . htmlspecialchars($_FILES[''photo''][''name'']);'
links:
  - https://laravel.com/docs/filesystem#file-uploads
  - https://www.php.net/manual/en/features.file-upload.post-method.php
---

## Risk
A visitor can upload a file called `shell.php`. If the folder is public, they open it in
the browser, and your server runs their code. `basename` doesn't stop that.

## Fix
1. Make a new name yourself, and never take the name or the ending from the visitor.
   Laravel does both, from what is really in the file:
   `$path = $request->file('photo')->store('photos');`
2. Check what is in the file. In Laravel: `'photo' => ['required', 'image', 'max:2048']`
3. In plain PHP, look inside with `finfo` and allow only what you need:
   ```php
   $type = (new finfo(FILEINFO_MIME_TYPE))->file($_FILES['photo']['tmp_name']);
   $ending = ['image/jpeg' => 'jpg', 'image/png' => 'png'][$type] ?? exit('Only images');
   $name = bin2hex(random_bytes(16)) . '.' . $ending;
   ```
4. Save uploads outside the public folder if you can.
