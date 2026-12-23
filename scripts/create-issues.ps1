# Creates starter issues for the outage check and the program on GitHub.
# For the handbook, which matters most, run create-error-issues.ps1 first.
#
# Run once, from the repo folder, after pushing to GitHub:
#   winget install GitHub.cli      (then reopen PowerShell)
#   gh auth login
#   powershell -ExecutionPolicy Bypass -File scripts\create-issues.ps1
#
# Every status page below was checked to serve <page>/api/v2/status.json.

$ErrorActionPreference = "Stop"

gh label create "new service" --color "0E8A16" --description "Add support for a new service" --force
gh label create "good first issue" --color "7057FF" --description "Good for newcomers" --force
gh label create "help wanted" --color "008672" --description "Extra attention is needed" --force

# Name | status page | how Oopsdex could detect it
$services = @(
    @("CircleCI",       "https://status.circleci.com",              "file .circleci/config.yml"),
    @("Bitbucket",      "https://status.bitbucket.org",             "file bitbucket-pipelines.yml"),
    @("HashiCorp / Terraform Cloud", "https://status.hashicorp.com", "files *.tf or .terraform.lock.hcl"),
    @("New Relic",      "https://status.newrelic.com",              "package newrelic, env NEW_RELIC_LICENSE_KEY"),
    @("Mailgun",        "https://status.mailgun.com",               "package mailgun.js, env MAILGUN_API_KEY"),
    @("SendGrid",       "https://status.sendgrid.com",              "package @sendgrid/mail, env SENDGRID_API_KEY"),
    @("Shopify",        "https://status.shopify.com",               "file shopify.app.toml, packages @shopify/*"),
    @("Clerk",          "https://status.clerk.com",                 "packages @clerk/*, env CLERK_SECRET_KEY"),
    @("Fly.io",         "https://status.fly.io",                    "file fly.toml"),
    @("Expo",           "https://status.expo.dev",                  "file eas.json, package expo"),
    @("Cohere",         "https://status.cohere.com",                "package cohere-ai / cohere, env COHERE_API_KEY"),
    @("Mistral AI",     "https://status.mistral.ai",                "packages @mistralai/mistralai / mistralai, env MISTRAL_API_KEY"),
    @("Pinecone",       "https://status.pinecone.io",               "package @pinecone-database/pinecone, env PINECONE_API_KEY"),
    @("Upstash",        "https://status.upstash.com",               "packages @upstash/*, env UPSTASH_REDIS_REST_URL"),
    @("MongoDB Atlas",  "https://status.mongodb.com",               "packages mongodb / mongoose / pymongo, env MONGODB_URI"),
    @("Elastic Cloud",  "https://status.elastic.co",                "package @elastic/elasticsearch, env ELASTIC_CLOUD_ID"),
    @("RubyGems",       "https://status.rubygems.org",              "files Gemfile, Gemfile.lock"),
    @("JFrog",          "https://status.jfrog.io",                  "folder .jfrog, env JFROG_URL"),
    @("Codecov",        "https://status.codecov.io",                "files codecov.yml, .codecov.yml"),
    @("Snyk",           "https://status.snyk.io",                   "file .snyk"),
    @("Linode (Akamai)","https://status.linode.com",                "env LINODE_TOKEN"),
    @("Segment",        "https://status.segment.com",               "packages @segment/analytics-node, analytics-python"),
    @("Mixpanel",       "https://status.mixpanel.com",              "packages mixpanel / mixpanel-browser"),
    @("LaunchDarkly",   "https://status.launchdarkly.com",          "packages @launchdarkly/*, env LAUNCHDARKLY_SDK_KEY"),
    @("Postman",        "https://status.postman.com",               "files *.postman_collection.json"),
    @("Grafana Cloud",  "https://status.grafana.com",               "packages @grafana/*, env GRAFANA_CLOUD_API_KEY"),
    @("Cloudinary",     "https://status.cloudinary.com",            "package cloudinary, env CLOUDINARY_URL"),
    @("Mapbox",         "https://status.mapbox.com",                "package mapbox-gl, env MAPBOX_ACCESS_TOKEN"),
    @("Plaid",          "https://status.plaid.com",                 "package plaid, env PLAID_CLIENT_ID"),
    @("Convex",         "https://status.convex.dev",                "folder convex/, package convex"),
    @("Dropbox",        "https://status.dropbox.com",               "package dropbox, env DROPBOX_ACCESS_TOKEN"),
    @("Figma",          "https://status.figma.com",                 "packages @figma/*, env FIGMA_TOKEN")
)

foreach ($s in $services) {
    $name = $s[0]; $page = $s[1]; $detect = $s[2]
    $body = @"
Add **$name** to Oopsdex.

- Status page: $page
- JSON (already checked, it works): $page/api/v2/status.json
- Ideas for detection: $detect

**How to do it:** add one entry to ``internal/outage/services.go`` and run ``go test ./...``. The steps are in [CONTRIBUTING.md](https://github.com/ultradevx/oopsdex/blob/main/CONTRIBUTING.md#adding-a-service-to-the-outage-check).

Comment below to claim this issue so nobody else works on it at the same time.
"@
    Write-Host "Creating: Add service: $name"
    gh issue create --title "Add service: $name" --body $body --label "new service" --label "good first issue"
}

# Feature issues: title | body | label
$features = @(
    @("Colored terminal output",
      "Show [OK] in green, [WARN] in yellow and [DOWN] in red. Disable colors when the NO_COLOR environment variable is set or output isn't a terminal.",
      "good first issue"),
    @("Add a --json flag to 'status' and 'scan'",
      "``oopsdex status --json`` and ``oopsdex scan --json`` should print results as JSON so other tools can use them.",
      "good first issue"),
    @("Add an 'oopsdex services' command",
      "Print every supported service with its ID and status page, without checking statuses.",
      "good first issue"),
    @("Add a --port flag to 'oopsdex serve'",
      "Let users choose a port instead of always using 8080, e.g. ``oopsdex serve --port 3000``.",
      "good first issue"),
    @("Show a summary line",
      "After the results, print e.g. ``6 of 7 services operational``.",
      "good first issue"),
    @("Cache status results in the dashboard",
      "``oopsdex serve`` checks every service on each page load. Cache results for 60 seconds so many open tabs don't flood status pages.",
      "good first issue"),
    @("Show 'last checked' time on the dashboard",
      "Display when the statuses were last fetched, and add a light theme for users whose system is in light mode.",
      "good first issue"),
    @("Support status pages that aren't Statuspage (GitLab, Heroku, AWS, Google Cloud)",
      "Some providers use a different format. Design a small interface so each service can have its own checker, then add one provider as the example.",
      "help wanted"),
    @("Show which component is down",
      "Statuspage also serves /api/v2/summary.json with per-component status. Show e.g. 'GitHub: Actions degraded' instead of only the overall status.",
      "help wanted"),
    @("Alerts: send a Slack or Discord message when a detected service goes down",
      "A ``oopsdex watch`` command that checks every few minutes and posts to a webhook URL when a status changes.",
      "help wanted"),
    @("Release binaries with GoReleaser",
      "Add a GitHub Actions workflow that builds Windows, macOS and Linux binaries and attaches them to each GitHub release.",
      "help wanted"),
    @("GitHub Action: explain CI failures caused by outages",
      "The flagship feature. When a workflow fails, check whether a detected service had an incident at that time and post a comment on the PR. Let's discuss the design here first.",
      "help wanted")
)

foreach ($f in $features) {
    Write-Host "Creating: $($f[0])"
    gh issue create --title $f[0] --body $f[1] --label $f[2]
}

Write-Host "Done."
