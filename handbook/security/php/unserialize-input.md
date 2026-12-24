---
title: PHP turns input from a visitor into objects
files: '*.php'
match: '\bunserialize\s*\([^;]*\$_(GET|POST|COOKIE|REQUEST)\b'
unsafe:
  - '$cart = unserialize($_COOKIE[''cart'']);'
  - '$cart = unserialize(base64_decode($_POST[''cart'']));'
safe:
  - '$cart = json_decode($_COOKIE[''cart''], true);'
  - '$cart = unserialize($cache->get(''cart''));'
links: https://www.php.net/manual/en/function.unserialize.php
---

## Risk
The visitor decides which objects PHP creates and what is in them. Some classes, also
in installed packages, run code when an object is created or deleted. With the right
text, an attacker can delete files or run their own commands on your server.

## Fix
1. Use JSON. It only contains data and never creates objects of your classes:
   ```php
   setcookie('cart', json_encode($cart));
   $cart = json_decode($_COOKIE['cart'], true);
   ```
2. Check the values too, because a visitor can still change them, like a price.
3. `allowed_classes` alone isn't enough. The PHP documentation says not to use
   `unserialize` for input from visitors, even with this option.
