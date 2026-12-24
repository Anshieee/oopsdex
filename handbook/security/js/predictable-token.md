---
title: JavaScript makes a password or token with Math.random
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match: '([Tt]oken|TOKEN|[Ss]ecret|SECRET|[Pp]assw(or)?d|[Pp]asscode|[Oo]tp|OTP|[Cc]srf|[Aa]pi_?[Kk]ey|[Ss]ession_?[Ii]d)\w*["'']?\s*(=|:|\(.*(=>|return))\s*.*Math\.random\('
unsafe:
  - 'const resetToken = Math.random().toString(36).slice(2);'
  - 'user.otp = Math.floor(100000 + Math.random() * 900000);'
  - 'const newPassword = () => Math.random().toString(36);'
safe:
  - 'const resetToken = crypto.randomBytes(32).toString("hex");'
  - 'const code = crypto.randomInt(100000, 1000000);'
  - 'const color = colors[Math.floor(Math.random() * colors.length)];'
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Math/random
  - https://nodejs.org/api/crypto.html#cryptorandombytessize-callback
---

## Risk
`Math.random` isn't made for secrets. Somebody who sees a few of its numbers can calculate
the next ones, and so the token that you send to another user.

## Fix
1. In Node.js: `crypto.randomBytes(32).toString("hex")`
2. For a code with six digits: `crypto.randomInt(100000, 1000000)`. Let it work only for a
   few minutes and a few tries.
3. In the browser: `crypto.randomUUID()`
