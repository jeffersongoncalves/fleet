package github

import (
	"regexp"
	"strconv"
	"strings"
)

var fromTo = regexp.MustCompile(`(?i)\bfrom v?([0-9][^\s]*) to v?([0-9][^\s]*)`)

// ClassifyUpdate reads a Dependabot title ("Bump x from 1.2.3 to 1.3.0") and says how
// big the jump is: major, minor, patch, group (several packages, sizes unknown) or
// unknown. Under 1.0 a minor bump is breaking by convention (0.41 → 0.42), so it
// counts as major; under 0.0.x every bump does.
func ClassifyUpdate(title string) string {
	m := fromTo.FindStringSubmatch(title)
	if m == nil {
		if strings.Contains(strings.ToLower(title), " updates") {
			return "group"
		}
		return "unknown"
	}
	from, to := parts(m[1]), parts(m[2])
	switch {
	case from[0] != to[0]:
		return "major"
	case from[0] == 0 && from[1] != to[1]:
		return "major"
	case from[0] == 0 && from[1] == 0 && from[2] != to[2]:
		return "major"
	case from[1] != to[1]:
		return "minor"
	case from[2] != to[2]:
		return "patch"
	}
	return "patch" // same numeric version, e.g. a pre-release or build suffix change
}

// parts returns major, minor, patch; missing or non-numeric parts are 0.
func parts(v string) [3]int {
	var out [3]int
	v = strings.TrimRight(v, ".,;:)")
	for i, p := range strings.SplitN(v, ".", 3) {
		end := strings.IndexFunc(p, func(r rune) bool { return r < '0' || r > '9' })
		if end >= 0 {
			p = p[:end]
		}
		out[i], _ = strconv.Atoi(p)
	}
	return out
}
