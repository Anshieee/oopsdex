---
title: A Vue page prints a variable as HTML without escaping it (XSS)
files: '*.vue'
match: 'v-html=["'']\s*[^"''\s]'
except:
  - '(?i)(sanitize|purify)'
  - 'v-html="\$?t\(''[^'']*''\)"'
unsafe:
  - '<div v-html="post.body"></div>'
  - '<div v-html="`<b>${name}</b>`"></div>'
  - '<span v-html="format(comment)" />'
safe:
  - '<div>{{ post.body }}</div>'
  - '<div v-html="DOMPurify.sanitize(post.body)"></div>'
  - '<p v-html="$t(''terms.text'')"></p>'
  - '<p v-html="''Fixed <b>text</b>''"></p>'
links:
  - https://vuejs.org/guide/best-practices/security.html#html-injection
  - https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html
---

## Risk
If a visitor can write the text, they can add code that runs in other people's
browsers. This is called cross-site scripting (XSS).

## Fix
1. Print it as text: `<div>{{ post.body }}</div>`. Vue escapes it for you.
2. If it must be HTML, clean it right before you print it, for example with DOMPurify:
   ```vue
   <script setup>
   import DOMPurify from "dompurify";
   defineProps(["post"]);
   </script>

   <template>
     <div v-html="DOMPurify.sanitize(post.body)"></div>
   </template>
   ```
   DOMPurify needs a browser. If Vue also renders on the server, like in Nuxt, use the
   `isomorphic-dompurify` package.
