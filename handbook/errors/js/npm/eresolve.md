---
title: npm packages need different versions of the same package
match: 'npm (ERR!|error) code ERESOLVE'
example:
  - 'npm error code ERESOLVE'
  - 'npm ERR! code ERESOLVE'
---

## Cause
A package says it only works with certain versions of another one (a "peer
dependency"), and you have a different version. For example, `react-dom@18`
needs `react@18`, but the project has `react@19`.

## Fix
1. Find the two packages in the output, after `Found:` and
   `Could not resolve dependency:`.
2. Install versions that belong together, for example:
   `npm install react@19 react-dom@19`
3. If a package doesn't support your version yet, look for a newer release:
   `npm view PACKAGE peerDependencies`
4. As a last resort: `npm install --legacy-peer-deps`. npm then ignores the
   conflict, so test the part of your app that uses the package.
