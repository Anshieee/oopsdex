---
title: Django can't find a database table
match: 'django\.db\.utils\.OperationalError: no such table: '
example: 'django.db.utils.OperationalError: no such table: shop_order'
links:
  - https://docs.djangoproject.com/en/stable/topics/migrations/
  - https://docs.djangoproject.com/en/stable/ref/django-admin/#migrate
---

## Cause
The model exists in the code, but its table isn't in this database. Usually the
migration wasn't made or hasn't run. The name says which app it is: `shop_order`
is the model `Order` in the app `shop`.

## Fix
1. Make the migration, then run it. You need both commands:
   ```sh
   python manage.py makemigrations
   python manage.py migrate
   ```
2. If it says "No changes detected", the app may have no `migrations` folder.
   Name the app, and Django creates it: `python manage.py makemigrations shop`
3. If these commands fail with the same error, some code reads the database while
   Django starts, for example at the top of `views.py`. Move that query into the
   function that needs it.
4. Check that Django opens the right file. With only `'db.sqlite3'` as `NAME`, it
   creates an empty database in the folder where you start it. In `settings.py`:
   ```python
   'NAME': BASE_DIR / 'db.sqlite3',
   ```
5. If `python manage.py showmigrations shop` marks everything with `[X]`, the table
   was deleted later. Only if all tables of this app are gone, create them again:
   ```sh
   python manage.py migrate --fake shop zero
   python manage.py migrate shop
   ```
