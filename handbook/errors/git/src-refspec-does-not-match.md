---
title: Git can't push a branch that doesn't exist on your computer
match: 'error: src refspec \S+ does not match any'
example: 'error: src refspec main does not match any'
links:
  - https://git-scm.com/docs/git-push
  - https://git-scm.com/docs/git-branch
---

## Cause
You asked Git to push a branch, but your repository has no branch with that name.
Usually there is no commit yet, or the branch is called `master` and not `main`.
A branch only exists after the first commit.

## Fix
1. See which branches you have: `git branch`
2. If it shows nothing, make the first commit and push again:
   `git add .` and then `git commit -m "First commit"`
3. If it shows another name, like `master`, push that one: `git push -u origin master`
4. Or rename the branch that you are on, and then push it:
   `git branch -m main` and then `git push -u origin main`
5. If the name has a typo, copy it from the list.

Look at `git status` before `git add .`, so that no password file like `.env` goes in.
