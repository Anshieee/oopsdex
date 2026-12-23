entry=js/node/cannot-find-module

cause() {
  # The code imports Express, but it isn't in package.json.
  npm uninstall express
}

try() {
  visit /
}

fix() {
  npm install express
}
