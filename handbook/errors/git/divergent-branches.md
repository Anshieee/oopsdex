---
title: Git doesn't know how to combine your commits with the new ones
match: 'Need to specify how to reconcile divergent branches'
example: 'fatal: Need to specify how to reconcile divergent branches.'
links: https://git-scm.com/docs/git-pull
---

## Cause
You have commits that the server doesn't have, and the server has commits that you
don't have. Git can combine them in two ways, and wants you to choose one.

## Fix
1. To put your commits on top of the new ones, run `git pull --rebase`. This rewrites
   your commits, so don't use it if other people already work with them.
2. To keep all commits as they are and join them with a merge commit, run
   `git pull --no-rebase`
3. If Git reports a conflict and you want to go back, run `git rebase --abort`
   or `git merge --abort`
4. To stop Git from asking, save your choice: `git config --global pull.rebase true`
   for the first way, or `false` for the second.

Don't use `git reset --hard` or `git push --force` to get past this. They can delete
your commits or those of other people.
