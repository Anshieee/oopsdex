# npm isn't allowed to write to a folder

Tested on 2026-12-23 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write price-tag/package.json <<'E'
{ "name": "price-tag", "version": "1.0.0", "bin": "price-tag.js" }
E
write price-tag/price-tag.js <<'E'
#!/usr/bin/env node
console.log('Shoes: 50');
E
# A folder that this user can't write to, like /usr/local/lib.
mkdir system
chmod a-w system
npm config set prefix "$PWD/system"
````

## 2. Run the app
````sh
npm install -g ./price-tag
````

It fails with the real error:
````text
npm error code EACCES
npm error syscall mkdir
npm error path /app/system/lib
npm error errno -13
npm error Error: EACCES: permission denied, mkdir '/app/system/lib'
npm error     at async mkdir (node:internal/fs/promises:1719:10)
npm error     at async Arborist.reify (/opt/hostedtoolcache/node/26.15.0/x64/lib/node_modules/npm/node_modules/@npmcli/arborist/lib/arborist/reify.js:113:7)
npm error     at async Install.exec (/opt/hostedtoolcache/node/26.15.0/x64/lib/node_modules/npm/lib/commands/install.js:158:5)
npm error     at async Npm.exec (/opt/hostedtoolcache/node/26.15.0/x64/lib/node_modules/npm/lib/npm.js:193:9)
npm error     at async module.exports (/opt/hostedtoolcache/node/26.15.0/x64/lib/node_modules/npm/lib/cli/entry.js:67:5) {
npm error   errno: -13,
npm error   code: 'EACCES',
npm error   syscall: 'mkdir',
npm error   path: '/app/system/lib'
npm error }
npm error
npm error The operation was rejected by your operating system.
npm error It is likely you do not have the permissions to access this file as the current user
npm error
npm error If you believe this might be a permissions issue, please double-check the permissions of the file and its containing directories, or try running the command again as root/Administrator.
npm error A complete log of this run can be found in: ~/.npm/_logs/2026-12-23T19_32_20_559Z-debug-0.log
````

## 3. What Oopsdex says
````text
❌ npm isn't allowed to write to a folder
   npm error code EACCES
````

## 4. Apply the fix
````sh
# Usually ~/.npm-global
npm config set prefix "$PWD/.npm-global"
````

## 5. Run it again
The error is gone:
````text
added 1 package in 196ms
````
