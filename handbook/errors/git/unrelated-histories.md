---
title: Git won't join two projects that started separately
match: 'refusing to merge unrelated histories'
example: 'fatal: refusing to merge unrelated histories'
links: https://git-scm.com/docs/git-merge
---

## Cause
Your project and the one on the server have no commit in common, so Git thinks they
are different projects. Often the repository on GitHub was created with a README,
and you ran `git init` on your computer too. Or the `.git` folder was deleted.

## Fix
1. Check that it's the right repository: `git remote -v`. If the address is wrong,
   change it: `git remote set-url origin <address>`
2. If both belong together, for example your code and a new repository with only a
   README, join them once. Use the name of your branch instead of `main`:
   `git pull --no-rebase --allow-unrelated-histories origin main`
3. If both have the same file, Git reports a conflict. Choose what to keep and commit,
   or go back with `git merge --abort`
4. If you deleted `.git`, don't join them. Clone the repository again into a new
   folder, copy your changed files into it, and commit there.

Don't use `git push --force` to get past this. It replaces everything on the server.
