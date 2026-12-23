# Rust code changes a value that is still borrowed

Tested on 2026-12-23 with Rust 1.100.1, axum 0.8.9, reqwest 0.13.5, rusqlite 0.44.0, tokio 1.55.0, tower-http 0.7.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write src/main.rs <<'E'
fn main() {
    let mut names = vec![String::from("Ana"), String::from("Ben")];
    let first = &names[0];
    names.push(String::from("Cem"));
    println!("The first of {} is {first}", names.len());
}
E
````

## 2. Run the app
````sh
build_shop
target/release/shop
````

It fails with the real error:
````text
error[E0502]: cannot borrow `names` as mutable because it is also borrowed as immutable
 --> src/main.rs:4:5
  |
3 |     let first = &names[0];
  |                  ----- immutable borrow occurs here
4 |     names.push(String::from("Cem"));
  |     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ mutable borrow occurs here
5 |     println!("The first of {} is {first}", names.len());
  |                                   ----- immutable borrow later used here
For more information about this error, try `rustc --explain E0502`.
error: could not compile `shop` (bin "shop") due to 1 previous error
warning: unused dependency `axum`
 --> Cargo.toml:7:1
… (15 more lines) …
  |
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
warning: unused dependency `tower-http`
  --> Cargo.toml:11:1
   |
11 | tower-http = { version = "0.7.1", features = ["cors"] }
   | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
   |
help: consider removing the dependency on `tower-http`
````

## 3. What Oopsdex says
````text
❌ Rust code changes a value that is still borrowed
   error[E0502]: cannot borrow `names` as mutable because it is also borrowed as immutable
````

## 4. Apply the fix
````sh
sed -i 's/&names\[0\]/names[0].clone()/' src/main.rs
````

## 5. Run it again
The error is gone:
````text
warning: unused dependency `axum`
 --> Cargo.toml:7:1
  |
7 | axum = { version = "0.8.9", default-features = false, features = ["http1", "query", "tokio"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
… (18 more lines) …
   |
11 | tower-http = { version = "0.7.1", features = ["cors"] }
   | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
   |
help: consider removing the dependency on `tower-http`
The first of 3 is Ana
````
