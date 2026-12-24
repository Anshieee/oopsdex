---
title: A key for OpenAI or Anthropic is in the code
files: '*'
match:
  - '\bsk-(?:proj|svcacct|admin)-[0-9A-Za-z_-]{20,}'
  - '\bsk-ant-[0-9A-Za-z_-]{20,}'
except: 'x{8}|X{8}|\.\.\.'
unsafe:
  - 'client = OpenAI(api_key="sk-proj-0123456789abcdefghij")'
  - 'ANTHROPIC_API_KEY=sk-ant-0123456789abcdefghij'
safe:
  - 'OPENAI_API_KEY=sk-proj-xxxxxxxxxxxxxxxxxxxxxxxx'
  - 'client = OpenAI()'
links:
  - https://help.openai.com/en/articles/5112595-best-practices-for-api-key-safety
---

## Risk
Strangers use the AI service, and you pay for it. Such keys are searched for and sold.

## Fix
1. Delete the key on the website of the service and make a new one. Deleting it from the
   code isn't enough, because Git still has it.
2. Look at the usage of the last days, and set a limit for the cost.
3. Put the new key into a setting on the server. The official packages read
   `OPENAI_API_KEY` or `ANTHROPIC_API_KEY` by themselves.
4. Never call the service directly from a page or a phone app, because visitors can read
   the key there. Let the page ask your own server.
