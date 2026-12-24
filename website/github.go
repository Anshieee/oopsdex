package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// person is somebody who helped to build Oopsdex.
type person struct {
	Name    string // on GitHub
	Picture string // the file on our website, like "people/ana.jpg"
	commits int
}

// github is where the newest version and the contributors come from.
type github struct {
	api   string // like https://api.github.com/repos/ultradevx/oopsdex
	token string // optional. GitHub answers more questions with one.
}

func (g github) get(url string, auth bool) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if auth && g.token != "" {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}
	client := http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	return io.ReadAll(res.Body)
}

func (g github) ask(path string, answer any) error {
	data, err := g.get(g.api+path, true)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, answer)
}

// version is the newest release, like v1.2.3.
func (g github) version() (string, error) {
	var release struct {
		Name string `json:"tag_name"`
	}
	err := g.ask("/releases/latest", &release)
	return release.Name, err
}

var (
	userName = regexp.MustCompile(`^[A-Za-z0-9-]+$`) // it becomes the name of a file
	endings  = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp"}
)

// people finds everybody with a commit, the most active first. It also returns who made
// each commit, and the pictures: they go on our own website, so GitHub doesn't see who
// visits it.
func (g github) people() (people []person, commits map[string]string, pictures map[string][]byte, err error) {
	made := map[string]string{} // the name for each commit
	from := map[string]string{} // the address of each picture
	index := map[string]int{}
	const size = 100 // the most that GitHub allows
	for page := 1; ; page++ {
		var commits []struct {
			ID     string `json:"sha"`
			Author *struct {
				Login     string `json:"login"`
				Type      string `json:"type"`
				AvatarURL string `json:"avatar_url"`
			} `json:"author"`
		}
		if err := g.ask(fmt.Sprintf("/commits?per_page=%d&page=%d", size, page), &commits); err != nil {
			return nil, nil, nil, err
		}
		for _, c := range commits {
			// There is no author when GitHub doesn't know the email address.
			if c.Author == nil || c.Author.Type != "User" || !userName.MatchString(c.Author.Login) {
				continue
			}
			name := c.Author.Login
			if _, ok := index[name]; !ok {
				index[name] = len(people)
				people = append(people, person{Name: name})
				from[name] = c.Author.AvatarURL
			}
			people[index[name]].commits++
			made[c.ID] = name
		}
		if len(commits) < size {
			break
		}
	}
	sort.SliceStable(people, func(i, j int) bool { return people[i].commits > people[j].commits })

	files := map[string][]byte{}
	for i := range people {
		p := &people[i]
		data, err := g.get(from[p.Name]+"&s=160", false)
		if err != nil {
			return nil, nil, nil, err
		}
		ending, ok := endings[http.DetectContentType(data)]
		if !ok {
			return nil, nil, nil, fmt.Errorf("the picture of %s has an unknown type", p.Name)
		}
		p.Picture = "people/" + p.Name + ending
		files[p.Picture] = data
	}
	return people, made, files, nil
}

// addOnline adds what only GitHub knows.
func (s *site) addOnline() (err error) {
	g := github{"https://api.github.com/repos/ultradevx/oopsdex", os.Getenv("GH_TOKEN")}
	if s.Version, err = g.version(); err != nil {
		return err
	}
	var made map[string]string
	if s.People, made, s.pictures, err = g.people(); err != nil {
		return err
	}
	added, err := addedBy()
	if err != nil {
		return err
	}
	s.addAuthors(added, made)
	return nil
}

// addedBy returns the commit that added each file of the handbook.
func addedBy() (map[string]string, error) {
	git := func(args ...string) (string, error) {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			return "", fmt.Errorf("git %s: %w", args[0], err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	// With only the newest commit, it would look like one person had added everything.
	if short, err := git("rev-parse", "--is-shallow-repository"); err != nil || short == "true" {
		return nil, errors.Join(err, errors.New("to know who added an entry, the website needs all commits: git fetch --unshallow"))
	}
	log, err := git("log", "--diff-filter=A", "--format=commit %H", "--name-only", "--", "handbook")
	if err != nil {
		return nil, err
	}
	added := map[string]string{}
	commit := ""
	for _, line := range strings.Split(log, "\n") {
		if id, ok := strings.CutPrefix(line, "commit "); ok {
			commit = id
		} else if line != "" {
			added[line] = commit // the oldest one is the last
		}
	}
	return added, nil
}

// addAuthors shows on each page who added it.
func (s *site) addAuthors(added, made map[string]string) {
	people := map[string]*person{}
	for i := range s.People {
		people[s.People[i].Name] = &s.People[i]
	}
	for _, list := range [][]entry{s.Errors, s.Checks} {
		for i := range list {
			list[i].Author = people[made[added["handbook/"+list[i].Path+".md"]]]
		}
	}
}
