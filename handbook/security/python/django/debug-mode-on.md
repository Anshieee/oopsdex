---
title: Django's debug mode is switched on in the code
files:
  - 'settings.py'
  - 'settings/base.py'
  - 'settings/prod.py'
  - 'settings/production.py'
match: '^DEBUG\s*=\s*True\b'
unsafe: 'DEBUG = True'
safe:
  - 'DEBUG = os.environ.get("DJANGO_DEBUG") == "1"'
  - 'DEBUG = False'
links: https://docs.djangoproject.com/en/stable/ref/settings/#debug
---

## Risk
When something fails, visitors see a page with your code, settings and the
values of variables. New Django projects start like this, so it is easy to put
online by mistake.

## Fix
1. Make "off" the default, and switch it on only on your own computer:
   `DEBUG = os.environ.get("DJANGO_DEBUG") == "1"`
   Add `import os` at the top of the file if it isn't there.
2. Set `ALLOWED_HOSTS` too. Django needs it when debug mode is off.
3. Before going online, run `python manage.py check --deploy`. It lists other
   settings to change.
