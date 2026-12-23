package watch

import (
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// judge decides what to say about an address in the code. It returns false for one
// that isn't outside, like localhost, or that is only an example.
func judge(f found, services []handbook.Service) (Address, bool) {
	if isExample(f.host) {
		return Address{}, false
	}
	a, ok := judgeLive(f, services)
	if a.Reason == plainReason {
		a.Reason = "http:// isn't encrypted. If the app opens it, others on the way can read and change the data."
	}
	return a, ok
}

const plainReason = "http:// isn't encrypted, so others on the way can read and change the data."

// judgeLive is the same for an address that the app really contacted.
func judgeLive(f found, services []handbook.Service) (Address, bool) {
	a := Address{Name: f.host, Group: Unknown}
	ip, err := netip.ParseAddr(f.host)
	isIP := err == nil
	for i := range services {
		if services[i].Runs(f.host) {
			a.Service, a.Group = &services[i], Known
			break
		}
	}
	if a.Service == nil && (isIP && !isOutside(ip) || !isIP && !isOutsideName(f.host)) {
		return Address{}, false
	}
	if f.plain {
		a.Name = "http://" + a.Name
	}

	switch {
	case a.Service != nil && a.Service.Warning != "":
		a.Reason = a.Service.Warning
	case isIP:
		a.Reason = "Only a number, without a name. So nobody can see who gets the data."
	case !strings.Contains(f.host, "."):
		a.Reason = "A number that is written in an unusual way. Harmful code does this to hide an address."
	case strings.Contains(f.host, "xn--") || strings.ContainsFunc(f.host, func(r rune) bool { return r > unicode.MaxASCII }):
		a.Reason = "It has letters outside a to z. Some look the same as normal ones, to imitate a known address."
	case f.disguise != "":
		a.Reason = "It is written so that it looks like " + f.disguise + ", but the data goes to " + f.host + "."
	case f.plain:
		a.Reason = plainReason
	case a.Service != nil && a.Service.Shared:
		a.Group = Unknown // the company is known, but not who has this address
	}
	if a.Reason != "" {
		a.Group = Suspect
	}
	return a, true
}

// reserved has the numbers that nobody on the internet can have, besides the
// ones that Go knows. Most are for examples or for the network of a provider.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"),
}

func isOutside(ip netip.Addr) bool {
	ip = ip.Unmap()
	isReserved := slices.ContainsFunc(reserved, func(p netip.Prefix) bool { return p.Contains(ip) })
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !isReserved
}

// madeUp finds names that people replace with their own, like "yourdomain.com".
var madeUp = regexp.MustCompile(`(^|\.)(your|my)-?(domain|site|website|company|shop|app|server|host)\.|\.tld$`)

func isExample(host string) bool {
	return madeUp.MatchString(host) || endsWith(host, "test", "example", "invalid", "example.com", "example.org", "example.net")
}

// endsWith reports whether a host is one of these names, or below it.
func endsWith(host string, names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return strings.HasSuffix("."+host, "."+name) })
}

// isOutsideName leaves out this computer and the local network.
func isOutsideName(host string) bool {
	if !strings.Contains(host, ".") {
		return isNumber(host) // otherwise a name like "redis" in Docker
	}
	// The last two always lead to this computer.
	return !endsWith(host, "localhost", "local", "internal", "lan", "home.arpa", "lvh.me", "localtest.me")
}

// isNumber reports whether a host is a whole IP address in one number, like
// 2130706433 or 0x7f000001 for 127.0.0.1.
func isNumber(host string) bool {
	if digits, ok := strings.CutPrefix(host, "0x"); ok {
		return len(digits) >= 7 && strings.Trim(digits, "0123456789abcdef") == ""
	}
	return len(host) >= 8 && strings.Trim(host, "0123456789") == ""
}
