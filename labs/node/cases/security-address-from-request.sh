entry=security/js/node/address-from-request

unsafe() {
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
}

works() {
  serve node server.js
  page "/preview?url=http://localhost:$PORT/pictures/logo" | shows 'a nice logo'
}

attack() {
  serve node server.js
  page "/preview?url=http://127.0.0.1:$((PORT + 1))/" | shows 'secret names'
}

safe() {
  # Only the websites that we know. In a real app, also ask for https.
  sed -i "s/const answer = .*/const address = new URL(req.query.url);\n\
    const allowed = ['localhost:' + process.env.PORT];\n\
    if (!allowed.includes(address.host)) return res.sendStatus(400);\n\
    const answer = await fetch(address, { redirect: 'error' });/" server.js
}
