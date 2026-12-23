---
title: Rust value was used after it was moved
match: 'error\[E0382\]: (?:borrow|use) of moved value:'
example: 'error[E0382]: borrow of moved value: `name`'
links: https://doc.rust-lang.org/error_codes/E0382.html
---

## Cause
In Rust, passing a non-`Copy` value (like `String` or `Vec`) by value transfers
ownership. Trying to read or borrow that variable afterwards fails because it no
longer owns the data.

## Fix
1. Pass a reference instead of moving ownership when the function only needs to
   read the value:
   ```rust
   fn greet(s: &str) {
       println!("Hello, {s}");
   }
   greet(&name);
   println!("{name}");
   ```
2. Call `.clone()` before moving if you need two independent owners (this copies
   the data, so avoid it in hot loops for large values).
3. If the function needs ownership only temporarily, return the value back to the
   caller.
