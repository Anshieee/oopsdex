---
title: Flask's debug mode is switched on in the code
files: '*.py'
match:
  - '\b(app|application|socketio)\.run\(.*\bdebug\s*=\s*True\b'
  - '\b(app|application)\.debug\s*=\s*True\b'
  - '\b(app|application)\.config\[[''"]DEBUG[''"]\]\s*=\s*True\b'
unsafe:
  - 'app.run(debug=True)'
  - 'app.run(host="0.0.0.0", port=5000, debug=True)'
  - 'socketio.run(app, debug=True)'
  - 'app.debug = True'
  - 'app.config["DEBUG"] = True'
safe:
  - 'app.run()'
  - 'app.run(debug=False)'
  - 'app.run(debug=os.environ.get("FLASK_DEBUG") == "1")'
  - 'app.config["DEBUG"] = False'
  - 'if app.debug == True:'
links: https://flask.palletsprojects.com/en/stable/debugging/
---

## Risk
When something fails, Flask shows a page with your code and a debugger that can run
Python. A PIN protects it, but Flask's documentation says not to rely on that.
Somebody who gets past it controls your server.

## Fix
1. Remove `debug=True`. On your own computer, switch it on in the command instead:
   `flask --app hello run --debug`
2. Online, don't use `app.run()` at all. It starts a server that is only made for
   development. Use a production server, like Gunicorn or Waitress.
