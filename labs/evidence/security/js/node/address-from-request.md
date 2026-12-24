# A visitor may choose which address Node.js opens (SSRF)

Tested on 2026-12-24 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write server.js <<'E'
import http from 'node:http';
import express from 'express';

// Only for programs on this server.
http.createServer((req, res) => res.end('customers: 3 secret names')).listen(process.env.PORT - -1, '127.0.0.1');

const app = express();
app.get('/preview', async (req, res) => {
  const answer = await fetch(req.query.url);
  res.send(await answer.text());
});
app.get('/pictures/logo', (req, res) => res.send('a nice logo'));
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
serve node server.js
page "/preview?url=http://127.0.0.1:$((PORT + 1))/" | shows 'secret names'
````

The attack works:
````text
customers: 3 secret names
````

## 3. What Oopsdex finds
````text
server.js:9
  const answer = await fetch(req.query.url);
````

## 4. The safe code
````sh
# Only the websites that we know. In a real app, also ask for https.
sed -i "s/const answer = .*/const address = new URL(req.query.url);\n\
  const allowed = ['localhost:' + process.env.PORT];\n\
  if (!allowed.includes(address.host)) return res.sendStatus(400);\n\
  const answer = await fetch(address, { redirect: 'error' });/" server.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Bad Request
````
