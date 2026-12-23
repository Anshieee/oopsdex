# A Django view accepts forms sent from other websites

Tested on 2026-12-23 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
route email email
write shop/views.py <<'E'
from django.http import HttpResponse
from django.shortcuts import render
from django.views.decorators.csrf import csrf_exempt

@csrf_exempt
def email(request):
    if request.method == 'POST':
        return HttpResponse('Your new email address: ' + request.POST['email'])
    return render(request, 'email.html')
E
write shop/templates/email.html <<'E'
<form method="post">
  <input name="email">
</form>
E
````

## 2. Attack it
````sh
start_django
# What a browser sends when a form on another website points to our app.
page /email --fail -H 'Origin: https://evil.example.com' -d email=eve@example.com |
  shows 'Your new email address: eve@example.com'
````

The attack works:
````text
Your new email address: eve@example.com
````

## 3. What Oopsdex finds
````text
shop/views.py:5
  @csrf_exempt
````

## 4. The safe code
````sh
sed -i '/^@csrf_exempt/d' shop/views.py
sed -i 's/<form.*/&\n  {% csrf_token %}/' shop/templates/email.html
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
curl: (22) The requested URL returned error: 403
````
