---
title: The port is already used by another program
match: 'EADDRINUSE: address already in use'
example: 'Error: listen EADDRINUSE: address already in use :::3000'
---

## Cause
Only one program can listen on a port. Often it is an earlier run of the same
app that is still open. The number at the end of the error is the port.

## Fix
1. Find the program (here for port 3000):
   - macOS and Linux: `lsof -i :3000`
   - Windows: `netstat -ano | findstr :3000`
2. Stop it, using the process ID (PID) from step 1:
   - macOS and Linux: `kill PID`
   - Windows: `taskkill /PID PID /F`
3. Or use another port. Many apps read it from `PORT`: `PORT=3001 npm start`

Express 5 gives this error to the function in `app.listen` instead of stopping. The
app then seems to start, but closes at once. Show the error:
`app.listen(port, (error) => { if (error) throw error; })`
