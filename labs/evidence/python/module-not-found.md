# Python can't find a package

Tested on 2026-12-23 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
route '' prices
write shop/views.py <<'E'
import yaml
from django.http import JsonResponse

def prices(request):
    return JsonResponse(yaml.safe_load('shoes: 50'))
E
````

## 2. Run the app
````sh
# Only the end of a long error, which names the module.
.venv/bin/python manage.py check 2>&1 | tail -5
````

It fails with the real error:
````text
  File "/app/mysite/urls.py", line 2, in <module>
    from shop import views
  File "/app/shop/views.py", line 1, in <module>
    import yaml
ModuleNotFoundError: No module named 'yaml'
````

## 3. What Oopsdex says
````text
❌ Python can't find a package
   ModuleNotFoundError: No module named 'yaml'
````

## 4. Apply the fix
````sh
# The package has another name than the module.
.venv/bin/python -m pip install PyYAML
````

## 5. Run it again
The error is gone:
````text
System check identified no issues (0 silenced).
````
