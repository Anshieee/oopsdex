---
title: Every website may use this Rust API from a browser
files: '*.rs'
match: '(CorsLayer|Cors)::(very_)?permissive\(\)'
unsafe:
  - '.layer(CorsLayer::permissive())'
  - '.wrap(Cors::permissive())'
safe:
  - '.layer(CorsLayer::new().allow_origin(origin))'
links: https://docs.rs/tower-http/latest/tower_http/cors/index.html
---

## Risk
Any website that a visitor opens can call this API from their browser and read
the answers. It is worst when cookies are allowed too, because the call is then
made in the visitor's name. actix-web's `permissive` and tower-http's
`very_permissive` do that.

## Fix
1. Allow only your own website:
   ```rust
   let origin = "https://example.com".parse::<HeaderValue>()?;
   CorsLayer::new().allow_origin(origin)
   ```
2. If the API is public and has no login, it is fine. Say so with a comment:
   `// oopsdex:ignore public API`
