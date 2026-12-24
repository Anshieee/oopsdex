---
title: A password is written into a Docker image
files:
  - 'Dockerfile'
  - 'Dockerfile.*'
  - '*.dockerfile'
match: '^\s*(?:ENV|ARG)\s+\w*(?:PASSWORD|SECRET|TOKEN|API_KEY|ACCESS_KEY|PRIVATE_KEY)\w*[\s=]+(["'']?[^\s"''$<{][^\s]{2,})'
except: '(?i)[\s=]["'']?(?:null|none|dummy|placeholder|build|fake|secret|password|x{4}|change_?me)'
unsafe:
  - 'ENV DB_PASSWORD=Winter2024'
  - 'ARG NPM_TOKEN="abcd1234"'
safe:
  - 'ARG NPM_TOKEN'
  - 'ENV SECRET_KEY=dummy-only-for-the-build'
  - 'RUN --mount=type=secret,id=npm_token npm ci'
links: https://docs.docker.com/build/building/secrets/
---

## Risk
Everybody who can download the image can read the value: `docker history` shows it. Also
`ARG` stays visible there.

## Fix
1. Change the password, because old images still have it.
2. If the app needs it while it runs, pass it at the start and not in the image:
   `docker run --env-file .env my-app`
3. If only the build needs it, use a build secret. It is never saved in the image:
   `docker build --secret id=npm_token,env=NPM_TOKEN .`
