---
title: Docker isn't running, or you may not use it
match:
  - 'Cannot connect to the Docker daemon at '
  - 'failed to connect to the docker API at '
example:
  - 'Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?'
  - 'failed to connect to the docker API at unix:///var/run/docker.sock; check if the path is correct and if the daemon is running'
---

## Cause
The `docker` command only talks to a background service, the Docker daemon, and
it can't reach it.

## Fix
1. Start it:
   - Windows and macOS: open Docker Desktop and wait until it says it's running.
   - Linux: `sudo systemctl start docker`
2. If it is running, check that the command looks in the right place:
   `docker context ls`. The `DOCKER_HOST` variable overrides it.
3. Inside a container or CI job there is usually no daemon. Your CI service's
   docs explain how to turn Docker on.
