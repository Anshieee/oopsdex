# A file uses import, but Node.js doesn't read it as a module

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# New versions of "npm init" write this. The shop uses import.
npm pkg set type=commonjs
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
The web server didn't start:
(node:7811) Warning: Failed to load the ES module: /app/server.js. Make sure to set "type": "module" in the nearest package.json file or use the .mjs extension.
(Use `node --trace-warnings ...` to show where the warning was created)
/app/server.js:1
import express from 'express';
^^^^^^
SyntaxError: Cannot use import statement outside a module
    at wrapSafe (node:internal/modules/cjs/loader:1713:18)
    at Module._compile (node:internal/modules/cjs/loader:1755:20)
    at Object..js (node:internal/modules/cjs/loader:1913:10)
    at Module.load (node:internal/modules/cjs/loader:1505:32)
    at Function._load (node:internal/modules/cjs/loader:1309:12)
    at wrapModuleLoad (node:internal/modules/cjs/loader:254:19)
    at Function.executeUserEntryPoint [as runMain] (node:internal/modules/run_main:171:5)
    at node:internal/main/run_main_module:36:49
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ A file uses import, but Node.js doesn't read it as a module
   Cannot use import statement outside a module
````

## 4. Apply the fix
````sh
npm pkg set type=module
````

## 5. Run it again
The error is gone:
````text
Welcome
````
