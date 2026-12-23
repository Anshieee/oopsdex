---
title: The database already has a row with this value
match:
  - 'SQLSTATE\[23000\]: Integrity constraint violation: 1062 Duplicate entry'
  - 'SQLSTATE\[23000\]: Integrity constraint violation: 19 UNIQUE constraint failed'
example:
  - 'SQLSTATE[23000]: Integrity constraint violation: 1062 Duplicate entry ''ana@example.com'' for key ''users.users_email_unique'''
  - 'SQLSTATE[23000]: Integrity constraint violation: 19 UNIQUE constraint failed: users.email'
links:
  - https://laravel.com/docs/validation#rule-unique
  - https://laravel.com/docs/eloquent#retrieving-or-creating-models
---

## Cause
The column may have each value only once, and the value in the error is already there.
Often a form was sent twice, or a seeder ran a second time.

## Fix
1. For a form, check it first. Then the user gets a message instead of an error:
   ```php
   $request->validate(['email' => ['required', 'email', 'unique:users']]);
   ```
   When you change an existing user, leave out their own row:
   `Rule::unique('users')->ignore($user)`
2. If the row may exist already, for example in a seeder, use it instead of making a
   new one:
   ```php
   User::firstOrCreate(['email' => $email], ['name' => $name, 'password' => $password]);
   ```
   `updateOrCreate` also changes the row that exists.
3. Two requests at the same moment can both pass the check. If that matters, catch
   `Illuminate\Database\UniqueConstraintViolationException`.

Don't remove the unique index to get past this. It protects your data.
