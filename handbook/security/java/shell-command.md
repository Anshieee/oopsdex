---
title: A Java variable is put into a system command
files: '*.java'
match:
  - '\.exec\(\s*("[^"]*"|[a-z]\w*)\s*\+'
  - '\.exec\(\s*String\.format\('
  - '"(/bin/)?(sh|bash)"\s*,\s*"-c"\s*,\s*("[^"]*"\s*\+|[a-z]\w*\s*[,)}+])'
  - '"cmd(\.exe)?"\s*,\s*"/[cC]"\s*,\s*("[^"]*"\s*\+|[a-z]\w*\s*[,)}+])'
unsafe:
  - 'Runtime.getRuntime().exec("ping " + host);'
  - 'Runtime.getRuntime().exec(String.format("ping %s", host));'
  - 'new ProcessBuilder("sh", "-c", "ping -c 1 " + host).start();'
  - 'new ProcessBuilder("cmd.exe", "/c", "ping " + host).start();'
safe:
  - 'new ProcessBuilder("ping", "-c", "1", host).start();'
  - 'Runtime.getRuntime().exec("uptime");'
links: https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/ProcessBuilder.html
---

## Risk
Java splits the text at each space. If the variable comes from a visitor, they can add
more options to the command. With `sh -c`, they can add their own command, like
`example.com; rm -rf .`, and it runs on your server.

## Fix
1. Pass each part on its own, without `sh -c`. Then the variable is always one value:
   `new ProcessBuilder("ping", "-c", "1", host).start();`
2. A value that starts with `-` can still be read as an option. So check it first, for
   example that a host has only letters, numbers, dots and dashes, and no dash at the
   start.
