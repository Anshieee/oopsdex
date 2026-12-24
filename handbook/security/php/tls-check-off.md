---
title: PHP doesn't check who it is talking to
files: '*.php'
match:
  - 'CURLOPT_SSL_VERIFY(PEER|HOST)\s*(,|=>|\]\s*=)\s*(?i:false|0)\b'
  - '[''"]verify_peer(_name)?[''"]\s*(\]\s*=|=>)\s*(?i:false|0)\b'
unsafe:
  - 'curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, false);'
  - 'curl_setopt($ch, CURLOPT_SSL_VERIFYHOST, 0);'
  - 'curl_setopt_array($ch, [CURLOPT_SSL_VERIFYPEER => FALSE]);'
  - '$options[CURLOPT_SSL_VERIFYPEER] = false;'
  - '$options = ["ssl" => ["verify_peer" => false, "verify_peer_name" => false]];'
  - '$options["ssl"]["verify_peer"] = false;'
safe:
  - 'curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, true);'
  - 'curl_setopt($ch, CURLOPT_SSL_VERIFYHOST, 2);'
  - 'curl_setopt($ch, CURLOPT_CAINFO, "/path/to/company-ca.pem");'
  - '$options = ["ssl" => ["cafile" => "/path/to/company-ca.pem"]];'
links: https://www.php.net/manual/en/function.curl-setopt.php
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the
network can pretend to be the other server, and read or change everything,
including passwords.

## Fix
1. Remove the setting. PHP checks the certificate by default. If the certificate
   is out of date, renew it.
2. If PHP then says "unable to get local issuer certificate", it may not find its
   list of trusted certificates. Download `cacert.pem` from
   https://curl.se/docs/caextract.html and set its path in `php.ini`:
   ```ini
   curl.cainfo = "/path/to/cacert.pem"
   openssl.cafile = "/path/to/cacert.pem"
   ```
3. If the other server uses your company's own certificate, trust only that one:
   ```php
   curl_setopt($ch, CURLOPT_CAINFO, "/path/to/company-ca.pem");
   ```
