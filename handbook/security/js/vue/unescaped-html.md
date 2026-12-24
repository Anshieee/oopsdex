---
title: A Vue page prints a variable as HTML without escaping it (XSS)
files: '*.vue'
match: 'v-html\s*=\s*"\s*[^''"\s]'
except:
  - '(?i)(sanitize|purify)'
  - 'v-html\s*=\s*"\s*\$?t\(\s*''[^'']*''\s*\)\s*"'
unsafe:
  - '<div v-html="post.body"></div>'
  - '<div v-html="`<b>${name}</b>`"></div>'
safe:
  - '<div>{{ post.body }}</div>'
  - '<div v-html="DOMPurify.sanitize(post.body)"></div>'
  - '<p v-html="$t(''terms.text'')"></p>'
links: https://vuejs.org/guide/best-practices/security.html#html-injection
---

## Risk
If a visitor can write the text, they can add code that runs in other people's
browsers. This is called cross-site scripting (XSS).

## Fix
1. Print it as text: `<div>{{ post.body }}</div>`. Vue escapes it for you.
2. If it must be HTML, clean it first, for example with DOMPurify:
   `<div v-html="DOMPurify.sanitize(post.body)"></div>`
   DOMPurify needs a browser. If Vue also renders on the server, use the
   `isomorphic-dompurify` package.
