# A Python page prints a variable without escaping it

Tested on 2026-12-23 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
route search search
write shop/views.py <<'E'
from django.shortcuts import render

def search(request):
    return render(request, 'search.html', {'q': request.GET['q']})
E
mkdir shop/templates
echo '<p>You searched for: {{ q|safe }}</p>' > shop/templates/search.html
````

## 2. Attack it
````sh
start_django
page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
<p>You searched for: <script>steal()</script></p>
````

## 3. What Oopsdex finds
````text
shop/templates/search.html:1
  <p>You searched for: {{ q|safe }}</p>
````

## 4. The safe code
````sh
echo '<p>You searched for: {{ q }}</p>' > shop/templates/search.html
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
````
