# What is proven

Each evidence page shows the commands, the real output and the versions of a test on a
real app. "Not tested yet" means that the entry comes from experience or the official
docs. This file is written by `labs/index.sh`.

## Errors

| | Entry | Problem |
| --- | --- | --- |
| Not tested yet | docker/cannot-connect-to-daemon | Docker isn't running, or you may not use it |
| Not tested yet | docker/port-already-allocated | Another container or program already uses this port |
| Not tested yet | docker/pull-rate-limit | Docker Hub's download limit is reached |
| Not tested yet | dotnet/null-reference | .NET code uses an object that is null |
| ✓ [Evidence](git/divergent-branches.md) | git/divergent-branches | Git doesn't know how to combine your commits with the new ones |
| Not tested yet | git/local-changes-overwritten | Git stopped, because it would overwrite your uncommitted changes |
| Not tested yet | git/permission-denied-publickey | The Git server doesn't accept your SSH key |
| Not tested yet | git/push-rejected-fetch-first | Git won't push because the server has commits you don't have |
| Not tested yet | git/unrelated-histories | Git won't join two projects that started separately |
| Not tested yet | go/all-goroutines-asleep | Every goroutine waits, so the Go program can never go on |
| ✓ [Evidence](go/imported-and-not-used.md) | go/imported-and-not-used | A Go file imports a package that it doesn't use |
| ✓ [Evidence](go/missing-go-sum-entry.md) | go/missing-go-sum-entry | go.sum doesn't list a package you use |
| Not tested yet | http/404-not-found | The server has nothing at this address (404) |
| Not tested yet | java/null-pointer | Java code uses an object that is null |
| Not tested yet | js/assignment-to-constant | JavaScript cannot reassign a const variable |
| Not tested yet | js/blocked-by-cors | The browser blocks a request to another address (CORS) |
| ✓ [Evidence](js/cannot-read-properties-of-undefined.md) | js/cannot-read-properties-of-undefined | JavaScript code uses a value that isn't there |
| ✓ [Evidence](js/json-unexpected-token.md) | js/json-unexpected-token | JavaScript got an HTML page and not JSON |
| ✓ [Evidence](js/node/address-already-in-use.md) | js/node/address-already-in-use | The port is already used by another program |
| ✓ [Evidence](js/node/cannot-find-module.md) | js/node/cannot-find-module | Node.js can't find a package or file |
| Not tested yet | js/node/headers-already-sent | Node.js already sent the HTTP response headers |
| ✓ [Evidence](js/node/heap-out-of-memory.md) | js/node/heap-out-of-memory | Node.js ran out of memory |
| ✓ [Evidence](js/node/import-outside-module.md) | js/node/import-outside-module | A file uses import, but Node.js doesn't read it as a module |
| ✓ [Evidence](js/node/openssl-unsupported.md) | js/node/openssl-unsupported | An old build tool doesn't work with this Node.js version |
| Not tested yet | js/node/require-in-module | A file uses require, but Node.js reads it as an ES module |
| ✓ [Evidence](js/npm/ci-needs-lock-file.md) | js/npm/ci-needs-lock-file | npm ci needs a package-lock.json |
| ✓ [Evidence](js/npm/eacces-permission-denied.md) | js/npm/eacces-permission-denied | npm isn't allowed to write to a folder |
| ✓ [Evidence](js/npm/eresolve.md) | js/npm/eresolve | npm packages need different versions of the same package |
| ✓ [Evidence](js/react/hydration-failed.md) | js/react/hydration-failed | React's first render differs from the HTML of the server |
| ✓ [Evidence](js/react/too-many-re-renders.md) | js/react/too-many-re-renders | A React component changes its state on every render |
| Not tested yet | js/typescript/cannot-find-module | TypeScript cannot resolve an imported module |
| ✓ [Evidence](php/allowed-memory-size-exhausted.md) | php/allowed-memory-size-exhausted | PHP used all the memory it is allowed |
| ✓ [Evidence](php/composer/requirements-could-not-be-resolved.md) | php/composer/requirements-could-not-be-resolved | Composer can't find versions that work together |
| ✓ [Evidence](php/could-not-find-driver.md) | php/could-not-find-driver | PHP is missing the database extension |
| ✓ [Evidence](php/headers-already-sent.md) | php/headers-already-sent | PHP printed something before it sent the headers |
| ✓ [Evidence](php/laravel/class-not-found.md) | php/laravel/class-not-found | PHP can't find a class that the code uses |
| ✓ [Evidence](php/laravel/csrf-token-mismatch.md) | php/laravel/csrf-token-mismatch | Laravel didn't get a valid CSRF token |
| ✓ [Evidence](php/laravel/mass-assignment.md) | php/laravel/mass-assignment | Laravel blocked filling a model field |
| ✓ [Evidence](php/laravel/missing-app-key.md) | php/laravel/missing-app-key | Laravel has no application key |
| ✓ [Evidence](php/laravel/route-not-defined.md) | php/laravel/route-not-defined | A named route doesn't exist |
| ✓ [Evidence](php/laravel/sqlstate-1045-access-denied.md) | php/laravel/sqlstate-1045-access-denied | The database rejected the username or password |
| ✓ [Evidence](php/laravel/sqlstate-1062-duplicate-entry.md) | php/laravel/sqlstate-1062-duplicate-entry | The database already has a row with this value |
| ✓ [Evidence](php/laravel/sqlstate-2002-connection-refused.md) | php/laravel/sqlstate-2002-connection-refused | Laravel can't reach the database server |
| ✓ [Evidence](php/laravel/storage-not-writable.md) | php/laravel/storage-not-writable | Laravel isn't allowed to write its log file |
| ✓ [Evidence](php/laravel/table-not-found.md) | php/laravel/table-not-found | Laravel can't find a database table |
| ✓ [Evidence](php/laravel/target-class-does-not-exist.md) | php/laravel/target-class-does-not-exist | Laravel can't find a class it needs to create |
| ✓ [Evidence](php/laravel/vite-manifest-not-found.md) | php/laravel/vite-manifest-not-found | Laravel can't find the built CSS and JavaScript |
| Not tested yet | php/undefined-array-key | PHP can't find this key in the array |
| Not tested yet | postgres/password-authentication-failed | PostgreSQL rejected the username or password |
| ✓ [Evidence](python/circular-import.md) | python/circular-import | Two Python files import each other |
| ✓ [Evidence](python/django/disallowed-host.md) | python/django/disallowed-host | Django doesn't accept this host name |
| ✓ [Evidence](python/django/no-such-table.md) | python/django/no-such-table | Django can't find a database table |
| Not tested yet | python/expected-indented-block | Python expects spaces at the start of a line |
| ✓ [Evidence](python/externally-managed-environment.md) | python/externally-managed-environment | pip may not change the system's Python |
| Not tested yet | python/invalid-literal-for-int | Python can't turn this text into a whole number |
| ✓ [Evidence](python/module-not-found.md) | python/module-not-found | Python can't find a package |
| Not tested yet | python/none-not-subscriptable | Python tried to index a None value |
| Not tested yet | python/recursion-depth | A Python function calls itself too many times |
| ✓ [Evidence](rust/already-borrowed-as-immutable.md) | rust/already-borrowed-as-immutable | Rust code changes a value that is still borrowed |
| Not tested yet | rust/borrow-of-moved-value | Rust value was used after it was moved |

