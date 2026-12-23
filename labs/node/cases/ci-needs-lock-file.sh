entry=js/npm/ci-needs-lock-file

cause() {
  rm package-lock.json
}

try() {
  npm ci
}

fix() {
  npm install
}
