entry=security/rust/unchecked-access

unsafe() {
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
}

works() {
  start_shop
  page '/note?number=0' | shows 'Open at 9'
}

attack() {
  start_shop
  # There are 3 public notes: 0, 1 and 2. Number 3 is the memory after them.
  page '/note?number=3' | shows 'The safe code is 4711'
}

safe() {
  sed -i 's/unsafe { .* }/public.get(number).unwrap_or(\&"There is no such note")/' src/main.rs
}
