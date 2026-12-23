# Laravel can't find the built CSS and JavaScript

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A new project loads a font from the internet. This test doesn't need it.
perl -0pi -e 's/^\s*fonts: \[.*?^\s*\],\n//ms; s/^import .*fonts.*\n//m' vite.config.js
echo "<html><head>@vite('resources/js/app.js')</head><body>Shop</body></html>" > resources/views/welcome.blade.php
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-23 13:50:36] local.ERROR: Vite manifest not found at: /app/public/build/manifest.json (View: /app/resources/views/welcome.blade.php) {"exception":"[object] (Illuminate\\View\\ViewException(code: 0): Vite manifes
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/View/Engines/PhpEngine.php(56): Illuminate\\View\\Engines\\CompilerEngine->handleViewException()
#1 /app/vendor/laravel/framework/src/Illuminate/View/Engines/CompilerEngine.php(72): Illuminate\\View\\Engines\\PhpEngine->evaluatePath()
#2 /app/vendor/laravel/framework/src/Illuminate/View/View.php(208): Illuminate\\View\\Engines\\CompilerEngine->get()
````

## 3. What Oopsdex says
````text
❌ Laravel can't find the built CSS and JavaScript
   Vite manifest not found at: /app/public/build/manifest.json (View: /app/resources/views/welcome.blade.php) {"exception":"[object] (Illuminate\\View\\ViewExcepti…
````

## 4. Apply the fix
````sh
npm install
npm run build
````

## 5. Run it again
The error is gone:
````text
GET /: HTTP 200
````
