---
title: Node.js ran out of memory
match: 'JavaScript heap out of memory'
example: 'FATAL ERROR: Reached heap limit Allocation failed - JavaScript heap out of memory'
links: https://nodejs.org/api/cli.html
---

## Cause
Node.js reached its memory limit. In a build, the project is often just big. In
a running app, it more likely keeps data it no longer needs (a memory leak).

## Fix
1. For a build, allow more memory (the number is in MB):
   - macOS and Linux: `NODE_OPTIONS=--max-old-space-size=4096 npm run build`
   - PowerShell: `$env:NODE_OPTIONS="--max-old-space-size=4096"`, then
     `npm run build`
2. Use a number below the memory the machine or container really has.
   Otherwise the system stops the process instead.
3. For a running app, raising the limit only delays the crash. Start it with
   `node --inspect app.js` and compare heap snapshots in Chrome DevTools.
