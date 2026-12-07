package compiler_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// A Go type written as a call converts to it (#325): time.Duration(5) is a
// Duration, and has the methods of one.
func TestAGoTypeIsConvertedToWhenCalled(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"prints as the number", "nab go \"time\"\nnya(time.Duration(5))\n", "5\n"},
		{"a method of it", "nab go \"time\"\nnya(time.Duration(90000000000).string())\n", "1m30s\n"},
		{"from a variable", "nab go \"time\"\nnyan n = 90\nnya((time.Duration(n) * time.second).string())\n", "1m30s\n"},
		{"a month", "nab go \"time\"\nnya(time.Month(3).string())\n", "March\n"},
		{"another type with the same representation", "nab go \"time\"\nnya(time.Month(time.Duration(2)).string())\n", "February\n"},
		{"a file mode", "nab go \"os\"\nnya(os.FileMode(420).string())\n", "-rw-r--r--\n"},
		{"in a typed function", "nab go \"time\"\npounce meow wait(n int) string {\n  time.Duration(n).string()\n}\nnya(wait(1500000000))\n", "1.5s\n"},
		{"in a typed function, as an int", "nab go \"time\"\npounce meow nanos(n int) int {\n  time.Duration(n) * 2\n}\nnya(nanos(21))\n", "42\n"},
		{"in a pure function", "nab go \"time\"\nmeow label(n int) string {\n  time.Duration(n).string()\n}\nnya(label(60000000000))\n", "1m0s\n"},
		{"passed on to Go", "nab go \"time\"\nnyan t = time.unix(0, 0).add(time.Duration(5000000000))\nnya(t.unix())\n", "5\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBinary(t, dialect.Meow, tt.src)
			if got.status != 0 || got.stdout != tt.want {
				t.Errorf("status %d, stdout %q, stderr %q, want %q", got.status, got.stdout, got.stderr, tt.want)
			}
		})
	}
}

// The same in Whisker.
func TestAGoTypeIsConvertedToWhenCalledInWhisker(t *testing.T) {
	src := "import go \"time\"\n\nn := 90\nprint(time.Duration(n) * time.second)\nprint(time.Duration(90000000000).string())\nprint(time.Month(3).string())\n"
	got := runBinary(t, dialect.Whisker, src)
	if got.status != 0 || got.stdout != "90000000000\n1m30s\nMarch\n" {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// A value that does not fit the type is a defect at run time, not a wrapped
// number.
func TestConvertingOutOfRangeIsADefect(t *testing.T) {
	got := runBinary(t, dialect.Meow, "nab go \"os\"\nnyan n = 0 - 1\nnya(os.FileMode(n))\n")
	if got.status == 0 || !strings.Contains(got.stderr, "does not fit") || !strings.Contains(got.stderr, "os.FileMode") {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// What is wrong with a conversion is said before the program is built.
func TestAWrongGoTypeConversionIsRefusedBeforeTheBuild(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"lowercase", "nab go \"time\"\nnya(time.duration(5))\n", "time.duration is a Go type; write time.Duration(5)"},
		{"a float", "nab go \"time\"\nnya(time.Duration(1.5))\n", "Cannot convert float to time.Duration"},
		{"text", "nab go \"time\"\nnya(time.Duration(\"x\"))\n", "Cannot convert string to time.Duration"},
		{"a struct", "nab go \"net/url\"\nnya(url.URL(\"x\"))\n", "url.URL is a Go type, not a value, so it cannot be used as one"},
		{"two arguments", "nab go \"time\"\nnya(time.Duration(1, 2))\n", "time.Duration converts one value but got 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "p.nyan")
			if err := os.WriteFile(path, []byte(tt.src), 0o644); err != nil {
				t.Fatal(err)
			}
			err := compiler.New(nil).Build(path, filepath.Join(dir, "prog"))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want one containing %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "go build failed") {
				t.Errorf("the refusal came from go build, not from the checker: %v", err)
			}
		})
	}
}
