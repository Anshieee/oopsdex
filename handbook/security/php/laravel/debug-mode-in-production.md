---
title: Debug mode is on in the settings for the public website
files:
  - '.env.production'
  - '.env.prod'
match: '^\s*(export\s+)?APP_DEBUG\s*=\s*["''(]*(?i:true|1)\b'
unsafe:
  - 'APP_DEBUG=true'
  - 'APP_DEBUG="true"'
safe:
  - 'APP_DEBUG=false'
  - '#APP_DEBUG=true'
links: https://laravel.com/docs/configuration#debug-mode
---

## Risk
When something fails, every visitor sees the full error page. It can show code, file
paths, database queries and settings, which helps an attacker.

## Fix
1. Switch it off in this file: `APP_DEBUG=false`
2. If the settings are cached on the server, load them again: `php artisan config:cache`
3. To see what went wrong, read `storage/logs/laravel.log` on the server.
