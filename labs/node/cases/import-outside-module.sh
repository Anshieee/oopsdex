entry=js/node/import-outside-module

cause() {
  # New versions of "npm init" write this. The shop uses import.
  npm pkg set type=commonjs
}

try() {
  visit /
}

fix() {
  npm pkg set type=module
}
