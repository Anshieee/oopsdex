---
title: Git won't push because the server has commits you don't have
match: '\[rejected\] .*\(fetch first\)'
example: ' ! [rejected]        main -> main (fetch first)'
links: https://git-scm.com/docs/git-push
---

## Cause
Somebody else pushed to this branch, or you added a file on the website, after your
last pull. Git won't push, because that would remove those commits from the server.

## Fix
1. Get the new commits, put yours on top and push again:
   `git pull --rebase` and then `git push`
2. If other people already work with your commits, join them with a merge commit instead:
   `git pull --no-rebase` and then `git push`
3. If Git reports a conflict, edit the file, run `git add <file>` and then
   `git rebase --continue` (or `git commit` after a merge).
4. To go back, run `git rebase --abort` or `git merge --abort`

Don't use `git push --force` to get past this. It deletes the other commits on the server.
