---
title: A GitHub token is in the code
files: '*'
match:
  - '\bgh[pousr]_[0-9A-Za-z]{30,}'
  - '\bgithub_pat_[0-9A-Za-z_]{30,}'
except: 'x{8}|X{8}'
unsafe:
  - 'git clone https://ghp_0123456789abcdefghij0123456789@github.com/me/app.git'
  - 'token: "github_pat_0123456789abcdefghij0123456789"'
safe:
  - 'token: "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"'
  - 'token: ${{ secrets.GITHUB_TOKEN }}'
links: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens
---

## Risk
Whoever has the token can do what it allows, often reading your private code and changing
it. An attacker can also hide something bad in your next release.

## Fix
1. Delete the token in GitHub: Settings, "Developer settings", "Personal access tokens".
   Then it is useless, also for people who have already copied it.
2. Make a new one of the kind "fine-grained", only for the repositories and rights that
   you need, and with an end date.
3. In GitHub Actions, you often need none: use `${{ secrets.GITHUB_TOKEN }}`
4. On your computer, let the GitHub program log in for you: `gh auth login`
