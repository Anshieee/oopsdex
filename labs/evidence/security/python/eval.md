# Text is run as Python code

Tested on 2026-12-24 with Flask 3.1.3, PyYAML 6.0.5, gunicorn 27.0.1, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'SECRET_KEY=only-for-the-server' >.env
write app.py <<'E'
from flask import Flask, request

app = Flask(__name__)

@app.get('/total')
def total():
    total = eval(request.args['formula'])
    return f'Total: {total}'
E
````

## 2. Attack it
````sh
serve .venv/bin/python -m flask run --port "$PORT"
page '/total?formula=open(".env").read()' -g | shows only-for-the-server
````

The attack works:
````text
Total: SECRET_KEY=only-for-the-server
````

## 3. What Oopsdex finds
````text
app.py:7
  total = eval(request.args['formula'])
````

## 4. The safe code
````sh
# A library that doesn't run code.
.venv/bin/python -m pip install simpleeval
sed -i "1i from simpleeval import simple_eval" app.py
sed -i 's/ eval(/ simple_eval(/' app.py
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
````
