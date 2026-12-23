---
title: Rust runs a command through a shell
files: '*.rs'
match: 'Command::new\(\s*"(/bin/)?(sh|bash|zsh|cmd|cmd\.exe|powershell)"\s*\)'
unsafe:
  - 'let out = Command::new("sh").arg("-c").arg(command).output()?;'
  - 'Command::new("cmd")'
safe:
  - 'let out = Command::new("ping").args(["-c", "1", &host]).output()?;'
links: https://doc.rust-lang.org/std/process/struct.Command.html
---

## Risk
A shell reads characters like `;` and `|` as commands. If a part of the text
comes from a visitor, they can add their own command, and it runs on your
server.

## Fix
1. Start the program directly, with each part as its own argument:
   `Command::new("ping").args(["-c", "1", &host])`
2. If the text is fixed and never contains input, it is fine. Say so with a
   comment: `// oopsdex:ignore fixed command`
