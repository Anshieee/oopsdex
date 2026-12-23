---
title: npm ci needs a package-lock.json
match: 'can only install with an existing package-lock\.json'
example: 'npm error The `npm ci` command can only install with an existing package-lock.json or'
---

## Cause
`npm ci` installs exactly what the lock file says, and there is no lock file
here. It isn't in Git, wasn't copied into the Docker image, or the project uses
Yarn or pnpm instead of npm.

## Fix
1. Create the file with `npm install`, then commit `package-lock.json`.
2. Check that `.gitignore` and `.dockerignore` don't list it.
3. In a Dockerfile, copy it before installing:
   `COPY package.json package-lock.json ./`
4. If the project has a `yarn.lock` or `pnpm-lock.yaml`, install with that
   tool instead.
