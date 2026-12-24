---
title: The program needs a newer Java
match: 'has been compiled by a more recent version of the Java Runtime'
example: 'java.lang.UnsupportedClassVersionError: Main has been compiled by a more recent version of the Java Runtime (class file version 65.0), this version of the Java Runtime only recognizes class file versions up to 61.0'
links: https://docs.oracle.com/en/java/javase/21/docs/specs/man/javac.html
---

## Cause
The program was built for a newer Java than the one that starts it. Take 44 away from the
numbers to get the versions: 65 is Java 21, and 61 is Java 17. The first number is what
the program needs, and the second one is what you have.

## Fix
1. See which Java starts the program, and which one builds it. They can be different:
   `java -version` and `javac -version`
2. Best: start it with the newer Java. Install it, and let `JAVA_HOME` and `PATH` point to
   it. An editor and a server like Tomcat often have their own setting for this.
3. If the older Java must stay, build your code for it (here Java 17):
   - `javac --release 17 Main.java`
   - Maven, in the properties of `pom.xml`:
     `<maven.compiler.release>17</maven.compiler.release>`
   - Gradle: `tasks.withType(JavaCompile) { options.release = 17 }`

   Then delete the old build and build again, like `mvn clean package`.
4. If the class in the message isn't yours, a library needs the newer Java. Update Java,
   or use an older version of that library.
