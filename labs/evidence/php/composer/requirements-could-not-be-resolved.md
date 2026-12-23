# Composer can't find versions that work together

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A version that doesn't work with this version of Laravel.
sed -i 's|"require": {|"require": {\n        "psr/log": "^1.0",|' composer.json
````

## 2. Run the app
````sh
composer update psr/log --no-ansi --no-scripts --dry-run
````

It fails with the real error:
````text
Loading composer repositories with package information
Updating dependencies
Your requirements could not be resolved to an installable set of packages.
  Problem 1
    - Root composer.json requires psr/log ^1.0, found psr/log[1.0.0, ..., 1.1.4] but these were not loaded, likely because it conflicts with another require.
  Problem 2
    - laravel/framework is locked to version v13.49.0 and an update of this package was not requested.
    - laravel/framework v13.49.0 requires psr/log ^1.0 || ^2.0 || ^3.0 -> found psr/log[1.0.0, ..., 1.1.4, 2.0.0, 3.0.0, 3.0.1, 3.0.2] but these were not loaded, likely because it conflicts with another require.
  Problem 3
    - laravel/pail is locked to version v1.3.0 and an update of this package was not requested.
    - laravel/framework v13.49.0 requires psr/log ^1.0 || ^2.0 || ^3.0 -> found psr/log[1.0.0, ..., 1.1.4, 2.0.0, 3.0.0, 3.0.1, 3.0.2] but these were not loaded, likely because it conflicts with another require.
    - laravel/pail v1.3.0 requires illuminate/console ^12.0|^13.0 -> satisfiable by laravel/framework[v13.49.0].
Use the option --with-all-dependencies (-W) to allow upgrades, downgrades and removals for packages currently locked to specific versions.
````

## 3. What Oopsdex says
````text
❌ Composer can't find versions that work together
   Your requirements could not be resolved to an installable set of packages.
````

## 4. Apply the fix
````sh
composer why-not psr/log 1.0 || true
sed -i 's|"psr/log": "^1.0"|"psr/log": "^3.0"|' composer.json
````

## 5. Run it again
The error is gone:
````text
Loading composer repositories with package information
Updating dependencies
Nothing to modify in lock file
Installing dependencies from lock file (including require-dev)
Nothing to install, update or remove
80 packages you are using are looking for funding.
Use the `composer fund` command to find out more!
No security vulnerability advisories found.
````
