entry=security/rust/sql-injection

unsafe() {
  write src/main.rs <<'E'
  use axum::{extract::Query, routing::get, Router};
  use rusqlite::Connection;
  use std::{collections::HashMap, env, error::Error};

  async fn users(Query(query): Query<HashMap<String, String>>) -> String {
      find_mail(&query["name"]).unwrap_or_else(|error| error.to_string())
  }

  fn find_mail(name: &str) -> rusqlite::Result<String> {
      let db = Connection::open("shop.db")?;
      let mut users = db.prepare(&format!("SELECT mail FROM users WHERE name = '{name}'"))?;
      let mails: Result<Vec<String>, _> = users.query_map([], |user| user.get(0))?.collect();
      Ok(mails?.join("\n"))
  }

  #[tokio::main]
  async fn main() -> Result<(), Box<dyn Error>> {
      Connection::open("shop.db")?.execute_batch(
          "DROP TABLE IF EXISTS users;
           CREATE TABLE users (name TEXT, mail TEXT);
           INSERT INTO users VALUES ('Ana', 'ana@example.com'), ('Boss', 'secret-boss@example.com');",
      )?;
      let app = Router::new().route("/users", get(users));
      let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
      Ok(axum::serve(listener, app).await?)
  }
E
}

works() {
  start_shop
  page '/users?name=Ana' | shows ana@example.com
}

attack() {
  start_shop
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe() {
  sed -i -e "s/prepare(.*/prepare(\"SELECT mail FROM users WHERE name = ?1\")?;/" \
    -e 's/query_map(\[\]/query_map([name]/' src/main.rs
}
