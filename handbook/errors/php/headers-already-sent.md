---
title: PHP printed something before it sent the headers
match: 'Cannot modify header information - headers already sent by'
example: 'Warning: Cannot modify header information - headers already sent by (output started at /app/config.php:12) in /app/login.php on line 5'
links: https://www.php.net/manual/en/function.header.php
---

## Cause
Redirects, cookies and other headers must be sent before the page itself. Something
was already printed, even if it's only an empty line, so `header()` or `setcookie()`
comes too late. The message says where: `output started at /app/config.php:12`

## Fix
1. Open the file and line after "output started at". If there is an `echo` or HTML,
   move the `header()` call above it, and stop after a redirect:
   ```php
   header("Location: /home");
   exit;
   ```
2. If it's line 1, delete everything before `<?php`, also empty lines. If you see
   nothing there, save the file as "UTF-8" and not as "UTF-8 with BOM".
3. If it's the last line of a file with only PHP code, delete the `?>` at the end and
   the empty lines after it. PHP doesn't need it.
4. If PHP printed a warning there, fix that problem first.

If it only happens on the server, your computer probably has `output_buffering` on in
`php.ini`. That hides the problem, so fix the file and don't change the setting.
