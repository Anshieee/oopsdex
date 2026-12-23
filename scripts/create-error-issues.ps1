# Creates one "good first issue" on GitHub per error that the handbook misses.
#
# Run once, from the repo folder:
#   winget install GitHub.cli      (then reopen PowerShell)
#   gh auth login
#   powershell -ExecutionPolicy Bypass -File scripts\create-error-issues.ps1

$ErrorActionPreference = "Stop"

gh label create "new error" --color "D93F0B" --description "Add an error to the handbook" --force
gh label create "good first issue" --color "7057FF" --description "Good for newcomers" --force

# File to create in handbook/errors/ | the error message
$errors = @(
    @("php/laravel/class-not-found",            'Class "App\Models\Post" not found'),
    @("php/laravel/view-not-found",             'View [posts.index] not found.'),
    @("php/laravel/table-not-found",            "SQLSTATE[42S02]: Base table or view not found: 1146 Table 'app.posts' doesn't exist"),
    @("php/laravel/duplicate-entry",            "SQLSTATE[23000]: Integrity constraint violation: 1062 Duplicate entry"),
    @("php/laravel/unknown-database",           "SQLSTATE[HY000] [1049] Unknown database 'laravel'"),
    @("php/laravel/method-not-allowed",         "The GET method is not supported for route posts. Supported methods: POST."),
    @("php/call-to-member-function-on-null",    "Call to a member function name() on null"),
    @("php/maximum-execution-time-exceeded",    "Maximum execution time of 30 seconds exceeded"),
    @("php/headers-already-sent",               "Cannot modify header information - headers already sent by"),
    @("js/npm/missing-script",                  'npm error Missing script: "dev"'),
    @("js/npm/package-json-not-found",          "npm error enoent Could not read package.json"),
    @("js/npm/unsupported-engine",              "npm error code EBADENGINE"),
    @("js/node/import-outside-module",          "SyntaxError: Cannot use import statement outside a module"),
    @("js/cannot-read-properties-of-undefined", "TypeError: Cannot read properties of undefined (reading 'name')"),
    @("python/cannot-import-name",              "ImportError: cannot import name 'x' from 'y'"),
    @("python/inconsistent-tabs-and-spaces",    "TabError: inconsistent use of tabs and spaces in indentation"),
    @("python/address-already-in-use",          "OSError: [Errno 98] Address already in use"),
    @("go/nil-pointer-dereference",             "panic: runtime error: invalid memory address or nil pointer dereference"),
    @("go/assignment-to-nil-map",               "panic: assignment to entry in nil map"),
    @("go/import-cycle-not-allowed",            "import cycle not allowed"),
    @("git/divergent-branches",                 "fatal: Need to specify how to reconcile divergent branches."),
    @("git/push-rejected-fetch-first",          "! [rejected] main -> main (fetch first)"),
    @("git/src-refspec-does-not-match",         "error: src refspec main does not match any")
)

$bodyFile = New-TemporaryFile
foreach ($e in $errors) {
    $path = $e[0]; $message = $e[1]
    @"
Add this error to the handbook:

``````
$message
``````

**How to do it (no Go needed):** create ``handbook/errors/$path.md``. The steps are in [CONTRIBUTING.md](https://github.com/ultradevx/oopsdex/blob/main/CONTRIBUTING.md#adding-an-error).

Please only take this one if you have solved this error yourself or can try the fix. Comment below to claim it, so nobody else works on it at the same time.
"@ | Set-Content -Path $bodyFile -Encoding utf8
    Write-Host "Creating: $path"
    gh issue create --title "Add error: $path" --body-file $bodyFile --label "new error" --label "good first issue"
}
Remove-Item $bodyFile

Write-Host "Done."
