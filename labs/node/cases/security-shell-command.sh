entry=security/js/node/shell-command

unsafe() {
  echo 'SECRET_KEY=only-for-the-server' >.env
  write server.js <<'E'
  import { exec, execFile } from 'node:child_process';
  import express from 'express';

  const app = express();
  app.get('/size', (req, res) => {
    const file = req.query.file;
    exec(`wc -c ${file}`, (error, output) => res.send(output));
  });
  app.listen(process.env.PORT);
E
}

works() {
  serve node server.js
  page '/size?file=package.json' | shows package.json
}

attack() {
  serve node server.js
  # Ask for: package.json; cat .env
  page '/size?file=package.json;+cat+.env' | shows SECRET_KEY
}

safe() {
  sed -i "s/exec(\`.*\`,/execFile('wc', ['-c', file],/" server.js
}
