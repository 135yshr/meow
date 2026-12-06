package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

type migrateCase struct {
	d        *dialect.Dialect
	in, want string // want is empty when nothing should change
}

func runMigrate(t *testing.T, cases map[string]migrateCase) {
	t.Helper()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			want := tc.want
			if want == "" {
				want = tc.in
			}
			got := plainIn(tc.d, tc.in, "t")
			if got != want {
				t.Errorf("formatted\n%s\nwant\n%s", got, want)
			}
			if again := plainIn(tc.d, got, "t"); again != got {
				t.Errorf("not idempotent:\n%s\nthen\n%s", got, again)
			}
		})
	}
}

// A source that does not parse is not touched beyond formatting.
func TestFormatLeavesASourceThatDoesNotParse(t *testing.T) {
	in := "fn f( {\n  fail(\"x\")\n}\n"
	got := plainIn(dialect.Whisker, in, "t")
	if want := "fn f({\n  fail(\"x\")\n}\n"; got != want {
		t.Errorf("formatted %q, want %q", got, want)
	}
}
