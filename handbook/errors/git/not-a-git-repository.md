---
title: This folder doesn't belong to a Git repository
match: 'not a git repository \(or any '
example:
  - 'fatal: not a git repository (or any of the parent directories): .git'
  - 'fatal: not a git repository (or any parent up to mount point /)'
links: https://git-scm.com/docs/git-init
---

## Cause
Git looks for a hidden folder called `.git`, here and in every folder above, and found
none. Most of the time, the terminal is just in the wrong folder.

## Fix
1. See where you are with `pwd`, and go to the folder of your project: `cd my-project`
   After `git clone`, you still have to go into the new folder.
2. If you downloaded the project as a ZIP, it has no history. Clone it instead:
   `git clone <address>`
3. Only if this is a new project that never used Git: `git init`

Don't use `git init` just to make the message go away. It starts a new, empty history that
knows nothing about your old commits. If `.git` was deleted by accident, clone the project
again into another folder, and copy your changed files there.
