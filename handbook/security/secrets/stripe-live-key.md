---
title: A secret Stripe key is in the code
files: '*'
match: '\b[sr]k_live_[0-9A-Za-z]{12,}'
unsafe:
  - '$stripe = new \Stripe\StripeClient(''sk_live_0123456789abcd'');'
  - 'STRIPE_SECRET=rk_live_0123456789abcd'
safe:
  - 'const stripe = Stripe("pk_live_0123456789abcd");'
  - 'const stripe = new Stripe("sk_test_0123456789abcd");'
  - '$stripe = new \Stripe\StripeClient(config(''services.stripe.secret''));'
links: https://docs.stripe.com/keys-best-practices
---

## Risk
This key works with real money. Whoever has it can see your customers, send refunds and
create payments.

## Fix
1. Replace the key in the Stripe dashboard under "API keys": "Rotate key". Deleting it
   from the code isn't enough, because Git still has it.
2. Look at the newest payments and refunds, and at the log of the key.
3. Put the new key into a setting on the server, like `STRIPE_SECRET`, and read it from
   there. In Laravel: `config('services.stripe.secret')`
4. Never use it in a page or a phone app. Only the key that starts with `pk_` belongs
   there.
