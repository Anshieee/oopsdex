package packages

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	versionPart = regexp.MustCompile(`\d+|[a-z]+`)
	// earlyNumber is in versions like 1.0.2-0.20190823105129-775207bd45b6, which Go gives to
	// code from before 1.0.2.
	earlyNumber = regexp.MustCompile(`^(v?[\d.]+)-(\d)`)
)

// compare says whether version a is older (-1), the same (0) or newer (1) than b. The rules of
// npm, PyPI and the others differ in details, but not for the usual versions. OSV.dev
// decides which versions have a problem; this only picks the update to show.
func compare(a, b string) int {
	x, y := versionParts(a), versionParts(b)
	for i := range max(len(x), len(y)) {
		if d := part(x, i) - part(y, i); d != 0 {
			return max(-1, min(1, d))
		}
	}
	return 0
}

func versionParts(version string) []string {
	version, _, _ = strings.Cut(strings.ToLower(version), "+")
	version = earlyNumber.ReplaceAllString(version, "$1-first.$2")
	return versionPart.FindAllString(strings.TrimPrefix(version, "v"), -1)
}

// part returns a number for one part of a version. 1.0 is the same as 1.0.0, a word like
// "beta" is before that, and "post" after it.
func part(parts []string, i int) int {
	if i >= len(parts) {
		return 0
	}
	if n, err := strconv.Atoi(parts[i]); err == nil {
		return n * 10
	}
	switch parts[i] {
	case "first":
		return -6
	case "dev":
		return -5
	case "a", "alpha":
		return -4
	case "b", "beta":
		return -3
	case "c", "rc":
		return -1
	case "post", "p", "pl", "patch":
		return 1
	}
	return -2
}

// BigStep reports whether an update can break code: another first number, or another second
// one while the first is 0.
func BigStep(from, to string) bool {
	x, y := versionParts(from), versionParts(to)
	return part(x, 0) != part(y, 0) || part(x, 0) == 0 && part(x, 1) != part(y, 1)
}

// versionRange is where a problem begins and ends. Both ends can be empty if it doesn't end.
type versionRange struct {
	introduced string
	after      bool   // the first version with the problem comes after introduced
	fixed      string // the first version without it
	last       string // or the last one with it, if nobody wrote down which one fixed it
}

func (r versionRange) has(version string) bool {
	start := compare(r.introduced, version)
	return (start < 0 || start == 0 && !r.after) &&
		(r.fixed == "" || compare(version, r.fixed) < 0) &&
		(r.last == "" || compare(version, r.last) <= 0)
}

func affects(ranges []versionRange, version string) bool {
	return slices.ContainsFunc(ranges, func(r versionRange) bool { return r.has(version) })
}

// fix returns the first version after this one that is outside of all ranges. It is empty if
// the version is already outside, or if a range has no fix.
func fix(ranges []versionRange, version string) string {
	at := version
	for range 1000 { // each step leaves one range at least
		i := slices.IndexFunc(ranges, func(r versionRange) bool { return r.has(at) })
		if i < 0 {
			break
		}
		if ranges[i].fixed == "" {
			return ""
		}
		at = ranges[i].fixed
	}
	if at == version {
		return ""
	}
	return strings.TrimSuffix(at, early)
}
