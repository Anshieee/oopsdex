---
title: Rust code changes a value that is still borrowed
match: 'error\[E0502\]: cannot borrow'
example:
  - 'error[E0502]: cannot borrow `names` as mutable because it is also borrowed as immutable'
  - 'error[E0502]: cannot borrow `names` as immutable because it is also borrowed as mutable'
links: https://doc.rust-lang.org/error_codes/E0502.html
---

## Cause
A reference to the value is still needed later, and the code changes the value before
that. The change could move or delete what the reference points to. For example,
`push` can move all items of a `Vec` to another place in memory.

## Fix
1. Use the reference first, and change the value afterwards:
   ```rust
   let first = &names[0];
   println!("{first}");
   names.push(String::from("Cem"));
   ```
2. If you need the old value after the change, copy it: `let first = names[0].clone();`
3. Don't change a list inside a `for` loop over it. To remove items, use `retain`:
   ```rust
   names.retain(|name| name != "Ana");
   ```
