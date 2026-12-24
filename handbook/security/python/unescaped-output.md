---
title: A Python page prints a variable without escaping it (XSS)
files:
  - '*.py'
  - '*.html'
match:
  - 'mark_safe\(\s*([fF][''"]|[a-zA-Z_][\w.\[\]]*\s*[,)+%]|[''"][^''"]*[''"]\s*(%|\+|\.format))'
  - '\{\{[^}]*\|\s*safe\b'
unsafe:
  - 'return mark_safe(comment.body)'
  - 'return mark_safe(f"<b>{name}</b>")'
  - '<p>{{ comment.body|safe }}</p>'
safe:
  - 'return format_html("<b>{}</b>", name)'
  - 'return mark_safe("<b>New</b>")'
  - '<p>{{ comment.body }}</p>'
links: https://docs.djangoproject.com/en/stable/ref/utils/#django.utils.html.format_html
---

## Risk
If a visitor can write the text, they can add a `<script>` that runs in other
people's browsers. This is called cross-site scripting (XSS).

## Fix
1. In a template, remove `|safe`. The page then shows the text and never runs it.
2. To build HTML in Python, use `format_html`, which escapes the values:
   `format_html("<b>{}</b>", name)`
3. If the text must contain HTML, clean it with a library like `nh3` first.
