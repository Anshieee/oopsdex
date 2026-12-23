package outage

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFiles creates a fake project: map of relative path -> file content.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func detectedIDs(t *testing.T, root string) map[string]bool {
	t.Helper()
	found, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, d := range found {
		ids[d.Service.ID] = true
	}
	return ids
}

func TestScanDetectsServices(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"package.json":             `{"dependencies":{"openai":"^4","@sentry/node":"^8"}}`,
		"Dockerfile":               "FROM node:20",
		"vercel.json":              "{}",
		".github/workflows/ci.yml": "on: push",
		".env.example":             "STRIPE_SECRET_KEY=",
	})
	got := detectedIDs(t, root)
	for _, want := range []string{"npm", "docker", "vercel", "github", "openai", "sentry", "stripe"} {
		if !got[want] {
			t.Errorf("expected %q to be detected", want)
		}
	}
	if got["twilio"] {
		t.Error("twilio should not be detected")
	}
}

func TestScanSkipsNodeModules(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"node_modules/stripe/package.json": `{"name":"stripe"}`,
	})
	if got := detectedIDs(t, root); got["stripe"] || got["npm"] {
		t.Errorf("files inside node_modules should be ignored, got %v", got)
	}
}

func TestScanIgnoresRealEnvFiles(t *testing.T) {
	root := writeFiles(t, map[string]string{
		".env": "OPENAI_API_KEY=sk-secret",
	})
	if got := detectedIDs(t, root); got["openai"] {
		t.Error(".env holds secrets and must not be read")
	}
}

func TestScanEmptyFolder(t *testing.T) {
	if got := detectedIDs(t, t.TempDir()); len(got) != 0 {
		t.Errorf("expected nothing, got %v", got)
	}
}

func TestScanMissingFolder(t *testing.T) {
	if _, err := Scan(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("scanning a folder that does not exist should fail")
	}
}

func TestContainsWord(t *testing.T) {
	tests := []struct {
		text, word string
		want       bool
	}{
		{`"stripe": "^1"`, "stripe", true},
		{`"@stripe/stripe-js": "^1"`, "stripe", true},
		{`"pinstripe-css": "1"`, "stripe", false},
		{`"striped": "1"`, "stripe", false},
		{`"pinstripe": "1", "stripe": "1"`, "stripe", true},
		{`"@vercel/analytics": "1"`, "@vercel/", true},
		{"next_public_stripe_key=", "stripe", true},
		{"stripe", "stripe", true},
		{"", "stripe", false},
	}
	for _, tt := range tests {
		if got := containsWord(tt.text, tt.word); got != tt.want {
			t.Errorf("containsWord(%q, %q) = %v, want %v", tt.text, tt.word, got, tt.want)
		}
	}
}
