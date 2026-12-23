---
title: Laravel's debug mode is switched on in the code
files: 'config/app.php'
match: '[''"]debug[''"]\s*=>\s*(true|env\(\s*[''"]APP_DEBUG[''"]\s*,\s*true)'
unsafe:
  - '''debug'' => true,'
  - '''debug'' => env(''APP_DEBUG'', true),'
safe:
  - '''debug'' => (bool) env(''APP_DEBUG'', false),'
links: https://laravel.com/docs/configuration#debug-mode
---

## Risk
When something fails, visitors see the full error page. It can show code, file
paths, database queries and settings, which helps an attacker.

## Fix
1. Read it from the environment, and make "off" the default:
   `'debug' => (bool) env('APP_DEBUG', false),`
2. Set `APP_DEBUG=true` only in the `.env` file on your own computer.
