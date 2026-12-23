entry=php/laravel/vite-manifest-not-found

cause() {
  # A new project loads a font from the internet. This test doesn't need it.
  perl -0pi -e 's/^\s*fonts: \[.*?^\s*\],\n//ms; s/^import .*fonts.*\n//m' vite.config.js
  echo "<html><head>@vite('resources/js/app.js')</head><body>Shop</body></html>" > resources/views/welcome.blade.php
}

try() {
  visit /
}

fix() {
  npm install
  npm run build
}
