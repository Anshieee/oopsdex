# Test apps

These tests prove that the handbook is right. Each lab installs the **newest official
version** of a framework, as a new project gets it, and tries the handbook on that app.

**See the results: [what is proven](evidence/README.md).**

## What a test does

For an **error**, it:

1. causes the error on purpose,
2. checks that the real error appears and that `oopsdex explain` recognizes it,
3. applies the fix from the handbook,
4. checks that the error is gone.

For a **security check**, it:

1. adds the unsafe code and checks that the app works,
2. attacks it, and the attack must succeed,
3. checks that `oopsdex check` finds the code,
4. applies the fix from the handbook,
5. attacks it again. Now the attack must fail, the app must still work, and Oopsdex must
   not report the code anymore.

## Run them

You need Bash, [jq](https://jqlang.org), Go and the language of the lab. On Windows, use
WSL. The apps are created in a temporary folder.

```sh
labs/run.sh                          # every lab
labs/run.sh laravel                  # one lab
labs/run.sh laravel/missing-app-key  # one case
labs/run.sh --save laravel           # also update the evidence
```

To start with a newer version of a framework, delete `/tmp/oopsdex-labs` first.

## Add a case

Add one file to `labs/<lab>/cases/`. For an error:

```sh
entry=php/laravel/missing-app-key    # the handbook entry that it proves

cause() {                            # break the app
  sed -i 's/^APP_KEY=.*/APP_KEY=/' .env
}

try() {                              # must fail now, and work after the fix
  visit /
}

fix() {                              # the fix from the handbook
  php artisan key:generate
}
```

A security case has `unsafe`, `works`, `attack` and `safe` instead. `attack` succeeds only
if the attack worked. See
[security-sql-injection.sh](laravel/cases/security-sql-injection.sh).

- Each function starts in the folder of a fresh copy of the app. Files stay between
  the functions, variables and servers don't.
- Use the real framework and the real command. Don't print a fake error.
- Use the fix that the handbook gives. If it doesn't work, correct the handbook.
- Attack only the app of the test, on your own computer. An attack must be harmless.
- [`lib.sh`](lib.sh) has helpers like `write`, `serve`, `page` and `shows`.
