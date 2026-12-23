# npm packages need different versions of the same package

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# react-dom 18 needs react 18, but the project has react 19.
npm pkg set dependencies.react=^19.0.0 dependencies.react-dom=^18.0.0
````

## 2. Run the app
````sh
npm install
````

It fails with the real error:
````text
npm error code ERESOLVE
npm error ERESOLVE unable to resolve dependency tree
npm error
npm error While resolving: app@1.0.0
npm error Found: react@19.3.1
npm error node_modules/react
npm error   react@"^19.0.0" from the root project
npm error
npm error Could not resolve dependency:
npm error peer react@"^18.3.1" from react-dom@18.3.1
npm error node_modules/react-dom
npm error   react-dom@"^18.0.0" from the root project
npm error
npm error Fix the upstream dependency conflict, or retry
npm error this command with --force or --legacy-peer-deps
npm error to accept an incorrect (and potentially broken) dependency resolution.
npm error
npm error
npm error For a full report see:
npm error ~/.npm/_logs/2026-12-23T13_50_04_532Z-eresolve-report.txt
npm error A complete log of this run can be found in: ~/.npm/_logs/2026-12-23T13_50_04_532Z-debug-0.log
````

## 3. What Oopsdex says
````text
❌ npm packages need different versions of the same package
   npm error code ERESOLVE
````

## 4. Apply the fix
````sh
npm install react@19 react-dom@19
````

## 5. Run it again
The error is gone:
````text
up to date, audited 147 packages in 415ms
43 packages are looking for funding
  run `npm fund` for details
found 0 vulnerabilities
````
