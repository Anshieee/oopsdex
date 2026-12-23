---
title: A Django view accepts forms sent from other websites
files: '*.py'
match: '^\s*@(method_decorator\(\s*)?csrf_exempt\b'
unsafe:
  - '@csrf_exempt'
  - '@method_decorator(csrf_exempt, name="dispatch")'
safe:
  - '@csrf_protect'
  - 'from django.views.decorators.csrf import csrf_exempt'
links: https://docs.djangoproject.com/en/stable/howto/csrf/
---

## Risk
Another website can make a logged-in visitor's browser send a request to this
view, for example to change their email address, without them noticing.

## Fix
1. Remove `@csrf_exempt` and put `{% csrf_token %}` inside the form.
2. If JavaScript sends the request, send the token in the `X-CSRFToken` header.
3. If another server calls the view (a webhook), keep it, but check the
   signature that the sender adds to each request.
