---
title: Two Python files import each other
match: '(ImportError: cannot import name|AttributeError: partially initialized module) .*\(most likely due to a circular import\)'
example:
  - 'ImportError: cannot import name ''price'' from partially initialized module ''shop.prices'' (most likely due to a circular import)'
  - 'AttributeError: partially initialized module ''random'' has no attribute ''randint'' (most likely due to a circular import)'
links: https://docs.python.org/3/faq/programming.html#what-are-the-best-practices-for-using-import-in-a-module
---

## Cause
One file imports a second one, and that one imports the first again, directly or
through other files. The first file isn't finished at that moment, so the name isn't
there yet.

## Fix
1. Move the code that both files need into a third file, and import it from there.
   This is the best way, because the circle is gone.
2. Or import inside the function that needs it. Then Python imports it later, when
   both files are complete:
   ```python
   def report():
       from shop.orders import total
       return total()
   ```
3. If you need the import only for type hints:
   ```python
   from __future__ import annotations
   from typing import TYPE_CHECKING

   if TYPE_CHECKING:
       from shop.orders import Order
   ```
4. If the error names a package that isn't yours, look for your own file with that
   name, like `random.py`. It imports itself. Rename it.
