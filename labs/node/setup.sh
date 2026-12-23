# A small shop with the newest Express, React and webpack, and PostgreSQL inside
# Node.js (PGlite).
unset NODE_OPTIONS NODE_PATH # settings of this computer that would change the results

setup() {
  command -v lsof || as_admin apt-get install -y lsof
  npm init -y
  npm pkg set type=module scripts.start='node server.js' scripts.build='webpack --mode=production'
  npm install express react react-dom @electric-sql/pglite
  npm install --save-dev webpack webpack-cli esbuild
  write server.js <<'E'
  import express from 'express';

  const app = express();
  const port = process.env.PORT;
  app.get('/', (req, res) => res.send('Welcome'));
  app.listen(port, (error) => {
    if (error) throw error;
    console.log(`The shop is open on port ${port}`);
  });
E
  write src/index.js <<'E'
  import { createElement } from 'react';
  import { createRoot } from 'react-dom/client';

  createRoot(document.body).render(createElement('h1', null, 'Welcome'));
E
}

versions() {
  echo "Node.js $(node --version | tr -d v)"
  echo "npm $(npm --version)"
  local package
  for package in express react react-dom @electric-sql/pglite webpack; do
    echo "$package $(node -p 'JSON.parse(fs.readFileSync(`node_modules/${process.argv[1]}/package.json`)).version' "$package")"
  done
}

# visit <path> starts the shop and opens a page. If it doesn't start, it prints the
# error.
visit() {
  serve node server.js
  page "$1"
}
