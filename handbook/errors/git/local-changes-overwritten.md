---
title: Git stopped, because it would overwrite your uncommitted changes
match: 'Your local changes to the following files would be overwritten by (merge|checkout)'
example:
  - 'error: Your local changes to the following files would be overwritten by merge:'
  - 'error: Your local changes to the following files would be overwritten by checkout:'
links:
  - https://git-scm.com/docs/git-stash
  - https://git-scm.com/docs/git-restore
---

## Cause
You changed a file and didn't commit it. The new commits, or the other branch, change the
same file. Git stopped before it did anything, so your changes are still there.

## Fix
1. See what you changed: `git diff`
2. If the work is finished, commit it and try again:
   `git commit -am "Describe the change"` and then `git pull --rebase`
3. If it isn't finished, put it aside, get the new commits and take it back:
   `git stash`, then `git pull`, then `git stash pop`
   To change the branch, use `git switch <branch>` instead of `git pull`.
4. If `git stash pop` reports a conflict, edit the file and run `git add <file>`. Git
   keeps a copy of your changes. When all is right, delete it with `git stash drop`
5. Only if you don't need your changes in a file: `git restore <file>`
   This deletes them, and Git can't bring them back.

Don't use `git reset --hard` to get past this. It deletes your changes in every file.
