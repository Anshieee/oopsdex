---
title: A Go function has a variable that it doesn't use
match: 'declared and not used: \w+|\w+ declared and not used'
example:
  - './main.go:4:2: declared and not used: name'
  - './main.go:4:2: name declared and not used'
links: https://go.dev/doc/faq#unused_variables_and_imports
---

## Cause
Go doesn't build a function with a variable that nothing reads. Giving it a value with
`=` is not enough. Often the code that needs it isn't written yet, or `:=` in an inner
block made a second variable with the same name.

## Fix
1. Use the variable, or delete it. The error shows the file and the line.
2. If the name also exists outside of an `if` or `for`, you probably want that one.
   Write `=` and not `:=`, so that Go doesn't make a new variable:
   ```go
   name := "Guest"
   if loggedIn {
       name = user.Name
   }
   ```
3. If a function returns a value that you don't need, put `_` in its place:
   `_, err := os.Stat(path)`
4. If you only need the build to work for a moment, write `_ = name`. Delete that line
   again later, because it hides a variable that nobody uses.

Don't put `_` in the place of an `err`. Then nobody sees when something goes wrong.