## Security checks

| | Check | Problem |
| --- | --- | --- |
| ✓ [Evidence](security/go/file-path-from-request.md) | go/file-path-from-request | A visitor may be able to choose which file Go opens |
| ✓ [Evidence](security/go/shell-command.md) | go/shell-command | A Go variable is put into a shell command |
| ✓ [Evidence](security/go/sql-injection.md) | go/sql-injection | A Go variable is put directly into an SQL query |
| ✓ [Evidence](security/go/tls-check-off.md) | go/tls-check-off | Go doesn't check who it is talking to |
| ✓ [Evidence](security/go/unescaped-output.md) | go/unescaped-output | Go prints a variable as HTML without escaping it (XSS) |
| ✓ [Evidence](security/js/node/address-from-request.md) | js/node/address-from-request | A visitor may choose which address Node.js opens (SSRF) |
| ✓ [Evidence](security/js/node/database-filter-from-request.md) | js/node/database-filter-from-request | A visitor may be able to change a MongoDB filter (NoSQL injection) |
| ✓ [Evidence](security/js/node/eval.md) | js/node/eval | Text is run as JavaScript code |
| ✓ [Evidence](security/js/node/file-path-from-request.md) | js/node/file-path-from-request | A visitor may be able to choose which file Node.js opens |
| ✓ [Evidence](security/js/node/login-token-not-checked.md) | js/node/login-token-not-checked | Node.js reads a login token without checking its signature |
| ✓ [Evidence](security/js/node/shell-command.md) | js/node/shell-command | A JavaScript variable is put into a system command |
| ✓ [Evidence](security/js/node/sql-injection.md) | js/node/sql-injection | A JavaScript variable is put directly into an SQL query |
| ✓ [Evidence](security/js/node/tls-check-off.md) | js/node/tls-check-off | Node.js doesn't check who it is talking to |
| ✓ [Evidence](security/js/predictable-token.md) | js/predictable-token | JavaScript makes a password or token with Math.random |
| ✓ [Evidence](security/js/react/unescaped-html.md) | js/react/unescaped-html | A React component prints HTML without escaping it (XSS) |
| ✓ [Evidence](security/php/laravel/debug-mode-on.md) | php/laravel/debug-mode-on | Laravel's debug mode is switched on in the code |
| ✓ [Evidence](security/php/laravel/mass-assignment.md) | php/laravel/mass-assignment | Visitors may be able to set every field of a model |
| ✓ [Evidence](security/php/laravel/unescaped-output.md) | php/laravel/unescaped-output | A Blade page prints a variable without escaping it (XSS) |
| ✓ [Evidence](security/php/redirect-from-request.md) | php/redirect-from-request | PHP sends people to an address from the request |
| ✓ [Evidence](security/php/shell-command.md) | php/shell-command | A PHP variable is put into a system command |
| ✓ [Evidence](security/php/sql-injection.md) | php/sql-injection | A variable is put directly into an SQL query |
| ✓ [Evidence](security/php/unescaped-output.md) | php/unescaped-output | A PHP page prints a visitor's input without escaping it (XSS) |
| ✓ [Evidence](security/php/upload-keeps-name.md) | php/upload-keeps-name | PHP saves an uploaded file under the name from the visitor |
| ✓ [Evidence](security/python/django/csrf-exempt.md) | python/django/csrf-exempt | A Django view accepts forms sent from other websites |
| ✓ [Evidence](security/python/django/debug-mode-on.md) | python/django/debug-mode-on | Django's debug mode is switched on in the code |
| ✓ [Evidence](security/python/eval.md) | python/eval | Text is run as Python code |
| ✓ [Evidence](security/python/flask-debug-mode-on.md) | python/flask-debug-mode-on | Flask's debug mode is switched on in the code |
| ✓ [Evidence](security/python/shell-command.md) | python/shell-command | A Python variable is put into a system command |
| ✓ [Evidence](security/python/sql-injection.md) | python/sql-injection | A Python variable is put directly into an SQL query |
| ✓ [Evidence](security/python/unescaped-output.md) | python/unescaped-output | A Python page prints a variable without escaping it (XSS) |
| ✓ [Evidence](security/python/unsafe-yaml-load.md) | python/unsafe-yaml-load | Python loads YAML in a way that can run code |
| ✓ [Evidence](security/rust/cors-allows-every-website.md) | rust/cors-allows-every-website | Every website may use this Rust API from a browser |
| ✓ [Evidence](security/rust/shell-command.md) | rust/shell-command | Rust runs a command through a shell |
| ✓ [Evidence](security/rust/sql-injection.md) | rust/sql-injection | A Rust variable is put directly into an SQL query |
| ✓ [Evidence](security/rust/tls-check-off.md) | rust/tls-check-off | Rust doesn't check who it is talking to |
| ✓ [Evidence](security/rust/unchecked-access.md) | rust/unchecked-access | Rust code skips a safety check |
| Not tested yet | secrets/ai-service-key | A key for OpenAI or Anthropic is in the code |
| Not tested yet | secrets/aws-access-key | An AWS access key is in the code |
| Not tested yet | secrets/github-token | A GitHub token is in the code |
| Not tested yet | secrets/key-in-code | A secret key is written in the code |
| Not tested yet | secrets/login-token-secret | The secret for login tokens is written in the code |
| Not tested yet | secrets/password-in-address | The address of a database contains its password |
| Not tested yet | secrets/password-in-code | A password is written in the code |
| Not tested yet | secrets/password-in-dockerfile | A password is written into a Docker image |
| Not tested yet | secrets/private-key | A private key is in the project |
| Not tested yet | secrets/settings-file-in-git | Git doesn't ignore a settings file with secrets |
| Not tested yet | secrets/stripe-live-key | A secret Stripe key is in the code |
