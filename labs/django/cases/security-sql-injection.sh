entry=security/python/sql-injection

unsafe() {
  add_users
  route users users
  write shop/views.py <<'E'
  from django.db import connection
  from django.http import JsonResponse

  def users(request):
      name = request.GET['name']
      with connection.cursor() as cursor:
          cursor.execute(f"SELECT username, email FROM auth_user WHERE username = '{name}'")
          return JsonResponse(dict(cursor.fetchall()))
E
}

works() {
  start_django
  page '/users?name=ana' | shows ana@example.com
}

attack() {
  start_django
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe() {
  sed -i 's/cursor.execute(.*/cursor.execute("SELECT username, email FROM auth_user WHERE username = %s", [name])/' shop/views.py
}

add_users() {
  .venv/bin/python manage.py shell -c "from django.contrib.auth.models import User
for name, mail in {'ana': 'ana', 'boss': 'secret-boss'}.items():
    User.objects.create_user(name, mail + '@example.com')"
}
