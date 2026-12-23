---
title: Laravel can't find the built CSS and JavaScript
match: 'Vite manifest not found at: '
example: 'local.ERROR: Vite manifest not found at: /var/www/app/public/build/manifest.json (View: /var/www/app/resources/views/welcome.blade.php)'
links: https://laravel.com/docs/vite
---

## Cause
The page uses `@vite`, but the front-end files haven't been built, so
`public/build/manifest.json` doesn't exist.

## Fix
1. Install the packages: `npm install`
2. While developing, keep this running: `npm run dev`
3. On a server, build the files on every deploy: `npm run build`

If it only happens in tests, call `$this->withoutVite()` in the test.
