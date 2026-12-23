entry=security/python/django/debug-mode-on

unsafe() {
  # A new project already has DEBUG = True, so only add a page that fails.
  write shop/views.py <<'E'
  from django.http import HttpResponse

  def home(request):
      return HttpResponse('Welcome')

  def pay(request):
      url = 'https://internal-payments.example.com'  # only for developers
      raise Exception('The payment failed')
E
  write mysite/urls.py <<'E'
  from django.urls import path
  from shop import views

  urlpatterns = [path('', views.home), path('pay', views.pay)]
E
}

works() {
  start_django
  page / | shows Welcome
}

attack() {
  start_django
  # The error page shows our source code to every visitor.
  page /pay | grep -o 'internal-payments.example.com' | head -1 | shows internal-payments
}

safe() {
  sed -i 's/^DEBUG = .*/DEBUG = os.environ.get("DJANGO_DEBUG") == "1"/' mysite/settings.py
  sed -i 's/^from pathlib import Path/import os\n&/' mysite/settings.py
  sed -i 's/^ALLOWED_HOSTS = .*/ALLOWED_HOSTS = ["127.0.0.1"]/' mysite/settings.py
  # This fails while there is more to do before going online, like real email.
  .venv/bin/python manage.py check --deploy || true
}
