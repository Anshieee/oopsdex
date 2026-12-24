---
title: A C# variable is put directly into an SQL query
files: '*.cs'
match:
  - '"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM|select\s[^"]*\sfrom|insert into|update\s[^"]*\sset|delete from)\s+\w[^"]*"\s*\+\s*([a-z_]|Request\b)'
  - '(\$@?|@\$)"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM|select\s[^"]*\sfrom|insert into|update\s[^"]*\sset|delete from)\s+\w[^"]*\{'
  - '[sS]tring\.Format\(\s*@?"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM|select\s[^"]*\sfrom|insert into|update\s[^"]*\sset|delete from)\s+\w[^"]*\{\d'
except: '\.(FromSql|FromSqlInterpolated|ExecuteSql(Interpolated)?(Async)?|SqlQuery(<[^>]*>)?)\(\s*(\$|@\$)'
unsafe:
  - 'var command = new SqlCommand("SELECT * FROM users WHERE id = " + id, connection);'
  - 'command.CommandText = $"SELECT * FROM users WHERE name = ''{name}''";'
  - 'var users = db.Users.FromSqlRaw($"SELECT * FROM users WHERE name = ''{name}''");'
  - 'var sql = string.Format("DELETE FROM users WHERE id = {0}", id);'
safe:
  - 'var command = new SqlCommand("SELECT * FROM users WHERE id = @id", connection);'
  - 'command.Parameters.AddWithValue("@id", id);'
  - 'var sql = $"SELECT * FROM {table} WHERE id = @id";'
  - 'var users = db.Users.FromSql($"SELECT * FROM users WHERE name = {name}");'
links:
  - https://learn.microsoft.com/en-us/dotnet/framework/data/adonet/configuring-parameters-and-parameter-data-types
  - https://learn.microsoft.com/en-us/ef/core/querying/sql-queries
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Write a name with `@` in the query, and pass the value separately:
   ```csharp
   var command = new SqlCommand("SELECT * FROM users WHERE id = @id", connection);
   command.Parameters.AddWithValue("@id", id);
   ```
2. In Entity Framework, use LINQ: `db.Users.Where(u => u.Name == name)`
3. If you need SQL there, use `FromSql($"... WHERE name = {name}")`. It passes the
   value separately. `FromSqlRaw($"...")` looks almost the same, but it doesn't.

Don't put quotes around `@id`. The database driver takes care of that.
