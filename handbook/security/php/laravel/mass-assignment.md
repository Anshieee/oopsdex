---
title: Visitors may be able to set every field of a model
files: '*.php'
match:
  - '\$guarded\s*=\s*(\[\s*\]|array\(\s*\)|false)'
  - '(create|update|fill|forceFill|insert)\(\s*\$request->all\(\)'
  - '(create|update|fill|forceFill|insert)\(\s*request\(\)->all\(\)'
unsafe:
  - 'protected $guarded = [];'
  - 'User::create($request->all());'
  - '$user->update(request()->all());'
safe:
  - 'protected $guarded = [''id'', ''is_admin''];'
  - 'User::create($request->validated());'
  - '$user->update($request->only(''name'', ''email''));'
links: https://laravel.com/docs/eloquent#mass-assignment
---

## Risk
A visitor can add fields to a form that you didn't expect, like `is_admin=1` or
`user_id=7`, and the model saves them.

## Fix
1. Only pass input that you checked: `User::create($request->validated())`
2. List the allowed fields in the model, instead of an empty `$guarded`:
   `protected $fillable = ['name', 'email'];`
