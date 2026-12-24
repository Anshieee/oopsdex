---
title: A React component prints HTML without escaping it (XSS)
files:
  - '*.jsx'
  - '*.tsx'
  - '*.js'
  - '*.ts'
match: 'dangerouslySetInnerHTML=\{\{\s*__html:\s*[^''"\s]'
except: '(?i)(sanitize|purify)'
unsafe:
  - '<div dangerouslySetInnerHTML={{ __html: comment.body }} />'
  - '<div dangerouslySetInnerHTML={{__html: `<b>${name}</b>`}} />'
safe:
  - '<div>{comment.body}</div>'
  - '<div dangerouslySetInnerHTML={{ __html: DOMPurify.sanitize(comment.body) }} />'
links: https://react.dev/reference/react-dom/components/common#dangerously-setting-the-inner-html
---

## Risk
If a visitor can write the text, they can add code that runs in other people's
browsers. This is called cross-site scripting (XSS).

## Fix
1. Print it as text: `<div>{comment.body}</div>`. React escapes it for you.
2. If it must be HTML, clean it first, for example with DOMPurify:
   `__html: DOMPurify.sanitize(comment.body)`
   DOMPurify needs a browser. If React also renders on the server, use the
   `isomorphic-dompurify` package.
