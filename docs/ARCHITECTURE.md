# How Oopsdex is built

> **Oopsdex tells you what is wrong with your app, why, and how to fix it.**

Every feature works the same way:

```
read something  →  check it against the handbook  →  report what was found
```

`oopsdex explain` reads logs. `oopsdex check` (planned) will read code.

## Folders

| Folder | What is in it |
| --- | --- |
| `handbook/errors/` | One file per error message. **This is what most people contribute.** |
| `main.go` | Starts the program and builds the handbook into it |
| `internal/cli/` | The commands and what they print |
| `internal/handbook/` | Reads the entries and checks them for mistakes |
| `internal/logs/` | Reads logs of any size and encoding |
| `internal/explain/` | Finds known errors in a log |
| `internal/outage/` | Checks whether services like GitHub or npm are down |
| `scripts/` | Building releases and creating starter issues |

Each folder in `internal/` has one job and its own tests. `cli` uses the others,
and they never use `cli`:

```
main → cli → explain → handbook
           │         └→ logs
           └→ outage
```

## Rules

1. **Knowledge goes in the handbook, not in Go code.** Someone who knows Django
   but not Go must be able to add a Django error.
2. **Adding a framework means adding files.** If it needs a change in the
   program, the program is missing something general.
3. **What Oopsdex reads stays on the user's computer.** `explain` never uses the
   network. A command that needs it says so in its help.
4. **Say only what we know.** Oopsdex reports a "possible problem". It never says
   that an app is secure.
5. **No empty folders.** A folder is added together with the first thing in it.
6. **Few dependencies.** Today there are none. A new one needs a good reason in
   its pull request.

## What comes next

These parts don't exist yet. They are written down so that new work fits them.

### Security handbook: `handbook/security/` and `oopsdex check`

One file per kind of vulnerability, in the same style as errors, with a `Risk`
and a `Fix` section. Each has an example of `unsafe` code that must be found and
`safe` code that must not be reported. `oopsdex check .` detects the frameworks
in a project, reads its code and lists possible problems. It also lists the
outside addresses that the code talks to.

### Test apps: `labs/`

A small real app for each framework. It installs the official version; we don't
fork or copy frameworks. For each handbook entry, a test:

1. breaks the app on purpose,
2. checks that the real error appears and that Oopsdex finds the right entry,
3. applies the fix and checks that the error is gone,
4. saves the evidence: the code, the output and the framework's version.

They will also run every week, because messages change: older npm versions wrote
`npm ERR!`, newer ones write `npm error`. An entry that can't be tested this way,
like Docker Hub's limit, is marked as based on the official docs.

A framework is called **supported** once its test app passes. The first five:
Laravel (PHP), Node.js and React, Django (Python), Go, and Rust.

### Dashboard: `oopsdex dashboard`

Errors and security in the terminal, in two tabs.

### Live requests: `oopsdex watch`

Shows each request and response of an app while you develop it, and marks
destinations that you haven't approved. It can say that an address is unknown,
not that it belongs to an attacker. Requests contain passwords and personal data,
so they stay on the computer, secrets are hidden, and old ones are deleted.
