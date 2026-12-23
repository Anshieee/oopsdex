entry=js/node/heap-out-of-memory

cause() {
  # A limit that is too low for this build, like on a small server.
  echo 'NODE_OPTIONS=--max-old-space-size=20 npm run build' >build.sh
}

try() {
  bash build.sh
}

fix() {
  echo 'NODE_OPTIONS=--max-old-space-size=4096 npm run build' >build.sh
}
