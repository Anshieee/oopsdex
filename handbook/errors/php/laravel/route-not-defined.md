---
title: A named route doesn't exist
match: 'Route \[[^\]]+\] not defined'
example: 'local.ERROR: Route [login] not defined. {"exception":"[object] (Symfony\\Component\\Routing\\Exception\\RouteNotFoundException(code: 0)'
links: https://laravel.com/docs/routing#named-routes
---

## Cause
Something called `route('name')`, but no route has that name.

If the name is `login`, the usual reason is a visitor who isn't logged in: the
`auth` middleware tries to send them to a route called `login`, and an API
project often has none.

## Fix
1. See which names exist: `php artisan route:list`
2. Add the name to the route:
   `Route::get('/login', ...)->name('login');`
3. For an API, send the header `Accept: application/json` with the request.
   Laravel then answers 401 instead of redirecting.
4. If the route has the name already: `php artisan route:clear`
