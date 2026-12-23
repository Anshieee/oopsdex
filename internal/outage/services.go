package outage

// Service is one thing Oopsdex can monitor.
//
// Want to add a service? Add one entry to the list below:
//   - Page:     the status page address. It must serve Statuspage-style JSON
//     at <Page>/api/v2/status.json (most status pages do).
//   - Files:    file or folder names that mean a project uses this service.
//     Plain names match anywhere ("Dockerfile"), wildcards work
//     ("*.dockerfile"), and names with "/" match a path from the
//     project root (".github/workflows").
//   - Keywords: text that means a project uses this service when found
//     inside a dependency or env-example file (see manifestFiles
//     in scan.go). Matching ignores upper/lower case.
type Service struct {
	ID       string
	Name     string
	Page     string
	Files    []string
	Keywords []string
}

var services = []Service{
	{
		ID: "github", Name: "GitHub", Page: "https://www.githubstatus.com",
		Files: []string{".github/workflows", ".github"},
	},
	{
		ID: "npm", Name: "npm", Page: "https://status.npmjs.org",
		Files: []string{"package.json", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", ".npmrc"},
	},
	{
		ID: "docker", Name: "Docker Hub", Page: "https://www.dockerstatus.com",
		Files: []string{"Dockerfile", "Dockerfile.*", "*.dockerfile", "docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml"},
	},
	{
		ID: "cloudflare", Name: "Cloudflare", Page: "https://www.cloudflarestatus.com",
		Files:    []string{"wrangler.toml", "wrangler.json", "wrangler.jsonc"},
		Keywords: []string{"cloudflare", "CLOUDFLARE_API_TOKEN"},
	},
	{
		ID: "vercel", Name: "Vercel", Page: "https://www.vercel-status.com",
		Files:    []string{"vercel.json", ".vercel"},
		Keywords: []string{"@vercel/"},
	},
	{
		ID: "netlify", Name: "Netlify", Page: "https://www.netlifystatus.com",
		Files:    []string{"netlify.toml", ".netlify"},
		Keywords: []string{"@netlify/"},
	},
	{
		ID: "render", Name: "Render", Page: "https://status.render.com",
		Files: []string{"render.yaml"},
	},
	{
		ID: "digitalocean", Name: "DigitalOcean", Page: "https://status.digitalocean.com",
		Files:    []string{".do/app.yaml"},
		Keywords: []string{"digitalocean", "DIGITALOCEAN_TOKEN"},
	},
	{
		ID: "supabase", Name: "Supabase", Page: "https://status.supabase.com",
		Files:    []string{"supabase/config.toml"},
		Keywords: []string{"supabase"},
	},
	{
		ID: "openai", Name: "OpenAI", Page: "https://status.openai.com",
		Keywords: []string{"openai", "OPENAI_API_KEY"},
	},
	{
		ID: "claude", Name: "Claude (Anthropic)", Page: "https://status.claude.com",
		Keywords: []string{"anthropic", "ANTHROPIC_API_KEY"},
	},
	{
		ID: "stripe", Name: "Stripe", Page: "https://www.stripestatus.com",
		Keywords: []string{"stripe", "STRIPE_SECRET_KEY"},
	},
	{
		ID: "twilio", Name: "Twilio", Page: "https://status.twilio.com",
		Keywords: []string{"twilio"},
	},
	{
		ID: "sentry", Name: "Sentry", Page: "https://status.sentry.io",
		Keywords: []string{"@sentry/", "sentry-sdk", "sentry-go", "SENTRY_DSN"},
	},
	{
		ID: "discord", Name: "Discord", Page: "https://discordstatus.com",
		Keywords: []string{"discord.js", "discord.py", "discordgo", "DISCORD_TOKEN"},
	},
}
