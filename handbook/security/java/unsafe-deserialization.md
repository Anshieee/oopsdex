---
title: Java turns data from a visitor into objects
files: '*.java'
match: 'new\s+ObjectInputStream\([^;]*\b(\w*[rR]equest|req|\w*[sS]ocket|\w*[eE]xchange|\w*[fF]ile)\.get(InputStream|RequestBody)\(\)'
unsafe:
  - 'var order = new ObjectInputStream(request.getInputStream()).readObject();'
  - 'var in = new ObjectInputStream(new BufferedInputStream(socket.getInputStream()));'
  - 'var in = new ObjectInputStream(exchange.getRequestBody());'
safe:
  - 'var order = new ObjectMapper().readValue(request.getInputStream(), Order.class);'
  - 'var in = new ObjectInputStream(new FileInputStream("cache.bin"));'
links: https://cheatsheetseries.owasp.org/cheatsheets/Deserialization_Cheat_Sheet.html
---

## Risk
While Java builds the objects, code from the libraries of your app can run. With the
right data, that is enough for an attacker to take over the server. It happens inside
`readObject()`, before your code can check the result.

## Fix
1. Use a format that only contains data, like JSON:
   `new ObjectMapper().readValue(request.getInputStream(), Order.class)`
2. If you can't change the format, allow only your own classes, before `readObject()`:
   ```java
   in.setObjectInputFilter(
       ObjectInputFilter.Config.createFilter("com.example.Order;java.base/*;!*"));
   ```
