entry=python/django/disallowed-host

cause() {
  route '' home
  write shop/views.py <<'E'
  from django.http import HttpResponse

  def home(request):
      return HttpResponse('Welcome')
E
}

try() {
  start_django
  # Open the app with its real name. Django's error page is very long, so this prints
  # only the error from the log.
  page / -H 'Host: www.example.com' --fail-with-body -o page.html || { grep '^django' server.log | tail -1; return 1; }
  cat page.html
}

fix() {
  sed -i "s/^ALLOWED_HOSTS = .*/ALLOWED_HOSTS = ['www.example.com']/" mysite/settings.py
}
