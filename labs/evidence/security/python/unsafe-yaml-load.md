# Python loads YAML in a way that can run code

Tested on 2026-12-23 with Flask 3.1.3, PyYAML 6.0.5, gunicorn 27.0.1, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'SECRET_KEY=only-for-the-server' > .env
write app.py <<'E'
import yaml
from flask import Flask, request

app = Flask(__name__)

@app.post('/prices')
def prices():
    prices = yaml.load(request.get_data(), Loader=yaml.Loader)
    return f"Shoes: {prices['shoes']}"
E
````

## 2. Attack it
````sh
serve .venv/bin/python -m flask run --port "$PORT"
# This YAML runs a command on the server.
page /prices -d 'shoes: !!python/object/apply:subprocess.getoutput ["cat .env"]' | shows SECRET_KEY
````

The attack works:
````text
Shoes: SECRET_KEY=only-for-the-server
````

## 3. What Oopsdex finds
````text
app.py:8
  prices = yaml.load(request.get_data(), Loader=yaml.Loader)
````

## 4. The safe code
````sh
sed -i 's/yaml.load(.*/yaml.safe_load(request.get_data())/' app.py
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
