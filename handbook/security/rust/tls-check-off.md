---
title: Rust doesn't check who it is talking to
files: '*.rs'
match: 'danger_accept_invalid_(certs|hostnames)\(\s*true'
unsafe:
  - '.danger_accept_invalid_certs(true)'
  - '.tls_danger_accept_invalid_certs(true)'
  - 'builder.danger_accept_invalid_hostnames(true);'
safe:
  - '.tls_certs_only([company_certificate])'
  - '.danger_accept_invalid_certs(false)'
links: https://docs.rs/reqwest/latest/reqwest/struct.ClientBuilder.html
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the
network can pretend to be the other server, and read or change everything,
including passwords.

## Fix
1. Remove the setting. If the certificate is out of date, renew it.
2. If the other server uses your company's own certificate, trust only that one:
   `.tls_certs_only([Certificate::from_pem(&pem)?])` (reqwest 0.13 and newer).
   `.add_root_certificate(...)` still trusts all the usual ones as well.
