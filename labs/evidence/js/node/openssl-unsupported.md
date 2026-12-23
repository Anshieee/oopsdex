# An old build tool doesn't work with this Node.js version

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An old project. The last version of webpack 4, 4.47, no longer has this problem.
npm install --save-dev webpack@4.46 webpack-cli@4
````

## 2. Run the app
````sh
npm run build
````

It fails with the real error:
````text
> app@1.0.0 build
> webpack --mode=production
node:internal/crypto/hash:101
  this[kHandle] = new _Hash(algorithm, xofLen, algorithmId, getHashCache());
                  ^
Error: error:0308010C:digital envelope routines::unsupported
    at new Hash (node:internal/crypto/hash:101:19)
    at Object.createHash (node:crypto:139:10)
    at module.exports (/app/node_modules/webpack/lib/util/createHash.js:135:53)
    at NormalModule._initBuildHash (/app/node_modules/webpack/lib/NormalModule.js:417:16)
    at handleParseError (/app/node_modules/webpack/lib/NormalModule.js:471:10)
    at /app/node_modules/webpack/lib/NormalModule.js:503:5
    at /app/node_modules/webpack/lib/NormalModule.js:358:12
… (4 more lines) …
    at /app/node_modules/enhanced-resolve/lib/CachedInputFileSystem.js:91:9
    at /app/node_modules/graceful-fs/graceful-fs.js:123:16
    at FSReqCallback.readFileAfterClose [as oncomplete] (node:internal/fs/read/context:68:3) {
  opensslErrorStack: [
    'error:03000086:digital envelope routines::initialization error',
    'error:0308010C:digital envelope routines::unsupported'
  ],
  library: 'digital envelope routines',
  reason: 'unsupported',
  code: 'ERR_OSSL_EVP_UNSUPPORTED'
}
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ An old build tool doesn't work with this Node.js version
   digital envelope routines::unsupported
````

## 4. Apply the fix
````sh
# The stopgap must work too.
NODE_OPTIONS=--openssl-legacy-provider npm run build
npm install --save-dev webpack@5 webpack-cli@latest
````

## 5. Run it again
The error is gone:
````text
> app@1.0.0 build
> webpack --mode=production
asset main.js 212 KiB [emitted] [minimized] (name: main) 1 related asset
orphan modules 648 KiB [orphan] 8 modules
runtime modules 390 bytes 1 module
./src/index.js + 8 modules 648 KiB [built] [code generated]
webpack 5.114.2 compiled successfully in 2061 ms
````
