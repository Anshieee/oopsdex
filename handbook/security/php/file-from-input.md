---
title: The visitor chooses which PHP file is loaded
files: '*.php'
match: '(^|[^\w$>])(include|require)(_once)?\b[^;\[]*\$_(GET|POST|COOKIE|REQUEST)\b'
unsafe:
  - 'include $_GET[''page''] . ''.php'';'
  - 'require_once(''pages/'' . $_REQUEST[''page'']);'
  - 'include "lang/{$_COOKIE[''lang'']}.php";'
safe:
  - 'include __DIR__ . ''/pages/home.php'';'
  - 'include $pages[$_GET[''page'']] ?? ''pages/home.php'';'
links: https://www.php.net/manual/en/function.include.php
---

## Risk
With `../`, a visitor can leave the folder and load other files of the server. If one
of them contains text from the visitor, like an uploaded file or a log, PHP runs it as
code. Then the attacker controls your server.

## Fix
1. Make a list of the pages that exist, and load only those:
   ```php
   $pages = ['home' => 'pages/home.php', 'contact' => 'pages/contact.php'];
   include $pages[$_GET['page'] ?? 'home'] ?? 'pages/home.php';
   ```
2. Adding `.php` at the end isn't enough. The visitor can still load every other PHP
   file, for example one that is only for administrators.
