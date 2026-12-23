entry=php/composer/requirements-could-not-be-resolved

cause() {
  # A version that doesn't work with this version of Laravel.
  sed -i 's|"require": {|"require": {\n        "psr/log": "^1.0",|' composer.json
}

try() {
  composer update psr/log --no-ansi --no-scripts --dry-run
}

fix() {
  composer why-not psr/log 1.0 || true
  sed -i 's|"psr/log": "^1.0"|"psr/log": "^3.0"|' composer.json
}
