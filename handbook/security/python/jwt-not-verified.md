---
title: Python reads a login token without checking its signature
files: '*.py'
match:
  - '[''"]verify_signature[''"]\s*:\s*False'
  - 'jwt\.decode\(.*\bverify\s*=\s*False'
unsafe:
  - 'data = jwt.decode(token, options={"verify_signature": False})'
  - 'data = jwt.decode(token, key, verify=False)'
safe:
  - 'data = jwt.decode(token, key, algorithms=["HS256"])'
links: https://pyjwt.readthedocs.io/en/stable/usage.html
---

## Risk
Anybody can write a token that says "I am the administrator". Only the signature
proves that your server made it. Without the check, everybody can log in as
somebody else.

## Fix
1. Pass the key and the algorithm that you use:
   `data = jwt.decode(token, key, algorithms=["HS256"])`
2. If another service makes the tokens, use its public key:
   `data = jwt.decode(token, public_key, algorithms=["RS256"])`
3. Write the algorithm in your code. Don't take it from the token, because an
   attacker can change it there.
