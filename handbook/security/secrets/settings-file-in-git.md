---
title: Git doesn't ignore a settings file with secrets
files:
  - '.env'
  - '.env.local'
  - '.env.production'
  - '.env.prod'
  - '.env.staging'
  - '.env.development'
match: '^(?:export\s+)?\w*(?:PASSWORD|SECRET|TOKEN|APP_KEY|API_KEY|ACCESS_KEY|PRIVATE_KEY)\w*\s*=\s*(["'']?[^\s"''$<{#][^\s]{3,})'
except: '(?i)=["'']?(?:null|true|false|none|password|secret|root|postgres|change_?me|your)|x{4}'
unsafe:
  - 'DB_PASSWORD=Winter2024'
  - 'APP_KEY=base64:9x2mP7qW8e5r1t4y6u0iZk4mQ9vR2xT7pL1nB6wY8sD='
  - 'export GITHUB_TOKEN="abcd1234efgh"'
safe:
  - 'DB_PASSWORD='
  - 'DB_PASSWORD=secret'
  - 'REDIS_PASSWORD=null'
  - 'STRIPE_SECRET=${STRIPE_SECRET_LIVE}'
links: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository
---

## Risk
With the next commit, the file goes to everybody who can see the repository, or it is
already there. Then they have all passwords and keys of your app.

## Fix
1. Let Git ignore the file. Add this line to `.gitignore`: `.env`
2. If the file is already in Git, that line alone does nothing. This takes it out and
   keeps your copy: `git rm --cached .env`
3. Was it ever pushed? `git log --all --oneline -- .env` shows it. Then change every
   password and key in it, because old commits still have them.
4. For your team, add a file `.env.example` with the names and empty values.
