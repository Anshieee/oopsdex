entry=security/rust/cors-allows-every-website

unsafe() {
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
}

works() {
  start_shop
  read_from https://example.com
}

attack() {
  start_shop
  read_from https://evil.example
}

safe() {
  # Allow only our own website.
  sed -i -e 's/CorsLayer::permissive()/CorsLayer::new().allow_origin(origin)/' \
    -e 's|^\( *\)let app = |\1let origin = "https://example.com".parse::<axum::http::HeaderValue>()?;\n&|' src/main.rs
}

# read_from <website> does what a browser does when a page of that website calls our
# API: the page may read the answer only if a header allows that website, or all (*).
read_from() {
  page /orders -i -H "Origin: $1" | tr -d '\r' | tee answer.txt
  grep -q 'Ana ordered' answer.txt
  grep -qiE "^access-control-allow-origin: (\*|$1)$" answer.txt
}
