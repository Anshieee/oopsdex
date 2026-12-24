---
title: A Java variable is put directly into an SQL query
files: '*.java'
match:
  - '"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM|select\s[^"]*\sfrom|insert into|update\s[^"]*\sset|delete from)\s+\w[^"]*"\s*\+\s*[a-z_]'
  - 'String\.format\(\s*"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM|select\s[^"]*\sfrom|insert into|update\s[^"]*\sset|delete from)\s+\w[^"]*%s'
unsafe:
  - 'statement.executeQuery("SELECT * FROM users WHERE id = " + id);'
  - 'String sql = "DELETE FROM users WHERE name = ''" + name + "''";'
  - 'String sql = String.format("SELECT * FROM users WHERE name = ''%s''", name);'
safe:
  - 'connection.prepareStatement("SELECT * FROM users WHERE id = ?");'
  - 'String sql = "SELECT * FROM " + table + " WHERE id = ?";'
links: https://docs.oracle.com/javase/tutorial/jdbc/basics/prepared.html
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Write `?` in the query, and pass the value separately:
   ```java
   var query = connection.prepareStatement("SELECT * FROM users WHERE id = ?");
   query.setLong(1, id);
   var result = query.executeQuery();
   ```
   `prepareStatement` alone doesn't help if the variable is still in the text.
2. In Spring: `jdbc.queryForList("SELECT * FROM users WHERE id = ?", id)`
3. In JPA, use a name: `WHERE u.name = :name`, and then `.setParameter("name", name)`

Don't put quotes around `?`. The database driver takes care of that.
