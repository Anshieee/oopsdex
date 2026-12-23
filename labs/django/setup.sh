# The newest Django, exactly as a new project gets it, with an SQLite database.
export PIP_DISABLE_PIP_VERSION_CHECK=1

setup() {
  python3 -m venv .venv
  .venv/bin/python -m pip install Django
  .venv/bin/python -m django startproject mysite .
  .venv/bin/python manage.py startapp shop
  sed -i "s/^INSTALLED_APPS = \[/&\n    'shop',/" mysite/settings.py
  .venv/bin/python manage.py migrate
}

versions() {
  echo "Django $(.venv/bin/python -m django --version)"
  .venv/bin/python --version
}

# Every case has a copy of the app. "source .venv/bin/activate" and the other
# scripts in .venv/bin still use the original, so always call .venv/bin/python.
start_django() {
  serve .venv/bin/python manage.py runserver --noreload "127.0.0.1:$PORT"
}

# route <path> <view> opens a view of shop/views.py on this path.
route() {
  write mysite/urls.py <<E
  from django.urls import path
  from shop import views

  urlpatterns = [path('$1', views.$2)]
E
}

# system_python prints the Python that belongs to Ubuntu or Debian. It isn't always
# /usr/bin/python3, because that can point to another version.
system_python() {
  local python
  for python in /usr/bin/python3 /usr/bin/python3.[0-9][0-9]; do
    if [ -x "$python" ] && "$python" - 2>/dev/null <<'E'
import ensurepip, os, pip, sysconfig, venv
assert os.path.exists(sysconfig.get_path('stdlib') + '/EXTERNALLY-MANAGED')
E
    then echo "$python"; return; fi
  done
  echo "This case needs Ubuntu or Debian, with: sudo apt install python3-pip python3-venv" >&2
  return 1
}
