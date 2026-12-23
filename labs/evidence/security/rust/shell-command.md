# Rust runs a command through a shell

Tested on 2026-12-23 with Rust 1.97.0, axum 0.8.9, reqwest 0.13.5, rusqlite 0.44.0, tokio 1.55.0, tower-http 0.7.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'Our opening hours' >hours.txt
echo 'PASSWORD=only-for-the-owner' >secret.txt
write src/main.rs <<'E'
use axum::{extract::Query, routing::get, Router};
use std::{collections::HashMap, env, error::Error, process::Command};

async fn size(Query(query): Query<HashMap<String, String>>) -> String {
    let file = &query["file"];
    let out = Command::new("sh").arg("-c").arg(format!("wc -c {file}")).output();
    String::from_utf8_lossy(&out.unwrap().stdout).into_owned()
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let app = Router::new().route("/size", get(size));
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
# Ask for: hours.txt; cat secret.txt
page '/size?file=hours.txt;+cat+secret.txt' | shows only-for-the-owner
````

The attack works:
````text
18 hours.txt
PASSWORD=only-for-the-owner
````

## 3. What Oopsdex finds
````text
src/main.rs:6
  let out = Command::new("sh").arg("-c").arg(format!("wc -c {file}")).output();
````

## 4. The safe code
````sh
sed -i 's/Command::new(.*/Command::new("wc").args(["-c", file]).output();/' src/main.rs
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
