entry=security/python/shell-command

unsafe() {
  route size size
  write shop/views.py <<'E'
  import subprocess
  from django.http import HttpResponse

  def size(request):
      file = request.GET['file']
      return HttpResponse(subprocess.check_output(f"wc -c {file}", shell=True))
E
}

works() {
  start_django
  page '/size?file=manage.py' | shows manage.py
}

attack() {
  start_django
  # Ask for: manage.py; cat mysite/settings.py
  page '/size?file=manage.py;+cat+mysite/settings.py' | grep '^SECRET_KEY = .django-' | sed 's/= .*/= (the secret key)/' | shows SECRET_KEY
}

safe() {
  sed -i 's/check_output(.*/check_output(["wc", "-c", file]))/' shop/views.py
}
