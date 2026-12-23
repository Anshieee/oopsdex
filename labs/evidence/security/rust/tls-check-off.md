# Rust doesn't check who it is talking to

Tested on 2026-12-23 with Rust 1.97.0, axum 0.8.9, reqwest 0.13.5, rusqlite 0.44.0, tokio 1.55.0, tower-http 0.7.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# Two servers that both say they are "localhost": our bank, and an impostor.
for server in bank impostor; do
  mkdir -p "$server"
  openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj "/CN=$server" \
    -addext subjectAltName=DNS:localhost -addext basicConstraints=critical,CA:FALSE \
    -keyout "$server/key.pem" -out "$server/cert.pem"
done
echo 'Send the money to our bank' >bank/account
echo 'Send the money to Eve' >impostor/account
write src/main.rs <<'E'
use std::{env, error::Error};

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let client = reqwest::Client::builder()
        .tls_danger_accept_invalid_certs(true)
        .build()?;
    let url = format!("https://localhost:{}/account", env::var("PORT")?);
    println!("{}", client.get(url).send().await?.text().await?);
    Ok(())
}
E
````

## 2. Attack it
````sh
build_shop
# The impostor answers instead of the bank, with its own certificate.
answer_as impostor
target/release/shop | shows 'Send the money to Eve'
````

The attack works:
````text
Send the money to Eve
````

## 3. What Oopsdex finds
````text
src/main.rs:6
  .tls_danger_accept_invalid_certs(true)
````

## 4. The safe code
````sh
sed -i -e 's/\.tls_danger_accept.*/.tls_certs_only([reqwest::Certificate::from_pem(\&pem)?])/' \
  -e 's|^\( *\)let client = |\1let pem = std::fs::read("bank/cert.pem")?;\n&|' src/main.rs
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Error: reqwest::Error { kind: Request, url: "https://localhost:11908/account", source: hyper_util::client::legacy::Error(Connect, Custom { kind: Other, error: Custom { kind: InvalidData, error: InvalidCertificate(Unknown
````
