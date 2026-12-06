package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/gopkg"
)

// stubSource stands in for the toolchain in the build directory: it answers
// with the names of the packages it was told about, and notes what the
// directory held when it was asked for the first time.
type stubSource struct {
	names map[string][]string
	// dir, goMod and mainGo describe the build directory when it was first
	// given a Source.
	dir    string
	goMod  bool
	mainGo string
	calls  int
}

func (s *stubSource) Package(path string) (gopkg.Package, error) {
	return gopkg.Package{Info: gopkg.Info{ImportPath: path}, Exports: s.names[path]}, nil
}

// inject sets newGoSource on c and returns the stub it hands out, which
// records the build directory it was made for.
func inject(c *Compiler) *stubSource {
	stub := &stubSource{names: map[string][]string{"time": {"RFC3339", "Now", "Date", "UTC"}}}
	c.newGoSource = func(dir string) gopkg.Source {
		stub.calls++
		stub.dir = dir
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			stub.goMod = true
		}
		if b, err := os.ReadFile(filepath.Join(dir, "main.go")); err == nil {
			stub.mainGo = string(b)
		}
		return stub
	}
	return stub
}

func writeProgram(t *testing.T, name, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// checkPrepared is what every way of building asserts of the injected source.
func checkPrepared(t *testing.T, stub *stubSource) {
	t.Helper()
	if stub.calls != 1 {
		t.Fatalf("newGoSource called %d times, want once", stub.calls)
	}
	if !stub.goMod {
		t.Error("go.mod was not in the directory when the names were read")
	}
	if !strings.Contains(stub.mainGo, `_ "time"`) {
		t.Errorf("the directory held no stub importing time:\n%s", stub.mainGo)
	}
}

func TestBuildTestReadsGoNamesFromAPreparedBuildDirectory(t *testing.T) {
	c := New(nil)
	c.SetDialect(dialect.Whisker)
	stub := inject(c)
	path := writeProgram(t, "p_test.wsk", "import go \"time\"\n\nfn testLayout() {\n  assertEq(time.rfc3339, \"2006-01-02T15:04:05Z07:00\")\n}\n")
	bin := filepath.Join(t.TempDir(), "p")
	if err := c.BuildTest(path, bin); err != nil {
		t.Fatal(err)
	}
	checkPrepared(t, stub)
	if _, err := os.Stat(bin); err != nil {
		t.Errorf("the binary was not built: %v", err)
	}
}

func TestRunFuzzReadsGoNamesFromAPreparedBuildDirectory(t *testing.T) {
	c := New(nil)
	stub := inject(c)
	path := writeProgram(t, "p.nyan", "nab go \"time\"\nmeow fuzz_a(x int) {\n  expect(time.rfc3339, \"2006-01-02T15:04:05Z07:00\")\n}\n")
	if err := c.RunFuzz(path, "1x"); err != nil {
		t.Fatal(err)
	}
	checkPrepared(t, stub)
}

func TestRunMutationTestReadsGoNamesFromAPreparedBuildDirectory(t *testing.T) {
	c := New(nil)
	stub := inject(c)
	src := writeProgram(t, "m.nyan", "nab go \"time\"\nmeow layout() string {\n  bring time.rfc3339\n}\nmeow twice(x int) int {\n  bring x * 2\n}\n")
	test := writeProgram(t, "m_test.nyan", "meow test_twice() {\n  expect(twice(2), 4)\n  expect(layout(), \"2006-01-02T15:04:05Z07:00\")\n}\n")
	if err := c.RunMutationTest(src, []string{test}); err != nil {
		t.Fatal(err)
	}
	checkPrepared(t, stub)
}

// Starts Green: a program with no `nab go` never needs the names, and keeps the
// flow it had.
func TestNoGoImportMeansNoNamesAreRead(t *testing.T) {
	c := New(nil)
	stub := inject(c)
	path := writeProgram(t, "p.nyan", "nya(1)\n")
	if err := c.Build(path, filepath.Join(t.TempDir(), "p")); err != nil {
		t.Fatal(err)
	}
	if stub.calls != 0 {
		t.Errorf("newGoSource called %d times for a program that imports no Go", stub.calls)
	}
}

// The pinned versions are fetched before the names are read, so a pin that
// cannot be had is the error, not a complaint about a member of a package that
// was never there.
func TestAPinThatCannotBeFetchedIsReportedBeforeAMemberIsLookedUp(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	c := New(nil)
	stub := inject(c)
	path := writeProgram(t, "p.nyan", "nab go \"example.invalid/x@v1.0.0\" tag x\nnya(x.bad_member())\n")
	err := c.Build(path, filepath.Join(t.TempDir(), "p"))
	if err == nil || !strings.Contains(err.Error(), "example.invalid/x@v1.0.0") {
		t.Fatalf("got %v, want the fetch error naming the pin", err)
	}
	if stub.calls != 0 {
		t.Errorf("names were read (%d) although the pin could not be fetched", stub.calls)
	}
}

// A member that is not there stops the build with its own message, which says
// where it is and what was written, rather than a go build failure.
func TestBuildRefusesAMemberThePackageLacks(t *testing.T) {
	for _, tt := range []struct {
		d    *dialect.Dialect
		name string
		src  string
		want string
	}{
		{dialect.Meow, "p.nyan", "nab go \"time\"\nnya(time.nope())\n", "Hiss!"},
		{dialect.Whisker, "p.wsk", "import go \"time\"\n\nprint(time.nope())\n", "error:"},
	} {
		t.Run(tt.d.Name, func(t *testing.T) {
			c := New(nil)
			c.SetDialect(tt.d)
			err := c.Build(writeProgram(t, tt.name, tt.src), filepath.Join(t.TempDir(), "p"))
			if err == nil {
				t.Fatal("want an error")
			}
			for _, w := range []string{tt.name + ":", "time.nope", `"time"`, tt.want} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
			if strings.Contains(err.Error(), "go build failed") {
				t.Errorf("error %q is a go build failure", err)
			}
		})
	}
}

// The names are read from a directory that is already a module and imports the
// program's Go packages, which is what lets go list reach one that has to be
// fetched; the same directory then gets the real main.go and is built.
func TestBuildReadsGoNamesFromAPreparedBuildDirectory(t *testing.T) {
	c := New(nil)
	c.SetDialect(dialect.Whisker)
	stub := inject(c)
	path := writeProgram(t, "p.wsk", "import go \"time\"\n\nprint(time.date(2026, 1, 2, 3, 4, 5, 0, time.utc).format(time.rfc3339))\n")
	bin := filepath.Join(t.TempDir(), "p")
	if err := c.Build(path, bin); err != nil {
		t.Fatal(err)
	}
	if stub.calls != 1 {
		t.Fatalf("newGoSource called %d times, want once", stub.calls)
	}
	if !stub.goMod {
		t.Error("go.mod was not in the directory when the names were read")
	}
	if !strings.Contains(stub.mainGo, `_ "time"`) {
		t.Errorf("the directory held no stub importing time:\n%s", stub.mainGo)
	}
	if _, err := os.Stat(bin); err != nil {
		t.Errorf("the binary was not built: %v", err)
	}
}
