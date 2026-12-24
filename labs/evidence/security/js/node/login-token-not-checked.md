# Node.js reads a login token without checking its signature

Tested on 2026-12-24 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
npm install jsonwebtoken
write server.js <<'E'
import express from 'express';
import jwt from 'jsonwebtoken';

const app = express();
const key = process.env.JWT_SECRET;
app.get('/login', (req, res) => res.send(jwt.sign({ name: 'Sara', role: 'visitor' }, key)));
app.get('/me', (req, res) => {
  const user = jwt.decode(req.query.token);
  res.send(`${user.name} is ${user.role}`);
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
export JWT_SECRET; JWT_SECRET=$(openssl rand -hex 32)
serve node server.js
# A token that we write ourselves, without knowing the secret.
local token
token=$(node -p 'const t = (x) => Buffer.from(JSON.stringify(x)).toString("base64url");
  `${t({ alg: "HS256", typ: "JWT" })}.${t({ name: "Eve", role: "administrator" })}.wrong`')
page "/me?token=$token" | shows 'Eve is administrator'
````

The attack works:
````text
Eve is administrator
````

## 3. What Oopsdex finds
````text
server.js:8
  const user = jwt.decode(req.query.token);
````

## 4. The safe code
````sh
sed -i "s/jwt.decode(req.query.token)/jwt.verify(req.query.token, key, { algorithms: ['HS256'] })/" server.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>JsonWebTokenError: invalid signature<br> &nbsp; &nbsp;at /app/node_modules/jsonwebtoken/verify.js:171:19<br> &nbsp; &nbsp;at getSecret (/app/node_modules/jsonwebtoken/verify.js:97:14)<br> &nbsp; &nbsp;at module.expo
</body>
</html>
````
