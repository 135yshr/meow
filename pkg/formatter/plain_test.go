package formatter

import "github.com/135yshr/meow/pkg/dialect"

// plain and plainIn format without the rewrites of deprecated style (a
// `return` that can go, a retired marker), for the tests of everything else
// the formatter does, which are written with `return` and would not survive
// it. returns_test.go tests those rewrites.
func plain(source, filename string) string {
	return formatSource(dialect.Meow, source, filename, false)
}

func plainIn(d *dialect.Dialect, source, filename string) string {
	return formatSource(d, source, filename, false)
}
