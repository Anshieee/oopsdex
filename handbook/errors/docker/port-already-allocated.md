---
title: Another container or program already uses this port
match:
  - 'port is already allocated'
  - 'failed to bind host port \S+ address already in use'
example:
  - 'Bind for 0.0.0.0:3306 failed: port is already allocated'
  - 'failed to bind host port 0.0.0.0:3306/tcp: address already in use'
links:
  - https://docs.docker.com/engine/network/port-publishing/
  - https://docs.docker.com/compose/how-tos/networking/
---

## Cause
In `-p 3306:3306`, the first number is a port of your computer. Only one container or
program can use it at a time, and another one already does. Often it is a container of
another project that still runs.

## Fix
1. See which container has the port: `docker ps --filter publish=3306`
2. If you don't need it, stop it: `docker stop <name>`. If Docker Compose started it, run
   `docker compose down` in the folder of that project. Don't add `-v`, because that also
   deletes the data in the volumes.
3. If you need both, change only the first number: `-p 3307:3306`, or `"3307:3306"` under
   `ports:` in the Compose file. On your computer, the address is now `localhost:3307`.
   Other containers still use `3306`.
4. If step 1 shows nothing, a normal program has the port, like a MySQL that is installed
   on your computer. Stop it, or use step 3. This shows which one it is:
   - Linux: `sudo ss -ltnp 'sport = :3306'`
   - macOS: `sudo lsof -nP -iTCP:3306 -sTCP:LISTEN`
   - Windows: `netstat -ano | findstr :3306`. The last number is the process ID.

If `docker run` now says that the container name is already in use, the failed try left a
container behind. Remove it with `docker rm <name>` and start again.
