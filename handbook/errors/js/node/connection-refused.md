---
title: Node.js can't reach a server, because nothing answers there
match: 'connect ECONNREFUSED \S+:\d+'
example:
  - 'Error: connect ECONNREFUSED 127.0.0.1:5432'
  - 'Error: connect ECONNREFUSED ::1:3306'
links:
  - https://nodejs.org/api/errors.html#common-system-errors
  - https://docs.docker.com/compose/how-tos/networking/
---

## Cause
Your app wants to talk to this address, but no program listens there. The number at the
end is the port. It says which one: 5432 is PostgreSQL, 3306 is MySQL, 6379 is Redis and
27017 is MongoDB. The program isn't running, or your settings have the wrong address.

## Fix
1. Start the program. With Docker Compose: `docker compose up -d`
2. Compare the address in the error with your settings, often in `.env`. If your app shows
   `127.0.0.1` and you wrote another server, it doesn't read your settings. (`localhost`
   is the same as `127.0.0.1`.)
3. If your app runs in Docker, use the name of the service in your compose file, like
   `db`, and not `127.0.0.1`. In a container, `127.0.0.1` is the container itself.
4. If the address is `::1`, Node.js used IPv6 for `localhost`, and the program may only
   listen on IPv4. Write `127.0.0.1` in your settings.
5. If it only fails right after the start, the other program needs more time. Wait and
   try again in your code, or use `depends_on` with a health check in Docker Compose.
