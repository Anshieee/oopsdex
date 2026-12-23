# Node.js doesn't check who it is talking to

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
serve node bank.js impostor
node pay.js || true
page / | shows our-password
````

The attack works:
````text
Hello from the impostor
The impostor received: our-password
````

## 3. What Oopsdex finds
````text
pay.js:4
  const agent = new https.Agent({ rejectUnauthorized: false });
````

## 4. The safe code
````sh
sed -i "s/rejectUnauthorized: false/ca: fs.readFileSync('company-ca.pem')/" pay.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
node:events:497
      throw er; // Unhandled 'error' event
      ^
Error: self-signed certificate
    at TLSSocket.onConnectSecure (node:internal/tls/wrap:1879:34)
    at TLSSocket.emit (node:events:519:28)
    at TLSSocket._finishInit (node:internal/tls/wrap:1264:8)
    at ssl.onhandshakedone (node:internal/tls/wrap:1050:12)
Emitted 'error' event on ClientRequest instance at:
    at emitErrorEvent (node:_http_client:108:11)
    at TLSSocket.socketErrorListener (node:_http_client:575:5)
    at TLSSocket.emit (node:events:519:28)
    at emitErrorNT (node:internal/streams/destroy:170:8)
    at emitErrorCloseNT (node:internal/streams/destroy:129:3)
    at process.processTicksAndRejections (node:internal/process/task_queues:89:21) {
  code: 'DEPTH_ZERO_SELF_SIGNED_CERT'
}
Node.js v22.24.0
The impostor received: nothing
````
