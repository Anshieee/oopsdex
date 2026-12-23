---
title: Composer can't find versions that work together
match: 'Your requirements could not be resolved to an installable set of packages'
example: 'Your requirements could not be resolved to an installable set of packages.'
links: https://getcomposer.org/doc/articles/troubleshooting.md
---

## Cause
Two requirements contradict each other. The `Problem 1` lines below the error
say which. Most often your PHP version is too old or too new for a package, or a
PHP extension is missing.

## Fix
1. Read the `Problem` lines:
   - `requires php ^8.2 but your php version (8.1.0)`: switch to that PHP
     version, or use an older version of the package.
   - `requires PHP extension ext-intl`: install that extension.
2. Ask what blocks a package: `composer why-not vendor/package 2.0`
3. If other packages have to move too:
   `composer require vendor/package --with-all-dependencies`

`--ignore-platform-reqs` only hides the problem. The code can still crash on
the wrong PHP version.
