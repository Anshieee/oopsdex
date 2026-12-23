# Every website may use this Rust API from a browser

Tested on 2026-12-23 with Rust 1.97.0, axum 0.8.9, reqwest 0.13.5, rusqlite 0.44.0, tokio 1.55.0, tower-http 0.7.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write src/main.rs <<'E'
use axum::{routing::get, Router};
use std::{env, error::Error};
use tower_http::cors::CorsLayer;

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let app = Router::new()
        .route("/orders", get(|| async { "Ana ordered 3 lamps" }))
        .layer(CorsLayer::permissive());
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
read_from https://evil.example
````

The attack works:
````text
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
access-control-expose-headers: *
access-control-allow-origin: *
content-length: 19
date: Wed, 23 Dec 2026 13:49:51 GMT
Ana ordered 3 lamps
````

## 3. What Oopsdex finds
````text
src/main.rs:9
  .layer(CorsLayer::permissive());
````

## 4. The safe code
````sh
# Allow only our own website.
sed -i -e 's/CorsLayer::permissive()/CorsLayer::new().allow_origin(origin)/' \
  -e 's|^\( *\)let app = |\1let origin = "https://example.com".parse::<axum::http::HeaderValue>()?;\n&|' src/main.rs
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
access-control-allow-origin: https://example.com
content-length: 19
date: Wed, 23 Dec 2026 13:49:56 GMT
Ana ordered 3 lamps
````
