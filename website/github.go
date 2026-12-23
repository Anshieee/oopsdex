package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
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
	pictures = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp"}
)

// people finds everybody with a commit, the most active first. It also returns their
// pictures: they go on our own website, so GitHub doesn't see who visits it.
func (g github) people() ([]person, map[string][]byte, error) {
	var people []person
	from := map[string]string{} // the address of each picture
	index := map[string]int{}
	const size = 100 // the most that GitHub allows
	for page := 1; ; page++ {
		var commits []struct {
			Author *struct {
				Login     string `json:"login"`
				Type      string `json:"type"`
				AvatarURL string `json:"avatar_url"`
			} `json:"author"`
		}
		if err := g.ask(fmt.Sprintf("/commits?per_page=%d&page=%d", size, page), &commits); err != nil {
			return nil, nil, err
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
			return nil, nil, err
		}
		ending, ok := pictures[http.DetectContentType(data)]
		if !ok {
			return nil, nil, fmt.Errorf("the picture of %s has an unknown type", p.Name)
		}
		p.Picture = "people/" + p.Name + ending
		files[p.Picture] = data
	}
	return people, files, nil
}

// addOnline adds what only GitHub knows.
func (s *site) addOnline() (err error) {
	g := github{"https://api.github.com/repos/ultradevx/oopsdex", os.Getenv("GH_TOKEN")}
	if s.Version, err = g.version(); err != nil {
		return err
	}
	s.People, s.pictures, err = g.people()
	return err
}
