entry=python/django/no-such-table

cause() {
  route '' orders
  write shop/models.py <<'E'
  from django.db import models

  class Order(models.Model):
      name = models.CharField(max_length=50)
E
  write shop/views.py <<'E'
  from django.http import HttpResponse
  from shop.models import Order

  def orders(request):
      return HttpResponse(f'Orders: {Order.objects.count()}')
E
}

try() {
  start_django
  # Django's error page is very long, so this prints only the error from the log.
  page / --fail-with-body -o page.html || { grep '^django' server.log | tail -1; return 1; }
  cat page.html
}

fix() {
  .venv/bin/python manage.py makemigrations
  .venv/bin/python manage.py migrate
}
