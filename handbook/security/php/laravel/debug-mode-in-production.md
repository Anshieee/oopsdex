---
title: Debug mode is on in the settings for the public website
files:
  - '.env.production'
  - '.env.prod'
match: '^\s*(export\s+)?APP_DEBUG\s*=\s*["'']?(true|TRUE|on|1)\b'
unsafe:
  - 'APP_DEBUG=true'
  - 'APP_DEBUG="true"'
  - 'export APP_DEBUG=1'
safe:
  - 'APP_DEBUG=false'
  - '#APP_DEBUG=true'
  - 'APP_DEBUG='
links: https://laravel.com/docs/configuration#debug-mode
---

## Risk
When something fails, every visitor sees the full error page. It can show code, file
paths, database queries and settings, which helps an attacker.

## Fix
1. Switch it off in this file: `APP_DEBUG=false`
   Visitors then only see "Server Error".
2. If your server uses `php artisan config:cache`, run it again. Until then, Laravel still
   uses the old value.
3. You still find the full error in the log: `storage/logs/laravel.log`
4. Keep `APP_DEBUG=true` only in the `.env` file on your own computer.
