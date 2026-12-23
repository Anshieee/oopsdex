---
title: An old build tool doesn't work with this Node.js version
match: 'digital envelope routines::unsupported'
example: 'Error: error:0308010C:digital envelope routines::unsupported'
---

## Cause
Node.js 17 and newer use OpenSSL 3, which turned off old algorithms like MD4.
Old versions of webpack, and tools built on it like `react-scripts` 4, still
use MD4.

## Fix
1. Update the build tool: webpack 5, or `react-scripts` 5.
2. If you can't update now, turn the old algorithms back on for the build:
   - macOS and Linux:
     `NODE_OPTIONS=--openssl-legacy-provider npm run build`
   - PowerShell: `$env:NODE_OPTIONS="--openssl-legacy-provider"`, then
     `npm run build`

The second way is only a stopgap, because those algorithms are no longer safe.
