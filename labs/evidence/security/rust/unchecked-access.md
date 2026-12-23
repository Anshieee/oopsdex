# Rust code skips a safety check

Tested on 2026-12-23 with Rust 1.97.0, axum 0.8.9, reqwest 0.13.5, rusqlite 0.44.0, tokio 1.55.0, tower-http 0.7.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write src/main.rs <<'E'
use axum::{extract::Query, routing::get, Router};
use std::{collections::HashMap, env, error::Error};

// The last one is only for the owner.
static NOTES: [&str; 4] = ["Open at 9", "Closed on Sunday", "Free coffee", "The safe code is 4711"];

async fn note(Query(query): Query<HashMap<String, usize>>) -> &'static str {
    let public = &NOTES[..3];
    let number = query["number"];
    unsafe { public.get_unchecked(number) }
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let app = Router::new().route("/note", get(note));
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
# There are 3 public notes: 0, 1 and 2. Number 3 is the memory after them.
page '/note?number=3' | shows 'The safe code is 4711'
````

The attack works:
````text
The safe code is 4711
````

## 3. What Oopsdex finds
````text
src/main.rs:10
  unsafe { public.get_unchecked(number) }
````

## 4. The safe code
````sh
sed -i 's/unsafe { .* }/public.get(number).unwrap_or(\&"There is no such note")/' src/main.rs
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
There is no such note
````
