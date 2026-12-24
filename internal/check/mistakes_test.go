package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// mistake is typical unsafe code. We wrote the list before most of the checks, so it shows
// honestly what "oopsdex check" finds and what it still misses. Today, it finds all of them.
// One more was on the list, a package with a known problem. "oopsdex packages" finds that.
type mistake struct {
	name string
	file string
	code string
	id   string // the check that must find it, or "" if there is none yet
}

// The keys are made up and put together here, so that GitHub doesn't take them for real ones.
var mistakes = []mistake{
	// Text from a visitor ends up in a command
	{"SQL (PHP)", "a.php", `$r = DB::select("SELECT * FROM users WHERE id = $id");`, "security/php/sql-injection"},
	{"SQL (Node.js)", "a.js", "db.query(`SELECT * FROM users WHERE id = ${id}`);", "security/js/node/sql-injection"},
	{"SQL (Python)", "a.py", `cursor.execute(f"SELECT * FROM users WHERE id = {id}")`, "security/python/sql-injection"},
	{"system command (PHP)", "a.php", `exec("convert $file out.png");`, "security/php/shell-command"},
	{"system command (Python)", "a.py", `subprocess.run(f"ping {host}", shell=True)`, "security/python/shell-command"},
	{"MongoDB filter", "a.js", `const user = await User.findOne({ email: req.body.email, password: req.body.password });`, "security/js/node/database-filter-from-request"},

	// HTML from a visitor
	{"HTML in Blade", "a.blade.php", `<p>{!! $post->body !!}</p>`, "security/php/laravel/unescaped-output"},
	{"HTML in React", "a.jsx", `<div dangerouslySetInnerHTML={{ __html: post.body }} />`, "security/js/react/unescaped-html"},
	{"HTML in Vue", "a.vue", `<div v-html="post.body"></div>`, "security/js/vue/unescaped-html"},
	{"HTML with innerHTML", "a.js", "list.innerHTML = `<li>${name}</li>`;", "security/js/unescaped-html"},

	// Secrets in the code
	{"AWS key", "a.js", `const key = "` + "AKIA" + `QWERTYUIOP234567";`, "security/secrets/aws-access-key"},
	{"Stripe key", "a.php", `$stripe = new StripeClient('` + "sk_live_" + `51Habcdefghijklmnopqrstuvwx');`, "security/secrets/stripe-live-key"},
	{"GitHub token", "a.py", `TOKEN = "` + "ghp_" + `abcdefghijklmnopqrstuvwxyz0123456789"`, "security/secrets/github-token"},
	{"private key", "a.pem", "-----BEGIN " + "RSA PRIVATE KEY-----", "security/secrets/private-key"},
	{"password in the code", "a.js", `const db = mysql.createConnection({ host: 'db', user: 'root', password: 'Sup3rGeheim!' });`, "security/secrets/password-in-code"},
	{"secret for login tokens", "a.js", `const token = jwt.sign({ id }, 'mysecret123');`, "security/secrets/login-token-secret"},
	{"password in a Dockerfile", "Dockerfile", `ENV DB_PASSWORD=Sup3rGeheim`, "security/secrets/password-in-dockerfile"},

	// Login and access
	{"md5 passwords (PHP)", "a.php", `$user->password = md5($request->password);`, "security/php/password-with-md5"},
	{"md5 passwords (Python)", "a.py", `password_hash = hashlib.md5(password.encode()).hexdigest()`, "security/python/weak-password-hash"},
	{"unchecked login token (Node.js)", "a.js", `const user = jwt.decode(req.headers.authorization);`, "security/js/node/login-token-not-checked"},
	{"unchecked login token (Python)", "a.py", `data = jwt.decode(token, options={"verify_signature": False})`, "security/python/jwt-not-verified"},
	{"Math.random for tokens", "a.js", `const resetToken = Math.random().toString(36).slice(2);`, "security/js/predictable-token"},
	{"login cookie that scripts can read", "a.js", `res.cookie('session', id, { httpOnly: false });`, "security/js/node/cookie-readable-by-scripts"},
	{"CORS for every website, with login", "a.js", `app.use(cors({ origin: true, credentials: true }));`, "security/js/node/cors-allows-every-website"},
	{"mass assignment in Laravel", "a.php", `protected $guarded = [];`, "security/php/laravel/mass-assignment"},

	// Files and addresses
	{"upload keeps the name", "a.php", `move_uploaded_file($_FILES['f']['tmp_name'], 'uploads/' . $_FILES['f']['name']);`, "security/php/upload-keeps-name"},
	{"visitor chooses the PHP file", "a.php", `include $_GET['page'] . '.php';`, "security/php/file-from-input"},
	{"visitor chooses the file (Node.js)", "a.js", `res.sendFile(path.join(__dirname, 'files', req.query.name));`, "security/js/node/file-path-from-request"},
	{"visitor chooses the address", "a.js", `const r = await fetch(req.query.url);`, "security/js/node/address-from-request"},
	{"visitor chooses the redirect", "a.php", `return redirect($request->input('next'));`, "security/php/redirect-from-request"},

	// Foreign data that runs
	{"unserialize (PHP)", "a.php", `$cart = unserialize($_COOKIE['cart']);`, "security/php/unserialize-input"},
	{"pickle (Python)", "a.py", `data = pickle.loads(request.body)`, "security/python/pickle-from-input"},
	{"eval (Python)", "a.py", `result = eval(request.args['q'])`, "security/python/eval"},

	// Settings and packages
	{"debug mode on a public website", ".env.production", `APP_DEBUG=true`, "security/php/laravel/debug-mode-in-production"},
	{"certificate not checked (Python)", "a.py", `requests.get(url, verify=False)`, "security/python/tls-check-off"},
}

// TestMistakes checks that everything we find today is still found tomorrow. See the list of
// what is missing with: go test -v -run TestMistakes ./internal/check
func TestMistakes(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, m := range mistakes {
		dir := t.TempDir()
		code := m.code + "\n"
		if filepath.Ext(m.file) == ".php" && !strings.HasSuffix(m.file, ".blade.php") {
			code = "<?php\n" + code
		}
		if err := os.WriteFile(filepath.Join(dir, m.file), []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		report, err := Project(dir, checks)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, f := range report.Findings {
			ids = append(ids, f.Check.ID)
		}
		got := strings.Join(ids, ", ")
		switch {
		case m.id == "" && got == "":
			t.Logf("missing: %s", m.name)
			continue
		case m.id == "":
			t.Logf("now found: %s, by %s. Please add it to the list.", m.name, got)
		case !strings.Contains(got, m.id):
			t.Errorf("%s: %s should find this, but found: %q\n%s", m.name, m.id, got, m.code)
			continue
		}
		found++
	}
	t.Logf("found %d of %d typical mistakes", found, len(mistakes))
}
