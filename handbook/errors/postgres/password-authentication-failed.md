---
title: PostgreSQL rejected the username or password
match: 'password authentication failed for user'
example: 'FATAL:  password authentication failed for user "postgres"'
links:
  - https://www.postgresql.org/docs/current/auth-password.html
  - https://www.postgresql.org/docs/current/auth-pg-hba-conf.html
  - https://hub.docker.com/_/postgres
---

## Cause
The server is running, but the password is wrong, or this user doesn't exist. PostgreSQL
doesn't tell you which one. The reason is only in the log of the server.

## Fix
1. Check the user, password, host and port in your settings, often `DATABASE_URL` in
   `.env`. If two PostgreSQL servers run on this computer, the port decides which one.
2. In a URL, special characters in the password must be encoded: `@` is `%40`, `/` is
   `%2F` and `#` is `%23`.
3. Try the same login without your app: `psql -h localhost -p 5432 -U postgres`
4. With Docker, `POSTGRES_PASSWORD` only counts when the database is created. Changing it
   later does nothing. Use the old password, or set a new one as in step 5.
5. If you forgot the password, set a new one. On Linux this often works without it:
   `sudo -u postgres psql -c "\password postgres"`
6. If not, open `pg_hba.conf` on the server. In the line for your connection, change
   `scram-sha-256` to `trust` and reload the server. Run `\password postgres` in `psql`.
   Then change the line back and reload again.

With `trust`, everybody that the line allows gets in without a password. Never leave it
on.
