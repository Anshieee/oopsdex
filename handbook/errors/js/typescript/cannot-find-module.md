---
title: TypeScript cannot resolve an imported module
match: 'error TS2307: Cannot find module'
example: 'error TS2307: Cannot find module ''./shop'' or its corresponding type declarations.'
links: https://www.typescriptlang.org/docs/handbook/modules/reference.html
---

## Cause

TypeScript could not find a source file or type declaration for the import under
the project's module resolution settings.

## Fix

1. For a relative import, check the path from the importing file and match the
   filename's casing. For example, change `./shop` to `./store/shop` when the
   file lives inside `store/`. Follow your runtime's extension rules.
2. For a package import, check that the dependency is installed in the workspace
   that imports it. If it has no declarations and publishes separate types,
   install its matching `@types` package.
3. Run `npx tsc --noEmit --traceResolution` to see where TypeScript looked.
   Check that your alias mappings and module resolver agree with your runtime.
