---
title: Python can't turn this text into a whole number
match: 'ValueError: invalid literal for int\(\) with base \d+'
example: 'ValueError: invalid literal for int() with base 10: ''12,50'''
links:
  - https://docs.python.org/3/library/functions.html#int
  - https://docs.python.org/3/library/decimal.html
---

## Cause
`int()` only reads whole numbers, like `"12"` or `" 12 "`. The end of the error shows the
text that it got. Often it is empty (`''`), or it has a comma, a point, letters or a
currency sign.

## Fix
1. Look at the text at the end of the error, and find out where it comes from: a form, a
   file or `input()`. If it is the wrong value, fix it there.
2. If it is a number with decimals, use `float("12.5")`. For money, use `Decimal`, which
   doesn't round: `Decimal("12.50")`
3. Python needs a point for decimals. If the comma in `12,50` means decimals:
   `Decimal(text.replace(",", "."))`
   If the comma in `1,000` only separates thousands: `int(text.replace(",", ""))`
4. If people type the value, wrong text is normal. Catch the error and ask again:
   ```python
   try:
       amount = int(text)
   except ValueError:
       print("Please enter a whole number.")
   ```

Be careful with `int(float(text))`. It cuts off the decimals: `12.9` becomes `12`.
