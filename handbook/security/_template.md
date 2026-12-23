---
title: Say in a few words what can go wrong
files: '*.php'
match: 'dangerous_function\(\s*\$'
unsafe: 'dangerous_function($input);'
safe: 'dangerous_function("fixed text");'
links: https://example.com/official-docs-about-this-problem
---

## Risk
What an attacker could do, in one to four short lines.

## Fix
1. The best way to do it safely, with real code: `safe_function($input)`
2. What to do if that isn't possible.
