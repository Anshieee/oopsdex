entry=security/python/flask-debug-mode-on

unsafe() {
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
}

works() {
  serve bash start.sh
  page / | shows Welcome
}

attack() {
  serve bash start.sh
  # The error page shows our source code to every visitor.
  page /pay | grep -o 'internal-payments.example.com' | head -1 | shows internal-payments
}

safe() {
  sed -i 's/, debug=True//' app.py
  # Online, use a production server.
  echo '.venv/bin/python -m gunicorn --bind "127.0.0.1:$PORT" app:app' > start.sh
}
