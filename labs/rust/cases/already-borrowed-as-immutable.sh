entry=rust/already-borrowed-as-immutable

cause() {
  write src/main.rs <<'E'
  fn main() {
      let mut names = vec![String::from("Ana"), String::from("Ben")];
      let first = &names[0];
      names.push(String::from("Cem"));
      println!("The first of {} is {first}", names.len());
  }
E
}

try() {
  build_shop
  target/release/shop
}

fix() {
  sed -i 's/&names\[0\]/names[0].clone()/' src/main.rs
}
