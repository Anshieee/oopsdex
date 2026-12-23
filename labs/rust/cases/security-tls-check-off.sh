entry=security/rust/tls-check-off

unsafe() {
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
}

works() {
  build_shop
  answer_as bank
  target/release/shop | shows 'Send the money to our bank'
}

attack() {
  build_shop
  # The impostor answers instead of the bank, with its own certificate.
  answer_as impostor
  target/release/shop | shows 'Send the money to Eve'
}

safe() {
  sed -i -e 's/\.tls_danger_accept.*/.tls_certs_only([reqwest::Certificate::from_pem(\&pem)?])/' \
    -e 's|^\( *\)let client = |\1let pem = std::fs::read("bank/cert.pem")?;\n&|' src/main.rs
}

# answer_as <server> starts an HTTPS server with the files and certificate of a folder.
answer_as() {
  (cd "$1" && exec openssl s_server -accept "$PORT" -cert cert.pem -key key.pem -WWW) >"$1.log" 2>&1 &
  trap "kill $! 2>/dev/null" EXIT
  for _ in $(seq 50); do
    if grep -q ACCEPT "$1.log"; then return; fi
    sleep 0.1
  done
  cat "$1.log"; return 1
}
