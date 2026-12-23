---
title: A Go variable is put directly into an SQL query
files: '*.go'
match:
  - '\.(Query|QueryRow|Exec|Raw)(Context)?\(\s*((ctx|[\w.]+Context\(\)),\s*)?fmt\.Sprintf\('
  - '\.(Query|QueryRow|Exec|Raw)(Context)?\(([^"`]*,\s*)?("[^"]*"|`[^`]*`)\s*\+\s*[a-zA-Z]'
  - 'fmt\.Sprintf\(\s*["`]\s*(SELECT|INSERT INTO|UPDATE|DELETE FROM)\s'
  - '["`]\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*["`]\s*\+\s*[a-zA-Z]'
except: 'QuoteIdentifier\('
unsafe:
  - 'rows, err := db.Query(fmt.Sprintf("SELECT * FROM users WHERE name = ''%s''", name))'
  - 'row := db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = "+id)'
  - '_, err := db.Exec("DELETE FROM users WHERE id = " + id)'
  - 'query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", id)'
  - 'query := "DELETE FROM users WHERE id = " + id'
safe:
  - 'rows, err := db.Query("SELECT * FROM users WHERE name = ?", name)'
  - 'row := db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = $1", id)'
  - '_, err := db.Exec(query, status, fmt.Sprintf("%d days", days))'
  - 'query := `SELECT true FROM users WHERE ` + pq.QuoteIdentifier(field) + ` = $1`'
links: https://go.dev/doc/database/sql-injection
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Write a placeholder and pass the value as an argument:
   - MySQL and SQLite: `db.Query("... WHERE name = ?", name)`
   - PostgreSQL: `db.Query("... WHERE name = $1", name)`
2. Table and column names can't be passed that way. Only accept names from a
   fixed list.
