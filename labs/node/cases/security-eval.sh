entry=security/js/node/eval

unsafe() {
  echo 'SECRET_KEY=only-for-the-server' >.env
  write server.js <<'E'
  import express from 'express';

  const app = express();
  app.get('/total', (req, res) => {
    const total = eval(req.query.formula);
    res.send(`Total: ${total}`);
  });
  app.listen(process.env.PORT);
E
}

works() {
  serve node --env-file=.env server.js
  page '/total?formula=3*(2%2B4)' | shows 'Total: 18'
}

attack() {
  serve node --env-file=.env server.js
  page '/total?formula=process.env.SECRET_KEY' | shows only-for-the-server
}

safe() {
  # A math library that doesn't run code.
  npm install mathjs
  sed -i "1i import { evaluate } from 'mathjs';" server.js
  sed -i 's/eval(req/evaluate(req/' server.js
}
