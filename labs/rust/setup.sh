# A web server with the newest axum and the crates that go with it.
export CARGO_BUILD_JOBS=${CARGO_BUILD_JOBS:-2} CARGO_TERM_COLOR=never

setup() {
  cargo init --name shop --vcs none .
  # Every crate is the newest version. Only the needed features, to build it faster.
  cargo add axum --no-default-features --features http1,query,tokio
  cargo add tokio --features macros,net,rt-multi-thread
  cargo add tower-http --features cors
  cargo add rusqlite --no-default-features --features bundled
  cargo add reqwest --no-default-features --features rustls
  # Build all of them now. Each case gets a copy, and then builds only its own code.
  cargo build --release
}

versions() {
  rustc --version | sed 's/^rustc \([^ ]*\).*/Rust \1/'
  cargo tree --depth 1 --prefix none | sed -n '2,$ s/^\([^ ]*\) v\([^ ]*\).*/\1 \2/p'
}

# build_shop makes the program, as you would for a real server.
build_shop() { cargo build --release --quiet; }

# start_shop builds the web server and starts it.
start_shop() {
  build_shop
  serve target/release/shop
}
