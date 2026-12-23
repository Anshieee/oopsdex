entry=python/circular-import

cause() {
  route '' home
  write shop/views.py <<'E'
  from django.http import HttpResponse
  from shop.orders import total

  def home(request):
      return HttpResponse(f'Two shoes: {total(2)}')
E
  write shop/orders.py <<'E'
  from shop.prices import price

  DISCOUNT = 5

  def total(count):
      return price() * count
E
  write shop/prices.py <<'E'
  from shop.orders import DISCOUNT

  def price():
      return 50 - DISCOUNT
E
}

try() {
  # Only the end of a long error, which names the files.
  .venv/bin/python manage.py check 2>&1 | tail -3
}

fix() {
  # What both files need moves into a third file.
  echo 'DISCOUNT = 5' > shop/discounts.py
  sed -i '/^DISCOUNT/d' shop/orders.py
  sed -i 's/^from shop.orders/from shop.discounts/' shop/prices.py
}
