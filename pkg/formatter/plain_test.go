package formatter

import "github.com/135yshr/meow/pkg/dialect"

// plain formats without the rewrites of deprecated style (a `bring` that can
// go, a retired marker), for the tests of everything else the formatter does.
// returns_test.go tests those rewrites.
func plain(source, filename string) string {
	return formatSource(dialect.Meow, source, filename, false)
}
