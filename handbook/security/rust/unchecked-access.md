---
title: Rust code skips a safety check
files: '*.rs'
match: '\b(from_utf8|get|slice|unwrap|unreachable|from_u32|new)_unchecked(_mut)?\('
unsafe:
  - 'let name = unsafe { String::from_utf8_unchecked(bytes) };'
  - 'let first = unsafe { items.get_unchecked(index) };'
safe:
  - 'let name = String::from_utf8(bytes)?;'
  - 'let first = items.get(index);'
links: https://doc.rust-lang.org/book/ch20-01-unsafe-rust.html
---

## Risk
These functions trust you that the value is right. If it isn't, for example
because it comes from a request, the program can read or change the wrong memory.

## Fix
1. Use the version that checks, and handle the error: `items.get(index)`,
   `String::from_utf8(bytes)?`
2. If you measured that the check is too slow, keep it, but write a `// SAFETY:`
   comment that explains why the value is always right.
