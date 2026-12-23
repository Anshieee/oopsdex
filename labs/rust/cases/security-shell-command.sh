entry=security/rust/shell-command

unsafe() {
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
}

works() {
  start_shop
  page '/size?file=hours.txt' | shows '18 hours.txt'
}

attack() {
  start_shop
  # Ask for: hours.txt; cat secret.txt
  page '/size?file=hours.txt;+cat+secret.txt' | shows only-for-the-owner
}

safe() {
  sed -i 's/Command::new(.*/Command::new("wc").args(["-c", file]).output();/' src/main.rs
}
