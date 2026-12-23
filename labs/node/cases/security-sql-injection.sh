entry=security/js/node/sql-injection

unsafe() {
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
}

works() {
  serve node server.js
  page '/users?name=Ana' | shows ana@example.com
}

attack() {
  serve node server.js
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe() {
  sed -i "s/db.query(.*/db.query('SELECT * FROM users WHERE name = \$1', [name]);/" server.js
}
