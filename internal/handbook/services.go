package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"regexp"
	"strings"
)

// Service says who runs an internet address. It is one file in
// handbook/services/, described in CONTRIBUTING.md.
type Service struct {
	ID    string // e.g. "services/stripe"
	Title string
	Hosts []string // "api.stripe.com", or "*.stripe.com" for every name that ends like this
	About string   // what it is for, in a few words

	// Shared means that anybody can get an address or an account there. So
	// knowing the company isn't enough.
	Shared bool

	// Warning is why somebody should look at each use, or empty.
	Warning string
	Links   []string
}

var serviceFormat = format{
	keys:   []string{"hosts", "about", "shared", "warning"},
	quoted: []string{"hosts"},
}

// LoadServices reads every file in handbook/services/.
func LoadServices(files fs.FS) ([]Service, error) {
	return load(files, "handbook/services", ParseService)
}

var validHost = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z][a-z0-9-]*[a-z0-9]$`)

// ParseService reads one service.
func ParseService(id, text string) (Service, error) {
	d, err := serviceFormat.parse(text)
	if err != nil {
		return Service{}, err
	}
	for _, key := range []string{"hosts", "about", "links"} {
		if len(d.header[key]) == 0 {
			return Service{}, fmt.Errorf("%s is missing", key)
		}
	}
	for _, host := range d.header["hosts"] {
		if _, err := netip.ParseAddr(host); err != nil && !validHost.MatchString(host) {
			return Service{}, fmt.Errorf("hosts: write %q like 'api.example.com' or '*.example.com', in lowercase and without https://", host)
		}
	}
	s := Service{
		ID:    "services/" + id,
		Title: d.header["title"][0],
		Hosts: d.header["hosts"],
		About: d.header["about"][0],
		Links: d.header["links"],
	}
	if v := d.header["shared"]; len(v) > 0 {
		if v[0] != "yes" {
			return Service{}, errors.New(`shared can only be "yes"; otherwise leave it out`)
		}
		s.Shared = true
	}
	if v := d.header["warning"]; len(v) > 0 {
		s.Warning = v[0]
	}
	return s, nil
}

// Runs reports whether the service runs this address. The host is in lowercase.
func (s *Service) Runs(host string) bool {
	for _, h := range s.Hosts {
		if end, ok := strings.CutPrefix(h, "*"); ok && strings.HasSuffix(host, end) || h == host {
			return true
		}
	}
	return false
}
