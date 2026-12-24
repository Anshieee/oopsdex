# Oopsie, our Discord bot

| Command | What it does |
| --- | --- |
| `/explain` | Explains an error that you paste, with the cause and the fix |
| `/check` | Finds possible security problems in code that you paste |
| `/contribute` | Shows a beginner task |
| **Explain this error** | The same as `/explain`, for a message in the server: hold it (phone) or right-click it, then **Apps** |

It also welcomes each new person in `#introductions`.

Only the person who asks sees the answer. Oopsie saves nothing, and it answers only from
the [handbook](../handbook), without AI.

## Work on it

You need Go and Node.js 24. There is nothing to install.

```sh
go run ./bot > bot/handbook.json   # the handbook for the bot, again after every change to it
node --test bot/bot.test.js
```

| File | What is in it |
| --- | --- |
| `worker.js` | Receives a command and chooses the answer |
| `search.js` | Finds errors and problems, with the same rules as the program, and errors that look similar |
| `reply.js` | Writes the messages |
| `welcome.js` | Welcomes new people |
| `commands.js` | The list of commands, and sends it to Discord |
| `export.go` | Turns the handbook into JSON |

## Publish it

After a merge, [bot.yml](../.github/workflows/bot.yml) publishes it on Cloudflare Workers. It
needs the repository secret `CLOUDFLARE_API_TOKEN`, made with Cloudflare's template
"Edit Cloudflare Workers". If the token can use several accounts, also set
`CLOUDFLARE_ACCOUNT_ID`.

To welcome new people, Oopsie also needs its own token, as the secret `DISCORD_BOT_TOKEN`.
Without it, only the commands work.

Only once: put the address of the worker into the Discord app, under **General
Information** > **Interactions Endpoint URL**. After a change in `commands.js`, run that file.
