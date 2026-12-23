entry=security/python/unescaped-output

unsafe() {
  route search search
  write shop/views.py <<'E'
  from django.shortcuts import render

  def search(request):
      return render(request, 'search.html', {'q': request.GET['q']})
E
  mkdir shop/templates
  echo '<p>You searched for: {{ q|safe }}</p>' > shop/templates/search.html
}

works() {
  start_django
  page '/search?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  start_django
  page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe() {
  echo '<p>You searched for: {{ q }}</p>' > shop/templates/search.html
}
