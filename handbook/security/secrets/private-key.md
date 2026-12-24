---
title: A private key is in the project
files: '*'
match: '-----BEGIN (?:[A-Z]+ )*PRIVATE KEY(?: BLOCK)?-----(.*)'
except: 'KEY-----(?:\\n)?["'']\s*[.+,;)]'
unsafe:
  - '-----BEGIN OPENSSH PRIVATE KEY-----'
  - '"private_key": "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkq",'
safe:
  - '-----BEGIN PUBLIC KEY-----'
  - 'return "-----BEGIN PRIVATE KEY-----\n" . $body;'
  - '-----BEGIN CERTIFICATE-----'
links: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository
---

## Risk
A private key is like the only key to a door. With it, an attacker can log in to your
servers, act as your website, or create login tokens for every user.

## Fix
1. Make a new key and take the old one out of use everywhere: on servers in
   `~/.ssh/authorized_keys`, at your certificate provider, or in Google Cloud.
   Deleting the file isn't enough, because Git still has it.
2. Keep the new key outside of the project, or let Git ignore it. For example, add this
   line to `.gitignore`: `*.key`
3. If the file is already in Git, that line alone does nothing. This takes it out and
   keeps your copy: `git rm --cached path/to/the.key`
