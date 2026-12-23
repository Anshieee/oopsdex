# A JavaScript variable is put directly into an SQL query

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write server.js <<'E'
import express from 'express';
import { PGlite } from '@electric-sql/pglite';

const db = new PGlite();
await db.exec(`
  CREATE TABLE users (name text, email text);
  INSERT INTO users VALUES ('Ana', 'ana@example.com'), ('Boss', 'secret-boss@example.com');
`);

const app = express();
app.get('/users', async (req, res) => {
  const name = req.query.name;
  const result = await db.query(`SELECT * FROM users WHERE name = '${name}'`);
  res.json(result.rows);
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
serve node server.js
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
[{"name":"Ana","email":"ana@example.com"},{"name":"Boss","email":"secret-boss@example.com"}]
````

## 3. What Oopsdex finds
````text
server.js:13
  const result = await db.query(`SELECT * FROM users WHERE name = '${name}'`);
````

## 4. The safe code
````sh
sed -i "s/db.query(.*/db.query('SELECT * FROM users WHERE name = \$1', [name]);/" server.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````
