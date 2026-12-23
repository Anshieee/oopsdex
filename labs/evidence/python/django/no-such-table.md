# Django can't find a database table

Tested on 2026-12-23 with Django 6.1.4, Python 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
start_django
# Django's error page is very long, so this prints only the error from the log.
page / --fail-with-body -o page.html || { grep '^django' server.log | tail -1; return 1; }
cat page.html
````

It fails with the real error:
````text
curl: (22) The requested URL returned error: 500
django.db.utils.OperationalError: no such table: shop_order
````

## 3. What Oopsdex says
````text
❌ Django can't find a database table
   django.db.utils.OperationalError: no such table: shop_order
````

## 4. Apply the fix
````sh
.venv/bin/python manage.py makemigrations
.venv/bin/python manage.py migrate
````

## 5. Run it again
The error is gone:
````text
Orders: 0
````
