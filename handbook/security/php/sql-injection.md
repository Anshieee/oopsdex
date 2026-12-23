---
title: A variable is put directly into an SQL query
files: '*.php'
match:
  - 'DB::(raw|select|selectOne|statement|unprepared|insert|update|delete)\(\s*"[^"]*\$'
  - 'DB::(raw|select|selectOne|statement|unprepared|insert|update|delete)\(\s*[''"][^''"]*[''"]\s*\.\s*\$'
  - '(where|orWhere|select|orderBy|having|groupBy)Raw\(\s*"[^"]*\$'
  - '(where|orWhere|select|orderBy|having|groupBy)Raw\(\s*[''"][^''"]*[''"]\s*\.\s*\$'
  - '"\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*\$\w'
  - '["'']\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*["'']\s*\.\s*\$'
unsafe:
  - '$users = DB::select("select * from users where name = ''$name''");'
  - '$users = DB::select(''select * from users where id = '' . $id);'
  - '$query->whereRaw("price > $price")->get();'
  - '$query->orderByRaw(''created_at '' . $direction);'
  - '$sql = "SELECT * FROM users WHERE name = ''$name''";'
  - '$sql = ''DELETE FROM users WHERE id = '' . $_GET[''id''];'
safe:
  - '$users = DB::select(''select * from users where name = ?'', [$name]);'
  - '$query->whereRaw(''price > ?'', [$price])->get();'
  - '$query->where(''name'', $name)->get();'
  - '$statement = $pdo->prepare(''SELECT * FROM users WHERE name = ?'');'
links:
  - https://laravel.com/docs/queries
  - https://www.php.net/manual/en/pdo.prepared-statements.php
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. In Laravel, let the query builder add the value: `->where('name', $name)`
2. In raw SQL, write `?` and pass the value separately:
   - Laravel: `->whereRaw('price > ?', [$price])`
   - PDO: `$pdo->prepare('... WHERE name = ?')->execute([$name])`
3. Column names and `asc`/`desc` can't be passed that way. Only accept names
   from a fixed list: `in_array($column, ['name', 'price'], true)`
