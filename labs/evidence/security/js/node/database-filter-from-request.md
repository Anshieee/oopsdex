# A visitor may be able to change a MongoDB filter (NoSQL injection)

Tested on 2026-12-24 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
serve node server.js
page /login -H 'Content-Type: application/json' \
  -d '{"email": "admin@shop.example", "password": {"$ne": ""}}' | shows Welcome
````

The attack works:
````text
Welcome admin@shop.example
````

## 3. What Oopsdex finds
````text
server.js:7
  const user = await User.findOne({ email: req.body.email, password: req.body.password });
````

## 4. The safe code
````sh
sed -i 's/email: req.body.email, password: req.body.password/email: String(req.body.email), password: String(req.body.password)/' server.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Wrong password
````
