---
title: Every website may use this API in the visitor's name
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match:
  - '\borigin\s*:\s*true\b.*\bcredentials\s*:\s*true\b'
  - '\bcredentials\s*:\s*true\b.*\borigin\s*:\s*true\b'
unsafe:
  - 'app.use(cors({ origin: true, credentials: true }));'
  - 'app.use(cors({ credentials: true, origin: true }));'
safe:
  - 'app.use(cors({ origin: "https://shop.example.com", credentials: true }));'
  - 'app.use(cors());'
links: https://expressjs.com/en/resources/middleware/cors.html
---

## Risk
`origin: true` allows every website that asks, and `credentials: true` allows cookies.
So any page that a visitor opens can call this API with their login, read their data
and change it.

## Fix
1. Allow only your own website:
   `app.use(cors({ origin: "https://shop.example.com", credentials: true }))`
2. For several websites, write a list: `origin: ["https://a.com", "https://b.com"]`
3. If the API is public and has no login, remove `credentials: true`.
