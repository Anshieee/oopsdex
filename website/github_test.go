package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// fakeGitHub answers like GitHub, with 102 commits on two pages.
func fakeGitHub(t *testing.T) github {
	t.Helper()
	const png = "\x89PNG\r\n\x1a\n"
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	author := func(name, kind string) string {
		return fmt.Sprintf(`{"author":{"login":%q,"type":%q,"avatar_url":"%s/picture?v=4"}}`, name, kind, server.URL)
	}
	mux.HandleFunc("/api/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("the question to GitHub has no token")
		}
		fmt.Fprint(w, `{"tag_name":"v9.8.7"}`)
	})
	mux.HandleFunc("/api/commits", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			first := []string{author("ana", "User"), `{"author":null}`, author("helper[bot]", "Bot"), author("../evil", "User")}
			fmt.Fprint(w, "["+strings.Join(first, ",")+strings.Repeat(","+author("ben", "User"), 96)+"]")
			return
		}
		fmt.Fprint(w, "["+author("ana", "User")+","+author("Cem", "User")+"]")
	})
	mux.HandleFunc("/picture", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the token must not go to the server of the pictures")
		}
		fmt.Fprint(w, png)
	})
	return github{server.URL + "/api", "secret"}
}

func TestPeople(t *testing.T) {
	g := fakeGitHub(t)
	people, files, err := g.people()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range people {
		names = append(names, p.Name)
	}
	if got := strings.Join(names, " "); got != "ben ana Cem" {
		t.Errorf("got %q, want the most active first, without bots and wrong names", got)
	}

	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	s.People, s.pictures = people, files
	built, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	page := string(built["index.html"])
	for _, want := range []string{`href="https://github.com/ana"`, `src="people/ana.png"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the start page has no %s", want)
		}
	}
	if len(built["people/ana.png"]) == 0 {
		t.Error("the picture isn't on our website")
	}
}

func TestVersion(t *testing.T) {
	if got, err := fakeGitHub(t).version(); got != "v9.8.7" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := (github{api: fakeGitHub(t).api + "/wrong"}).version(); err == nil {
		t.Error("a wrong answer from GitHub must stop the build")
	}
}
