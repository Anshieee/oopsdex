entry=js/npm/eresolve

cause() {
  # react-dom 18 needs react 18, but the project has react 19.
  npm pkg set dependencies.react=^19.0.0 dependencies.react-dom=^18.0.0
}

try() {
  npm install
}

fix() {
  npm install react@19 react-dom@19
}
