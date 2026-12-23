# Flask's debug mode is switched on in the code

Tested on 2026-12-23 with Flask 3.1.3, PyYAML 6.0.5, gunicorn 27.0.1, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write app.py <<'E'
import os
from flask import Flask

app = Flask(__name__)

@app.get('/')
def home():
    return 'Welcome'

@app.get('/pay')
def pay():
    url = 'https://internal-payments.example.com'  # only for developers
    raise Exception('The payment failed')

if __name__ == '__main__':
    app.run(port=int(os.environ['PORT']), debug=True)
E
echo '.venv/bin/python app.py' > start.sh
````

## 2. Attack it
````sh
serve bash start.sh
# The error page shows our source code to every visitor.
page /pay | grep -o 'internal-payments.example.com' | head -1 | shows internal-payments
````

The attack works:
````text
internal-payments.example.com
````

## 3. What Oopsdex finds
````text
app.py:16
  app.run(port=int(os.environ['PORT']), debug=True)
````

## 4. The safe code
````sh
sed -i 's/, debug=True//' app.py
# Online, use a production server.
echo '.venv/bin/python -m gunicorn --bind "127.0.0.1:$PORT" app:app' > start.sh
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
