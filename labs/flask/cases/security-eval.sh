entry=security/python/eval

unsafe() {
  echo 'SECRET_KEY=only-for-the-server' >.env
  write app.py <<'E'
  from flask import Flask, request

  app = Flask(__name__)

  @app.get('/total')
  def total():
      total = eval(request.args['formula'])
      return f'Total: {total}'
E
}

works() {
  serve .venv/bin/python -m flask run --port "$PORT"
  page '/total?formula=3*(2%2B4)' | shows 'Total: 18'
}

attack() {
  serve .venv/bin/python -m flask run --port "$PORT"
  page '/total?formula=open(".env").read()' -g | shows only-for-the-server
}

safe() {
  # A library that doesn't run code.
  .venv/bin/python -m pip install simpleeval
  sed -i "1i from simpleeval import simple_eval" app.py
  sed -i 's/ eval(/ simple_eval(/' app.py
}
