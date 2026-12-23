---
title: Docker Hub's download limit is reached
match: 'toomanyrequests: You have reached your (unauthenticated )?pull rate limit'
example:
  - 'toomanyrequests: You have reached your pull rate limit. You may increase the limit by authenticating and upgrading'
  - 'toomanyrequests: You have reached your unauthenticated pull rate limit.'
links: https://docs.docker.com/docker-hub/usage/pulls/
---

## Cause
Docker Hub limits how many images you can pull in 6 hours. Without a login, the
limit counts for your whole IP address, so in an office or a CI service you
share it with others.

## Fix
1. Log in, even with a free account, which gets its own higher limit:
   `docker login`
2. In CI, log in before the first pull, with an access token stored as a
   secret.
3. If you pull the same images often, keep a copy in your own registry or use a
   Docker Hub mirror.
4. Or wait. The limit applies to a 6-hour period.
