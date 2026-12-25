---
title: Tauri app doesn't limit which scripts can run
files: 'tauri.conf.json'
match: '"csp"\s*:\s*null\b'
unsafe:
  - '"csp": null'
  - '"csp": null,'
safe:
  - '"csp": "default-src ''self''"'
  - '"csp": "default-src ''self''; script-src ''self''"'
links: https://v2.tauri.app/security/csp/
---

## Risk
Without a content security policy, scripts from an injected link or a broken
dependency can run with the full rights of the app. A Tauri app can read files
and run commands on the computer.

## Fix
1. Set a content security policy in `tauri.conf.json`:
   ```json
   "csp": "default-src 'self'"
   ```
2. If the app needs more, add only these sources. This also lets the page talk to Rust,
   and show files as pictures:
   ```json
   "csp": {
     "default-src": "'self'",
     "connect-src": "ipc: http://ipc.localhost",
     "img-src": "'self' asset: http://asset.localhost"
   }
   ```
