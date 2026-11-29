package compiler

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A Go package reached with `nab go` is called through generated code, so a
// mistake in how it was used comes back from `go build` as an error in a file
// nobody wrote, naming an alias nobody typed. explainBuildErrors says the few
// that a program can cause in Meow's own terms, at the place the program wrote
// it, and leaves every other line as Go said it.

var (
	goErrorLine = regexp.MustCompile(`^\./main\.go:(\d+):(\d+): (.*)$`)
	notAValue   = regexp.MustCompile(`^go_(\w+)\.(\w+) \(type\) is not an expression`)
	overflowing = regexp.MustCompile(`^cannot use go_(\w+)\.(\w+) \(untyped int constant (-?\d+)\) .*\(overflows\)`)
	callGoName  = regexp.MustCompile(`meow\.CallGo\("([A-Za-z0-9_]+)\.([A-Za-z0-9_]+)"`)
)

// explainBuildErrors rewrites the lines of a failed build that it understands.
func explainBuildErrors(output, goCode, nyanSource, nyanName string) string {
	goLines := strings.Split(goCode, "\n")
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		m := goErrorLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		gl, _ := strconv.Atoi(m[1])
		gc, _ := strconv.Atoi(m[2])
		if gl < 1 || gl > len(goLines) {
			continue
		}
		msg := m[3]
		var pkg, member, text string
		switch {
		case notAValue.MatchString(msg):
			s := notAValue.FindStringSubmatch(msg)
			pkg, member = s[1], s[2]
			text = "is a Go type, not a value, so it cannot be used as one"
		case overflowing.MatchString(msg):
			s := overflowing.FindStringSubmatch(msg)
			pkg, member = s[1], s[2]
			text = fmt.Sprintf("is %s, which does not fit in an Int", s[3])
		case strings.Contains(msg, "cannot infer") || strings.Contains(msg, "without instantiation"):
			// The call carries the name it was written with.
			found := callGoName.FindAllStringSubmatchIndex(goLines[gl-1], -1)
			if len(found) == 0 {
				continue
			}
			pick := found[0]
			for _, f := range found {
				if f[0] < gc {
					pick = f
				}
			}
			l := goLines[gl-1]
			pkg, member = l[pick[2]:pick[3]], l[pick[4]:pick[5]]
			text = "is a generic function, which cannot be called through nab go"
		default:
			continue
		}
		line, col, ok := findMember(nyanSource, pkg, member)
		if !ok {
			continue
		}
		lines[i] = fmt.Sprintf("%s:%d:%d: Hiss! %s.%s %s, nya~", nyanName, line, col, pkg, wrote(nyanSource, line, col, pkg), text)
	}
	return strings.Join(lines, "\n")
}

// squash makes a Meow member and a Go one comparable: to_upper and ToUpper.
func squash(s string) string { return strings.ToLower(strings.ReplaceAll(s, "_", "")) }

// findMember finds where a program wrote pkg.member, in either spelling.
func findMember(source, pkg, member string) (line, col int, ok bool) {
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(pkg) + `\.(\w+)`)
	for i, l := range strings.Split(source, "\n") {
		for _, m := range re.FindAllStringSubmatchIndex(l, -1) {
			if squash(l[m[2]:m[3]]) == squash(member) {
				return i + 1, m[0] + 1, true
			}
		}
	}
	return 0, 0, false
}

// wrote reads back the member as the program spelled it at a place.
func wrote(source string, line, col int, pkg string) string {
	l := strings.Split(source, "\n")[line-1]
	rest := l[col-1+len(pkg)+1:]
	end := 0
	for end < len(rest) && (rest[end] == '_' || rest[end] >= '0' && rest[end] <= '9' ||
		rest[end] >= 'a' && rest[end] <= 'z' || rest[end] >= 'A' && rest[end] <= 'Z') {
		end++
	}
	return rest[:end]
}
