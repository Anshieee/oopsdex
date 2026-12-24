---
title: A Blade page prints a variable without escaping it (XSS)
files: '*.blade.php'
match: '\{!!\s*(\$|request\(|old\()'
except: '->(links|render|toHtml)\('
unsafe:
  - '<p>{!! $comment->body !!}</p>'
  - '{!! request(''q'') !!}'
safe:
  - '<p>{{ $comment->body }}</p>'
  - '{!! $posts->links() !!}'
links: https://laravel.com/docs/blade#displaying-unescaped-data
---

## Risk
If a visitor can write the text, they can add a `<script>` that runs in other
people's browsers. It could act in their name or steal what they see. This is
called cross-site scripting (XSS).

## Fix
1. Use `{{ $text }}`. Blade then shows the text and never runs it.
2. If the text must contain HTML, for example from an editor, clean it with an
   HTML purifier package before you save or print it.
