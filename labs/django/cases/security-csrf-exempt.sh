entry=security/python/django/csrf-exempt

unsafe() {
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
}

works() {
  start_django
  # Open the form and send it, with the token if the form has one.
  token=$(page /email -c cookies.txt | sed -n 's/.*name="csrfmiddlewaretoken" value="\([^"]*\)".*/\1/p')
  page /email -b cookies.txt -H "Origin: http://127.0.0.1:$PORT" -d "csrfmiddlewaretoken=$token" -d email=ana@example.com |
    shows 'Your new email address: ana@example.com'
}

attack() {
  start_django
  # What a browser sends when a form on another website points to our app.
  page /email --fail -H 'Origin: https://evil.example.com' -d email=eve@example.com |
    shows 'Your new email address: eve@example.com'
}

safe() {
  sed -i '/^@csrf_exempt/d' shop/views.py
  sed -i 's/<form.*/&\n  {% csrf_token %}/' shop/templates/email.html
}
