---
title: A Rust variable is put directly into an SQL query
files: '*.rs'
match:
  - '\b(query|query_as|query_scalar|query_one|query_row|sql_query|execute|prepare)(::<.*>)?\(\s*&?(\w+,\s*&?)?format!\('
  - 'format!\(\s*(r#*)?"\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*\{'
unsafe:
  - 'let rows = sqlx::query(&format!("SELECT * FROM users WHERE name = ''{name}''"))'
  - 'conn.execute(&format!("DELETE FROM users WHERE id = {id}"), [])?;'
  - 'diesel::sql_query(format!("SELECT * FROM users WHERE id = {}", id))'
  - 'let query = format!("SELECT * FROM users WHERE id = {id}");'
safe:
  - 'let rows = sqlx::query("SELECT * FROM users WHERE name = $1").bind(name)'
  - 'conn.execute("DELETE FROM users WHERE id = ?1", [id])?;'
links: https://docs.rs/sqlx/latest/sqlx/fn.query.html
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables. Rust's own
safety rules don't prevent this.

## Fix
Write a placeholder and pass the value separately:
- sqlx: `sqlx::query("... WHERE name = $1").bind(name)` (`?` for MySQL and
  SQLite)
- rusqlite: `conn.execute("... WHERE id = ?1", [id])`
- Diesel: use the query builder, like `users.filter(name.eq(value))`
