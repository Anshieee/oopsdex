---
title: C# doesn't check who it is talking to
files: '*.cs'
match:
  - 'Certificate(Custom)?ValidationCallback\s*\+?=.*=>\s*(true\b|\{\s*return\s+true\b)'
  - 'Certificate(Custom)?ValidationCallback\s*\+?=\s*delegate.*\breturn\s+true\b'
  - '\bDangerousAcceptAnyServerCertificateValidator\b'
unsafe:
  - 'handler.ServerCertificateCustomValidationCallback = (message, cert, chain, errors) => true;'
  - 'ServicePointManager.ServerCertificateValidationCallback += (s, cert, chain, errors) => { return true; };'
  - 'ServicePointManager.ServerCertificateValidationCallback = delegate { return true; };'
  - 'handler.ServerCertificateCustomValidationCallback = HttpClientHandler.DangerousAcceptAnyServerCertificateValidator;'
safe:
  - 'var client = new HttpClient();'
  - 'handler.ServerCertificateCustomValidationCallback = CheckCompanyCertificate;'
links: https://learn.microsoft.com/en-us/dotnet/api/system.net.http.httpclienthandler.servercertificatecustomvalidationcallback
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the
network can pretend to be the other server, and read or change everything,
including passwords.

## Fix
1. Remove the setting. If the certificate is out of date, renew it.
2. On your own computer, trust the certificate of ASP.NET Core instead:
   `dotnet dev-certs https --trust`
3. If the other server uses your company's own certificate, add that certificate to the
   trusted ones of the system. Then the normal check works.
