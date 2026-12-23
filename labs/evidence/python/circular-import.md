# Two Python files import each other

Tested on 2026-12-23 with Django 6.1.4, Python 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
route '' home
write shop/views.py <<'E'
from django.http import HttpResponse
from shop.orders import total

def home(request):
    return HttpResponse(f'Two shoes: {total(2)}')
E
write shop/orders.py <<'E'
from shop.prices import price

DISCOUNT = 5

def total(count):
    return price() * count
E
write shop/prices.py <<'E'
from shop.orders import DISCOUNT

def price():
    return 50 - DISCOUNT
E
````

## 2. Run the app
````sh
# Only the end of a long error, which names the files.
.venv/bin/python manage.py check 2>&1 | tail -3
````

It fails with the real error:
````text
  File "/app/shop/prices.py", line 1, in <module>
    from shop.orders import DISCOUNT
ImportError: cannot import name 'DISCOUNT' from partially initialized module 'shop.orders' (most likely due to a circular import) (/app/shop/orders.py)
````

## 3. What Oopsdex says
````text
❌ Two Python files import each other
   ImportError: cannot import name 'DISCOUNT' from partially initialized module 'shop.orders' (most likely due to a circular import) (/app/shop/orders.py)
````

## 4. Apply the fix
````sh
# What both files need moves into a third file.
echo 'DISCOUNT = 5' > shop/discounts.py
sed -i '/^DISCOUNT/d' shop/orders.py
sed -i 's/^from shop.orders/from shop.discounts/' shop/prices.py
````

## 5. Run it again
The error is gone:
````text
System check identified no issues (0 silenced).
````
