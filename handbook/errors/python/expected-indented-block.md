---
title: Python expects spaces at the start of a line
match: 'expected an indented block'
example:
  - 'IndentationError: expected an indented block after ''if'' statement on line 1'
  - 'IndentationError: expected an indented block after function definition on line 1'
links: https://docs.python.org/3/reference/lexical_analysis.html#indentation
---

## Cause
After a line that ends with `:`, like `if`, `for` or `def`, Python needs at least one
line that starts further to the right. Here that line starts too far left, or there is
no code at all. A comment doesn't count as code.

## Fix
1. Go to the line that the message names, and put four spaces before the code that
   belongs to it:
   ```python
   if user:
       print("Hello")
   ```
2. If you want to write the code later, put `pass` there:
   ```python
   def send_email():
       pass  # comes later
   ```
3. Use only spaces, not tabs and spaces together. In VS Code, open the command list and
   run "Convert Indentation to Spaces".
