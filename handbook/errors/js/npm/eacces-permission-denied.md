---
title: npm isn't allowed to write to a folder
match: 'npm (error|ERR!) (code|Error:) EACCES'
example:
  - 'npm error code EACCES'
  - 'npm error Error: EACCES: permission denied, mkdir ''/usr/local/lib/node_modules/typescript'''
links: https://docs.npmjs.com/resolving-eacces-permissions-errors-when-installing-packages-globally
---

## Cause
The folder in the error belongs to another user, usually to the administrator. With
`npm install -g`, it is often the system's own folder. In a project, an earlier
`sudo npm install` made files that you can't change now.

## Fix
1. Often you don't need `-g`. Run the tool once with `npx <package>`, or install it in
   the project: `npm install --save-dev <package>`
2. For `-g`, use a folder of your own:
   ```sh
   npm config set prefix ~/.npm-global
   export PATH="$HOME/.npm-global/bin:$PATH"
   ```
   Put the second line in `~/.zshrc` or `~/.bashrc` too. Installing Node.js with a
   version manager like nvm also solves it.
3. If the folder is in your project, take it back:
   `sudo chown -R "$(id -un)" node_modules package-lock.json`

Don't use `sudo npm install`. The scripts of all packages would run as administrator,
and it makes more files that you can't change.
