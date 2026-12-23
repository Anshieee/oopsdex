---
title: Laravel blocked filling a model field
match: 'to fillable property to allow mass assignment on \['
example: 'Add [title] to fillable property to allow mass assignment on [App\Models\Post].'
links: https://laravel.com/docs/eloquent#mass-assignment
---

## Cause
`create()`, `fill()` and `update()` only accept fields that the model allows.
This stops visitors from setting fields like `is_admin` through a form.

## Fix
1. Add the field to the model:
   `protected $fillable = ['title', 'body'];`
2. Pass only checked input to it: `Post::create($request->validated());`

Avoid `$guarded = []` together with `$request->all()`. Visitors could then set
every column.
