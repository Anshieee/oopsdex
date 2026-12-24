---
title: Text is run as Python code
files: '*.py'
match:
  - '(^|[^\w.])(eval|exec)\(\s*[^)\s''"]'
except: 'def (eval|exec)\(|(eval|exec)\(\s*compile\('
unsafe:
  - 'result = eval(request.args["formula"])'
  - 'exec(code)'
safe:
  - 'result = ast.literal_eval(text)'
  - 'model.eval()'
  - 'exec(compile(source, path, "exec"))'
  - 'def eval(self, value):'
links: https://docs.python.org/3/library/ast.html#ast.literal_eval
---

## Risk
Whoever controls the text controls the program. On a server, they could read its secrets
and files.

## Fix
1. To read data, use `json.loads(text)`. For a Python list or dict, use
   `ast.literal_eval(text)`.
2. To choose an action by name, use a dict: `actions = {"add": add}; actions[name]()`
3. To calculate formulas, use a library that doesn't run code, like `simpleeval`.
