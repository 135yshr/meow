package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// TestWhiskerGoldenFiles builds and runs each program in testdata/whisker
// that has a .golden file, and compares what it prints.
func TestWhiskerGoldenFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "testdata", "whisker", "*.wsk"))
	if err != nil {
		t.Fatal(err)
	}
	c := compiler.New(nil)
	c.SetDialect(dialect.Whisker)
	ran := 0
	for _, file := range files {
		golden := strings.TrimSuffix(file, ".wsk") + ".golden"
		if _, err := os.Stat(golden); err != nil && !*update {
			continue
		}
		ran++
		t.Run(strings.TrimSuffix(filepath.Base(file), ".wsk"), func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "prog")
			build := c.Build
			if strings.HasSuffix(file, "_test.wsk") {
				build = c.BuildTest
			}
			if err := build(file, bin); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			var out bytes.Buffer
			cmd := exec.Command(bin)
			cmd.Stdout = &out
			if err := cmd.Run(); err != nil {
				t.Fatalf("run failed: %v", err)
			}
			if *update {
				if err := os.WriteFile(golden, out.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if out.String() != string(want) {
				t.Errorf("output mismatch:\ngot:\n%s\nwant:\n%s", out.String(), want)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no Whisker golden files")
	}
}

func TestSizedIntegerCompileErrors(t *testing.T) {
	for src, want := range map[string]string{
		"let b uint8 = 300\n":                             "300 overflows uint8",
		"let a int = 1\nlet b uint = 2\nprint(a + b)\n":   "mismatched types int and uint",
		"let a int8 = 1\nlet b int16 = 2\nprint(a < b)\n": "mismatched types int8 and int16",
		"let x = 18446744073709551615\n":                  "18446744073709551615 overflows int",
		"print(uint8(300))\n":                             "300 overflows uint8",
		"let u uint = -1\n":                               "-1 overflows uint",
		"fn f(a uint8) uint8 { return a }\nf(256)\n":      "256 overflows uint8",
	} {
		err := compileWhisker(src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error containing %q", src, err, want)
		}
	}
}

// TestMeowHasNoSizedIntegers holds meow to the integers it always had: a
// sized type's name is not a type there.
func TestMeowHasNoSizedIntegers(t *testing.T) {
	c := compiler.New(nil)
	_, err := c.CompileToGo("nyan x uint8 = 1\nnya(x)\n", "prog.nyan")
	if err == nil || !strings.Contains(err.Error(), "Unknown type uint8") {
		t.Errorf("got %v, want meow to say uint8 is an unknown type", err)
	}
	_, err = c.CompileToGo("nya(uint8(3))\n", "prog.nyan")
	if err == nil || !strings.Contains(err.Error(), "undefined") {
		t.Errorf("got %v, want meow to say uint8 is undefined", err)
	}
}

// TestADeclaredTypeTakesANumericTypesName holds a struct or new type the
// program names uint8 to being that, not the predeclared numeric type.
func TestADeclaredTypeTakesANumericTypesName(t *testing.T) {
	for _, src := range []string{
		"type uint8 struct { v int }\nlet x = uint8(1)\nprint(x.v)\n",
		"type uint8 string\nlet x = uint8(\"a\")\nprint(x.value)\n",
	} {
		if err := compileWhisker(src); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
}
