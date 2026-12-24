entry=security/js/node/database-filter-from-request

unsafe() {
  # Mingo understands the same filters as MongoDB, without a database server.
  npm install mingo
  write users.js <<'E'
  import { find } from 'mingo';

  const users = [{ email: 'admin@shop.example', password: 'nobody-knows-this' }];
  export const User = { findOne: async (filter) => find(users, filter).next() };
E
  write server.js <<'E'
  import express from 'express';
  import { User } from './users.js';

  const app = express();
  app.use(express.json());
  app.post('/login', async (req, res) => {
    const user = await User.findOne({ email: req.body.email, password: req.body.password });
    res.send(user ? `Welcome ${user.email}` : 'Wrong password');
  });
  app.listen(process.env.PORT);
E
}

login() { page /login -H 'Content-Type: application/json' -d "$1"; }

works() {
  serve node server.js
  login '{"email": "admin@shop.example", "password": "nobody-knows-this"}' | shows Welcome
  login '{"email": "admin@shop.example", "password": "a guess"}' | shows 'Wrong password'
}

attack() {
  serve node server.js
  page /login -H 'Content-Type: application/json' \
    -d '{"email": "admin@shop.example", "password": {"$ne": ""}}' | shows Welcome
}

safe() {
  sed -i 's/email: req.body.email, password: req.body.password/email: String(req.body.email), password: String(req.body.password)/' server.js
}
