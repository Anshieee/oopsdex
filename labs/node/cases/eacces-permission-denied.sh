entry=js/npm/eacces-permission-denied

# Its own settings file, so the test doesn't change the npm of this computer.
export NPM_CONFIG_USERCONFIG=$APP/npmrc

cause() {
  write price-tag/package.json <<'E'
  { "name": "price-tag", "version": "1.0.0", "bin": "price-tag.js" }
E
  write price-tag/price-tag.js <<'E'
  #!/usr/bin/env node
  console.log('Shoes: 50');
E
  # A folder that this user can't write to, like /usr/local/lib.
  mkdir system
  chmod a-w system
  npm config set prefix "$PWD/system"
}

try() {
  npm install -g ./price-tag
}

fix() {
  # Usually ~/.npm-global
  npm config set prefix "$PWD/.npm-global"
}
