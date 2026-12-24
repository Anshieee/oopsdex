---
title: The PHP script took too long
match: 'Maximum execution time of \d+ seconds? exceeded'
example:
  - 'PHP Fatal error:  Maximum execution time of 30 seconds exceeded in /app/index.php on line 3'
  - 'local.ERROR: Maximum execution time of 30 seconds exceeded'
links:
  - https://www.php.net/manual/en/function.set-time-limit.php
  - https://www.php.net/manual/en/info.configuration.php#ini.max-execution-time
---

## Cause
PHP stops a page after 30 seconds, unless `php.ini` says something else. The line in
the message is only where PHP was at that moment. The slow part is often a loop around
it.

## Fix
1. Find what takes so long before you raise the limit:
   - A loop that never ends: is the condition of `while` ever false?
   - Too much data: load only what the page shows, for example 50 rows and not all.
   - A query inside a loop: get everything with one query before the loop.
   - A website that doesn't answer: set a limit, like
     `curl_setopt($ch, CURLOPT_TIMEOUT, 10);`
2. Move long work, like an import, out of the page. In the terminal, PHP has no limit:
   `php import.php`. In Laravel, use a queue.
3. If the work is fine and just needs longer, raise the limit only in that script:
   `set_time_limit(120);`

On Linux and macOS, only the work of PHP itself counts, and not the time it waits for a
database or a website. On Windows, waiting counts too.
