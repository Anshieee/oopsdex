package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var pluginPath = regexp.MustCompile(`\$\{CLAUDE_PLUGIN_ROOT\}/([\w./-]*\w)`)

// TestSkills checks the format of every skill, and that the files it tells
// Claude to read exist.
func TestSkills(t *testing.T) {
	files, _ := filepath.Glob("skills/*/SKILL.md")
	if len(files) == 0 {
		t.Fatal("there are no skills")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		header, _, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
		if !ok || !strings.HasPrefix(text, "---\n") {
			t.Errorf("%s: the header must be between two --- lines", file)
			continue
		}
		values := map[string]string{}
		for _, line := range strings.Split(header, "\n") {
			key, value, _ := strings.Cut(line, ": ")
			values[key] = value
			if strings.Contains(value, ": ") {
				t.Errorf(`%s: %s can't contain ": "`, file, key)
			}
		}
		if folder := filepath.Base(filepath.Dir(file)); values["name"] != folder {
			t.Errorf("%s: name is %q, but the folder is %q", file, values["name"], folder)
		}
		if d := values["description"]; !strings.Contains(d, "Use when") || len(d) > 1024 {
			t.Errorf(`%s: the description must say when to use the skill ("Use when …"), in at most 1024 characters`, file)
		}
		for _, m := range pluginPath.FindAllStringSubmatch(text, -1) {
			if _, err := os.Stat(m[1]); err != nil {
				t.Errorf("%s: there is no %s", file, m[1])
			}
		}
	}
}

// TestPlugin checks that Claude Code can find the plugin: both files must use
// the same name.
func TestPlugin(t *testing.T) {
	var plugin struct{ Name string }
	var market struct {
		Plugins []struct{ Name, Source string }
	}
	for file, v := range map[string]any{".claude-plugin/plugin.json": &plugin, ".claude-plugin/marketplace.json": &market} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, v); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	if len(market.Plugins) != 1 || market.Plugins[0].Name != plugin.Name || market.Plugins[0].Source != "./" {
		t.Errorf("marketplace.json lists %+v, plugin.json is called %q", market.Plugins, plugin.Name)
	}
}
