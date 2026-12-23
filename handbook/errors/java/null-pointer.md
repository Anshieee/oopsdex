---
title: Java code uses an object that is null
match: 'java\.lang\.NullPointerException'
example:
  - 'Exception in thread "main" java.lang.NullPointerException: Cannot invoke "String.length()" because "<local1>" is null'
  - 'Exception in thread "main" java.lang.NullPointerException'
links:
  - https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/lang/NullPointerException.html
  - https://openjdk.org/jeps/358
---

## Cause
The code calls a method or reads a field, but there is no object: the variable is `null`.
Often a method found nothing and returned `null`, like `map.get(key)`, or a field never
got a value. Putting a `null` `Integer` into an `int` gives this error too.

## Fix
1. Find what is null. The first `at` line with your own code shows the file and the line.
   Since Java 15, the text after `because` also names it. `<local1>` is a local variable
   whose name is missing. Compile with `javac -g` to see the name.
2. Find out why it is null, and give it a value there. This is the real fix.
3. If null is normal here, check it first:
   ```java
   if (name != null) {
       System.out.println(name.length());
   }
   ```
4. To compare with a fixed text, put the text first: `"admin".equals(name)`
5. If it must never be null, stop early with a clear message:
   `Objects.requireNonNull(name, "name is missing")`

Don't catch `NullPointerException` to get past this. It hides the bug, and the value is
still missing.
