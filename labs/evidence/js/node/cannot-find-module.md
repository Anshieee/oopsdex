# Node.js can't find a package or file

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The code imports Express, but it isn't in package.json.
npm uninstall express
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
The web server didn't start:
node:internal/modules/package_json_reader:314
  throw new ERR_MODULE_NOT_FOUND(packageName, fileURLToPath(base), null);
        ^
Error [ERR_MODULE_NOT_FOUND]: Cannot find package 'express' imported from /app/server.js
    at Object.getPackageJSONURL (node:internal/modules/package_json_reader:314:9)
    at packageResolve (node:internal/modules/esm/resolve:772:81)
    at moduleResolve (node:internal/modules/esm/resolve:859:18)
    at defaultResolve (node:internal/modules/esm/resolve:989:11)
    at #cachedDefaultResolve (node:internal/modules/esm/loader:747:20)
    at ModuleLoader.resolve (node:internal/modules/esm/loader:724:38)
    at ModuleLoader.getModuleJobForImport (node:internal/modules/esm/loader:320:38)
    at ModuleJob._link (node:internal/modules/esm/module_job:182:49) {
  code: 'ERR_MODULE_NOT_FOUND'
}
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ Node.js can't find a package or file
   ERR_MODULE_NOT_FOUND(packageName, fileURLToPath(base), null);
````

## 4. Apply the fix
````sh
npm install express
````

## 5. Run it again
The error is gone:
````text
Welcome
````
