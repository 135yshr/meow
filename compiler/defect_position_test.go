package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A broken beg is reported at the call that broke it where both
// backends can know the call, and at the statement it is in where they cannot
// (#240). The two backends must say the same thing in every shape of call, so
// each shape here is run both ways and held to the same report.

const (
	posClampMeow = "meow clamp(x int, lo int, hi int) int\n  beg lo <= hi\n{\n  x\n}\n"
	posZeroMeow  = "meow zero() int\n  beg 1 > 2\n{\n  1\n}\n"
	posOneMeow   = "meow pos(x int) int\n  beg x > 0\n{\n  x\n}\n"
)

func TestACallsPositionIsTheSameInBothBackends(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
		pos  string
	}{
		{"meow direct call", dialect.Meow, posClampMeow + "nya(\"x\", clamp(1, 5, 2))\n", "6:10"},
		{"meow zero arguments", dialect.Meow, posZeroMeow + "nya(\"x\", zero())\n", "6:10"},
		{"meow pipe into a call", dialect.Meow, posClampMeow + "nya(1 |=| clamp(5, 2))\n", "6:11"},
		{"meow pipe into a name", dialect.Meow, posOneMeow + "nya(1 + (0 - 1 |=| pos))\n", "6:20"},
		{"meow partial application", dialect.Meow, posClampMeow + "nya(\"x\", lick([2], clamp(1, 5)))\n", "6:1"},
		{"meow a function value", dialect.Meow, posClampMeow + "nyan g = clamp\nnya(\"x\", g(1, 5, 2))\n", "7:1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bin := runBinary(t, tt.d, tt.src)
			interp := runInterp(t, tt.d, tt.src)
			want := "prog" + tt.d.Ext + ":" + tt.pos + ":"
			for name, got := range map[string]defectOutcome{"compiled": bin, "interpreted": interp} {
				if got.status != 3 || !strings.HasPrefix(got.stderr, want) {
					t.Errorf("%s: status %d, stderr %q, want it to start with %q", name, got.status, got.stderr, want)
				}
			}
			if bin.stderr != interp.stderr {
				t.Errorf("the backends differ:\ncompiled:    %s\ninterpreted: %s", bin.stderr, interp.stderr)
			}
		})
	}
}

// A violation that betray took does not leave the program pointing inside the
// function that broke its contract: a failure after it is reported where it
// happened.
func TestAFailureAfterARecoveredViolationIsReportedWhereItHappened(t *testing.T) {
	for _, tt := range []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "meow abs(x int) int\n  vow prey >= 0\n{\n  nyan y = x\n  y\n}\nexpect(betray(paw() { abs(0 - 3) }).kind, \"beg\")\n", "prog.nyan:7:1:"},
		{dialect.Meow, posClampMeow + "expect(betray(paw() { clamp(1, 5, 2) }).kind, \"vow\")\n", "prog.nyan:6:1:"},
	} {
		bin := runBinary(t, tt.d, tt.src)
		interp := runInterp(t, tt.d, tt.src)
		for name, got := range map[string]defectOutcome{"compiled": bin, "interpreted": interp} {
			if got.status != 1 || !strings.HasPrefix(got.stderr, tt.want) {
				t.Errorf("%s %s: status %d, stderr %q, want it to start with %q", tt.d.Name, name, got.status, got.stderr, tt.want)
			}
		}
	}
}
