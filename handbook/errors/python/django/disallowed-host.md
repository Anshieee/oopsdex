---
title: Django doesn't accept this host name
match: 'Invalid HTTP_HOST header: '
example: 'django.core.exceptions.DisallowedHost: Invalid HTTP_HOST header: ''www.example.com''. You may need to add ''www.example.com'' to ALLOWED_HOSTS.'
links: https://docs.djangoproject.com/en/stable/ref/settings/#allowed-hosts
---

## Cause
Somebody opened the app with a name or IP address that isn't in `ALLOWED_HOSTS`.
Django refuses it, because an attacker can send a false name, and it could end up in
links, for example in an email to reset a password.

## Fix
1. If the name in the error is yours, add it in `settings.py`, without `https://`:
   ```python
   ALLOWED_HOSTS = ['www.example.com']
   ```
   `'.example.com'` allows this domain and all its subdomains. Then restart the app.
2. If the error shows an internal name behind nginx, let nginx send the real one:
   `proxy_set_header Host $host;`
3. If you don't know the name, you don't need to do anything. Programs that search
   the internet for weak servers cause this too, and Django stopped them.

Don't use `ALLOWED_HOSTS = ['*']` on a public server. It switches this check off.
