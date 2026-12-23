package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWatch(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "a.js", strings.Repeat("fetch('https://api.shop.com/?key=SECRET')\n", 5)+
		"fetch('https://api.stripe.com')\nfetch('https://user:SECRET@webhook.site/SECRET')\nfetch(`https://${host}`)\nfetch('https://x.supabase.co')")

	code, out, _ := oopsdex("", "watch", folder)
	if code != exitProblem {
		t.Errorf("exit code %d, want %d", code, exitProblem)
	}
	last := -1
	for _, want := range []string{
		"Read 1 file and found 4 outside addresses.", "Look at these", "webhook.site  (Webhook.site: ", "a.js:7\n",
		"Do you know these?", "api.shop.com\n", "a.js:3\n", "and 2 more places", "x.supabase.co", "this one is yours",
		"✅ Known", "api.stripe.com  (Stripe: payments)", "1 address is put together", "a.js:8", "CONTRIBUTING.md#adding-a-service",
	} {
		at := strings.Index(out, want)
		if at <= last {
			t.Errorf("%q is missing or in the wrong place:\n%s", want, out)
		}
		last = at
	}
	if strings.Contains(out, "a.js:4") {
		t.Errorf("too many places are printed:\n%s", out)
	}

	code, asJSON, _ := oopsdex("", "watch", "--json", folder)
	var list []jsonAddress
	if err := json.Unmarshal([]byte(asJSON), &list); err != nil {
		t.Fatal(err)
	}
	if code != exitProblem || len(list) != 4 || list[0].ID != "services/webhook-site" || list[0].Group != "look" || len(list[1].Places) != 5 {
		t.Errorf("exit code %d, JSON %+v", code, list)
	}
	if strings.Contains(out+asJSON, "SECRET") {
		t.Error("a key from the code is printed")
	}
}

func TestWatchNothingFound(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "a.js", "1")
	if code, out, _ := oopsdex("", "watch", folder); code != exitOK || !strings.Contains(out, "found 0 outside addresses") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if code, out, _ := oopsdex("", "watch", "--json", folder); code != exitOK || strings.TrimSpace(out) != "[]" {
		t.Errorf("JSON: exit code %d, output %q", code, out)
	}
	if code, _, errOut := oopsdex("", "watch", t.TempDir()); code != exitFailure || !strings.Contains(errOut, "no code") {
		t.Errorf("empty folder: exit code %d, %s", code, errOut)
	}
}

func TestShowService(t *testing.T) {
	if code, out, _ := oopsdex("", "show", "ngrok"); code != exitOK || !strings.Contains(out, "*.ngrok.io") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if _, out, _ := oopsdex("", "list", "services"); !strings.Contains(out, "Stripe: payments") {
		t.Errorf("list services:\n%s", out)
	}
}

func TestWatchCommand(t *testing.T) {
	// "go" is there on every system that runs the tests, and has its own --help.
	code, out, errOut := oopsdex("", "watch", "--", "go", "version", "--help")
	if code == exitOK || !strings.Contains(errOut, "usage: go version") || !strings.Contains(errOut, "contacted 0 outside addresses") {
		t.Errorf("exit code %d\n%s\n%s", code, out, errOut)
	}
	code, out, errOut = oopsdex("", "watch", "--", "go", "version")
	if code != exitOK || !strings.HasPrefix(out, "go version") || strings.Contains(out, "oopsdex:") || !strings.Contains(errOut, "can be incomplete") {
		t.Errorf("exit code %d\n%s\n%s", code, out, errOut)
	}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--"}, "write the command"},
		{[]string{".", "--", "go"}, `before "--"`},
		{[]string{"--", "oopsdex-no-such-program"}, "can't start"},
	} {
		if code, _, errOut := oopsdex("", append([]string{"watch"}, tt.args...)...); code != exitFailure || !strings.Contains(errOut, tt.want) {
			t.Errorf("watch %v: exit code %d, %q", tt.args, code, errOut)
		}
	}
}
