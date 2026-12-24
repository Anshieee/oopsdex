---
title: npm can't find this script in package.json
match: 'npm (error|ERR!) Missing script: "[^"]+"'
example:
  - 'npm error Missing script: "dev"'
  - 'npm ERR! Missing script: "dev"'
links: https://docs.npmjs.com/cli/commands/npm-run
---

## Cause
`npm run dev` looks for `dev` under `"scripts"` in `package.json`, and it isn't there.
Often you are in the wrong folder, or the project uses another name, like `start`.

## Fix
1. See which scripts exist: `npm run`
2. If the list is empty or wrong, go to the folder of the app and try again:
   `cd my-app`
3. If the script has another name, use that one, for example `npm start`.
4. If the script is really missing, add it to `package.json`. The command depends on
   your tool. For Vite it is:
   ```json
   "scripts": {
     "dev": "vite"
   }
   ```
5. In a project with several packages, name the one you want:
   `npm run dev --workspace=web`
