---
title: Django can't find a URL with this name
match: 'NoReverseMatch(: | at )'
example:
  - 'django.urls.exceptions.NoReverseMatch: Reverse for ''product-detail'' not found. ''product-detail'' is not a valid view function or pattern name.'
  - 'django.urls.exceptions.NoReverseMatch: Reverse for ''product-detail'' with no arguments not found. 1 pattern(s) tried: [''shop/p/(?P<pk>[0-9]+)/\\Z'']'
  - 'NoReverseMatch at /products/'
  - 'django.urls.exceptions.NoReverseMatch: ''shop'' is not a registered namespace'
links: https://docs.djangoproject.com/en/stable/topics/http/urls/#reverse-resolution-of-urls
---

## Cause
`{% url %}`, `reverse()` or `redirect()` asks for a URL by its name, and no `path()` fits.
The name is different, or the URL needs a value that is missing.

## Fix
1. **"is not a valid view function or pattern name":** compare the name with `name=` in
   `urls.py`. If that file has `app_name = "shop"`, the app is part of the name:
   `{% url 'shop:product-detail' product.pk %}`
2. **"with no arguments not found":** the URL contains a value, like `<int:pk>`. Pass it:
   `reverse("shop:product-detail", kwargs={"pk": product.pk})`
3. **"with arguments" or "with keyword arguments":** the value is empty or has the wrong
   type. The message shows it. Often the variable has another name in the template, or
   the object isn't saved yet, so it has no `pk`.
4. **"is not a registered namespace":** add the `urls.py` of the app to the main one with
   `include("shop.urls")`, and check its `app_name`.
