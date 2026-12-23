---
title: A PHP variable is put into a system command
files: '*.php'
match:
  - '(^|[^\w>:$])exec\([^)]*\$'
  - '(^|[^\w>:$])shell_exec\([^)]*\$'
  - '(^|[^\w>:$])system\([^)]*\$'
  - '(^|[^\w>:$])passthru\([^)]*\$'
  - '(^|[^\w>:$])popen\([^)]*\$'
except: 'escapeshellarg\(|function \w+\('
unsafe:
  - '$out = shell_exec("convert $file out.png");'
  - 'exec(''ping '' . $host, $lines);'
  - 'system($_GET[''cmd'']);'
  - 'passthru("ping $host");'
  - '$pipe = popen("ping $host", ''r'');'
safe:
  - 'exec(''convert '' . escapeshellarg($file) . '' out.png'');'
  - '$pdo->exec($sql);'
  - 'curl_exec($ch);'
  - 'shell_exec(''uptime'');'
links: https://www.php.net/manual/en/function.escapeshellarg.php
---

## Risk
If the variable comes from a visitor, they can add their own command, like
`photo.png; rm -rf .`, and it runs on your server.

## Fix
1. Look for a PHP function or package that does the job without a command.
2. In Laravel, pass the parts as a list. No shell reads them then:
   `Process::run(['convert', $file, 'out.png']);`
3. Otherwise, wrap every variable: `escapeshellarg($file)`
