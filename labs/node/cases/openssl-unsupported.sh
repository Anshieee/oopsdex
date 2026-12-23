entry=js/node/openssl-unsupported

cause() {
  # An old project. The last version of webpack 4, 4.47, no longer has this problem.
  npm install --save-dev webpack@4.46 webpack-cli@4
}

try() {
  npm run build
}

fix() {
  # The stopgap must work too.
  NODE_OPTIONS=--openssl-legacy-provider npm run build
  npm install --save-dev webpack@5 webpack-cli@latest
}
