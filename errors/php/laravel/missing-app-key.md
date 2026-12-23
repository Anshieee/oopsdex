---
title: Laravel has no application key
match: 'No application encryption key has been specified'
example: 'local.ERROR: No application encryption key has been specified. {"exception":"[object] (Illuminate\\Encryption\\MissingAppKeyException(code: 0)'
links: https://laravel.com/docs/encryption
---

## Cause
`APP_KEY` is empty. Laravel needs it to encrypt cookies and sessions. This is
common right after cloning a project, because `.env` is not in Git.

## Fix
1. If there is no `.env` file yet, create it: `cp .env.example .env`
2. Create a key: `php artisan key:generate`
3. If the error stays, the old settings are cached: `php artisan config:clear`

On a live site, put back the key it used before. With a new key, everyone is
logged out and data that was already encrypted can't be read.
