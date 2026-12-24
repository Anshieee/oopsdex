entry=security/js/node/login-token-not-checked

unsafe() {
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
}

works() {
  export JWT_SECRET; JWT_SECRET=$(openssl rand -hex 32)
  serve node server.js
  page "/me?token=$(page /login)" | shows 'Sara is visitor'
}

attack() {
  export JWT_SECRET; JWT_SECRET=$(openssl rand -hex 32)
  serve node server.js
  # A token that we write ourselves, without knowing the secret.
  local token
  token=$(node -p 'const t = (x) => Buffer.from(JSON.stringify(x)).toString("base64url");
    `${t({ alg: "HS256", typ: "JWT" })}.${t({ name: "Eve", role: "administrator" })}.wrong`')
  page "/me?token=$token" | shows 'Eve is administrator'
}

safe() {
  sed -i "s/jwt.decode(req.query.token)/jwt.verify(req.query.token, key, { algorithms: ['HS256'] })/" server.js
}
