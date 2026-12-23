# A Python variable is put into a system command

Tested on 2026-12-23 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
route size size
write shop/views.py <<'E'
import subprocess
from django.http import HttpResponse

def size(request):
    file = request.GET['file']
    return HttpResponse(subprocess.check_output(f"wc -c {file}", shell=True))
E
````

## 2. Attack it
````sh
start_django
# Ask for: manage.py; cat mysite/settings.py
page '/size?file=manage.py;+cat+mysite/settings.py' | grep '^SECRET_KEY = .django-' | sed 's/= .*/= (the secret key)/' | shows SECRET_KEY
````

The attack works:
````text
SECRET_KEY = (the secret key)
````

## 3. What Oopsdex finds
````text
shop/views.py:6
  return HttpResponse(subprocess.check_output(f"wc -c {file}", shell=True))
````

## 4. The safe code
````sh
sed -i 's/check_output(.*/check_output(["wc", "-c", file]))/' shop/views.py
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
