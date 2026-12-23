# The port is already used by another program

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An earlier run of the shop that is still open.
node server.js >/dev/null 2>&1 &
echo $! >"$APP/../earlier.pid"
page / --retry 10 --retry-connrefused
````

## 2. Run the app
````sh
# Stop after 5 seconds. A shop that is still open then has started well.
timeout 5 npm start || [ $? -eq 124 ]
````

It fails with the real error:
````text
> app@1.0.0 start
> node server.js
file:///app/server.js:7
  if (error) throw error;
             ^
Error: listen EADDRINUSE: address already in use 0.0.0.0:17502
    at Server.setupListenHandle [as _listen2] (node:net:1941:16)
    at listenInCluster (node:net:1998:12)
    at Server.listen (node:net:2103:7)
    at Function.listen (/app/node_modules/express/lib/application.js:605:24)
    at file:///app/server.js:6:5
    at ModuleJob.run (node:internal/modules/esm/module_job:343:25)
    at async onImport.tracePromise.__proto__ (node:internal/modules/esm/loader:681:26)
    at async asyncRunEntryPointWithESMLoader (node:internal/modules/run_main:117:5) {
  code: 'EADDRINUSE',
  errno: -98,
  syscall: 'listen',
  address: '0.0.0.0',
  port: 17502
}
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ The port is already used by another program
   EADDRINUSE: address already in use 0.0.0.0:17502
````

## 4. Apply the fix
````sh
lsof -i ":$PORT"
kill "$(lsof -t -i ":$PORT")"
rm "$APP/../earlier.pid"
````

## 5. Run it again
The error is gone:
````text
> app@1.0.0 start
> node server.js
The shop is open on port 17502
````
