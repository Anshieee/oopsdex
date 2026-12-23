---
title: A JavaScript variable is put directly into an SQL query
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match:
  - '\.(query|execute|raw|\$queryRawUnsafe|\$executeRawUnsafe)\(\s*(`[^`]*\$\{|"[^"]*"\s*\+|''[^'']*''\s*\+)'
  - '["'']\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*["'']\s*\+\s*[\w(]'
  - '(^|[\s=(:,+])`\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*\$\{'
unsafe:
  - 'const rows = await db.query(`SELECT * FROM users WHERE id = ${id}`);'
  - 'db.query("SELECT * FROM users WHERE name = ''" + name + "''");'
  - 'await db.execute(''DELETE FROM users WHERE id = '' + id);'
  - 'knex.raw(`SELECT * FROM users WHERE id = ${id}`);'
  - 'await prisma.$queryRawUnsafe(`SELECT * FROM users WHERE id = ${id}`);'
  - 'const query = "SELECT id FROM users WHERE login = ''" + req.body.login + "''";'
  - 'const query = `DELETE FROM users WHERE id = ${id}`;'
safe:
  - 'const rows = await db.query("SELECT * FROM users WHERE id = $1", [id]);'
  - 'await prisma.$queryRaw`SELECT * FROM users WHERE id = ${id}`;'
  - 'const rows = await sql`SELECT * FROM users WHERE id = ${id}`;'
links: https://cheatsheetseries.owasp.org/cheatsheets/Query_Parameterization_Cheat_Sheet.html
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Write a placeholder and pass the value separately:
   - PostgreSQL (`pg`): `db.query("... WHERE id = $1", [id])`
   - MySQL (`mysql2`): `db.execute("... WHERE id = ?", [id])`
2. With Prisma, use `$queryRaw` with a template, not `$queryRawUnsafe`.
