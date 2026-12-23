# A JavaScript variable is put into a system command

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
serve node server.js
# Ask for: package.json; cat .env
page '/size?file=package.json;+cat+.env' | shows SECRET_KEY
````

The attack works:
````text
558 package.json
SECRET_KEY=only-for-the-server
````

## 3. What Oopsdex finds
````text
server.js:7
  exec(`wc -c ${file}`, (error, output) => res.send(output));
````

## 4. The safe code
````sh
sed -i "s/exec(\`.*\`,/execFile('wc', ['-c', file],/" server.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
