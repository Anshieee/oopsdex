---
title: Go prints a variable as HTML without escaping it (XSS)
files: '*.go'
match: 'template\.(HTML|JS|HTMLAttr|URL|CSS)\(\s*([a-zA-Z_]|"[^"]*"\s*\+)'
unsafe:
  - 'data.Body = template.HTML(comment.Body)'
  - 'return template.HTML("<b>" + name + "</b>")'
safe:
  - 'data.Body = comment.Body'
  - 'data.Icon = template.HTML("<b>New</b>")'
links: https://pkg.go.dev/html/template
---

## Risk
`template.HTML` tells Go that the text is already safe. If a visitor can write
it, they can add a `<script>` that runs in other people's browsers. This is
called cross-site scripting (XSS).

## Fix
1. Pass the normal string. `html/template` then escapes it for you.
2. If the text must contain HTML, clean it first, for example with the
   `bluemonday` package.
