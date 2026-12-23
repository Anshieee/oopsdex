entry=python/module-not-found

cause() {
  route '' prices
  write shop/views.py <<'E'
  import yaml
  from django.http import JsonResponse

  def prices(request):
      return JsonResponse(yaml.safe_load('shoes: 50'))
E
}

try() {
  # Only the end of a long error, which names the module.
  .venv/bin/python manage.py check 2>&1 | tail -5
}

fix() {
  # The package has another name than the module.
  .venv/bin/python -m pip install PyYAML
}
