---
title: PHP can't find this key in the array
match: 'Undefined array key'
example:
  - 'Warning: Undefined array key "name" in /app/index.php on line 3'
  - 'local.ERROR: Undefined array key "name"'
  - 'Warning: Undefined array key 5 in /app/index.php on line 4'
links: https://www.php.net/manual/en/language.types.array.php
---

## Cause
The code reads a key that isn't in the array, like `$user["name"]` when `$user` has
no `name`. Often a form field or a URL parameter wasn't sent, the key is spelled
differently, or a list is shorter than expected. PHP then uses `null` and continues.
Laravel stops with an error page instead.

## Fix
1. Look at what is really in the array, just before the line in the message:
   ```php
   var_dump($user);
   ```
   Compare the spelling. `Name` and `name` are two different keys.
2. If the key may be missing, give a default value with `??`:
   ```php
   $name = $_POST["name"] ?? "Guest";
   ```
3. If the code should only run when the key is there, check it first:
   ```php
   if (isset($user["name"])) {
       echo $user["name"];
   }
   ```
   `isset()` also says no if the value is `null`. To accept `null`, use
   `array_key_exists("name", $user)`.

If the key should always be there, find out why it's missing. Don't hide the warning
with `@` or `??`, because the wrong data then causes a problem somewhere else.
