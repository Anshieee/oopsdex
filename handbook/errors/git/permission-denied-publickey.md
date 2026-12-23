---
title: The Git server doesn't accept your SSH key
match: 'Permission denied \(publickey\)'
example: 'git@github.com: Permission denied (publickey).'
links:
  - https://docs.github.com/en/authentication/troubleshooting-ssh/error-permission-denied-publickey
  - https://docs.github.com/en/authentication/connecting-to-github-with-ssh
---

## Cause
An address like `git@github.com:...` uses SSH, and SSH needs a key. Either you have no key
on this computer, your account doesn't know it, or SSH doesn't try the right one.

## Fix
1. See if you have a key: `ls ~/.ssh`. The public part ends with `.pub`. If there is none,
   make one: `ssh-keygen -t ed25519 -C "you@example.com"`
2. Show the public part with `cat ~/.ssh/id_ed25519.pub` and copy it. On GitHub, add it
   under **Settings > SSH and GPG keys**.
3. Test it: `ssh -T git@github.com`. GitHub answers with your username.
4. If it still fails, see which keys SSH tries: `ssh -vT git@github.com`. A key with
   another file name isn't tried on its own. Name it in `~/.ssh/config`:
   ```
   Host github.com
     IdentityFile ~/.ssh/my-key
   ```
5. Or use HTTPS, which needs no SSH key:
   `git remote set-url origin https://github.com/<owner>/<repo>.git`

Only share the file that ends with `.pub`. The other one is private: whoever has it can
use your account. Don't use `sudo git` either, because it looks for the keys of another
user.
