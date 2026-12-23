entry=security/js/node/tls-check-off

unsafe() {
  make_certificates
  # The bank, or an impostor with a wrong certificate. Its page on $PORT shows what
  # it received.
  write bank.js <<'E'
  import fs from 'node:fs';
  import http from 'node:http';
  import https from 'node:https';

  const name = process.argv[2];
  const port = Number(process.env.PORT);
  let received = 'nothing';
  const files = { key: fs.readFileSync(`${name}.key`), cert: fs.readFileSync(`${name}.pem`) };
  https.createServer(files, (req, res) => {
    received = req.headers.authorization;
    res.end(`Hello from the ${name}\n`);
  }).listen(port + 1, () => {
    http.createServer((req, res) => res.end(`The ${name} received: ${received}\n`)).listen(port);
  });
E
  write pay.js <<'E'
  import fs from 'node:fs';
  import https from 'node:https';

  const agent = new https.Agent({ rejectUnauthorized: false });
  const headers = { authorization: 'our-password' };
  const url = `https://localhost:${Number(process.env.PORT) + 1}/`;
  https.get(url, { agent, headers }, (res) => res.pipe(process.stdout));
E
}

works() {
  serve node bank.js bank
  node pay.js | shows 'Hello from the bank'
}

attack() {
  serve node bank.js impostor
  node pay.js || true
  page / | shows our-password
}

safe() {
  sed -i "s/rejectUnauthorized: false/ca: fs.readFileSync('company-ca.pem')/" pay.js
}

make_certificates() {
  # The company's own certificate, and one for the bank that the company signed.
  openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=Our company' -keyout company-ca.key -out company-ca.pem
  openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost' \
    -addext 'basicConstraints=critical,CA:FALSE' -CA company-ca.pem -CAkey company-ca.key -keyout bank.key -out bank.pem
  # The impostor signed its certificate itself.
  openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost' \
    -keyout impostor.key -out impostor.pem
}
