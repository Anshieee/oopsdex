---
title: PHP can't find a class that the code uses
match: 'Class ["''][\w\\]+["''] not found'
example:
  - 'local.ERROR: Class "App\Models\Post" not found {"exception":"[object] (Error(code: 0)'
  - 'Class ''App\Post'' not found'
links:
  - https://www.php.net/manual/en/language.namespaces.importing.php
  - https://getcomposer.org/doc/04-schema.md#psr-4
---

## Cause
PHP looked for the class under exactly the name in the error, and no file has it.
Usually the `use` line is missing, so PHP looks in the namespace of the current
file. Or the class is in a file or namespace with another name.

## Fix
1. If the error shows the wrong namespace, like `App\Http\Controllers\Post` for a
   model, import the class at the top of the file that uses it:
   ```php
   use App\Models\Post;
   ```
2. If the name in the error is right, compare it with the file.
   `App\Models\Post` must be in `app/Models/Post.php`, with these lines:
   ```php
   namespace App\Models;

   class Post extends Model
   ```
   Upper and lower case count too. Linux servers care about it, Windows and
   macOS usually don't, so this can fail only after a deploy.
3. Let Composer look for wrong names: `composer dump-autoload -o`
   It prints "does not comply with psr-4" for each file with a wrong namespace.
4. If the class isn't yours, its package or PHP extension is missing. Run
   `composer install`, or install the extension: `Redis` needs `redis`, and
   `ZipArchive` needs `zip`. `php -m` lists the ones that you have.
