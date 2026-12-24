---
title: PostgreSQL can't find a table
match: '(^|: +)relation "[^"]+" does not exist'
example:
  - 'ERROR:  relation "orders" does not exist'
  - 'ERROR:  relation "orders" does not exist at character 15'
links:
  - https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS
  - https://www.postgresql.org/docs/current/ddl-schemas.html#DDL-SCHEMAS-PATH
---

## Cause
"Relation" is PostgreSQL's word for a table, a view or an index. In this database, there
is none with this name. It was never created, you are in another database, or the name has
capital letters.

## Fix
1. Look at which database you are in, and which tables it has. In `psql`:
   `\conninfo` and `\dt *.*`
2. If the table isn't there, run the migrations of your app on **this** database, for
   example `php artisan migrate` or `python manage.py migrate`.
3. If the list shows `Orders` with a capital letter, write the name in double quotes:
   `SELECT * FROM "Orders";`
   Without them, PostgreSQL reads `Orders` as `orders`. For new tables, use only small
   letters, and you never need the quotes.
4. If the table is in another schema than `public`, write the schema too:
   `SELECT * FROM shop.orders;`
