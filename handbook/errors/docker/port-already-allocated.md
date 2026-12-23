---
title: Another container already uses this port
match: 'Bind for \S+ failed: port is already allocated'
example: 'Error response from daemon: Bind for 0.0.0.0:3306 failed: port is already allocated'
links: https://docs.docker.com/engine/network/port-publishing/
---

## Cause
Only one container can use a port of your computer at a time. Another container
already has this one. Often it's an old one that still runs, or another project
with the same database.

## Fix
1. Find the container that has the port, with the number from the message:
   `docker ps --filter publish=3306`
2. If you don't need it now, stop it: `docker stop <name>`. For a Compose project,
   run `docker compose down` in its folder. Don't add `-v`, because that also
   deletes the volumes, and your database with them.
3. If you need both, use another port on your computer. Change only the first number:
   `docker run -p 3307:3306 mysql`, or in `compose.yaml`:
   ```yaml
   ports:
     - "3307:3306"
   ```
   From your computer, connect to 3307. Other containers still use 3306.

Then start your container again.
