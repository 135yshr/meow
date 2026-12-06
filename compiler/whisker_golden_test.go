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

// TestRemovedNumericTypesAreCompileErrors holds Whisker to one integer type
// and one floating-point type: the sized ones are names of nothing, and the
// error says which name to write.
func TestRemovedNumericTypesAreCompileErrors(t *testing.T) {
	for src, want := range map[string]string{
		"b uint8 := 3\n":                   "Unknown type uint8; uint8 is gone: every integer is an Int",
		"fn f(a int32) Int { return a }\n": "Unknown type int32; int32 is gone",
		"r rune := 65\n":                   "Unknown type rune; rune is gone",
		"x byte := 1\n":                    "Unknown type byte; byte is gone",
		"f float32 := 1.5\n":               "Unknown type float32; float32 is gone: every floating-point number is a Float",
		"f float64 := 1.5\n":               "Unknown type float64; float64 is gone: every floating-point number is a Float",
		"print(uint8(3))\n":                "undefined variable uint8; uint8 is gone: every integer is an Int",
		"print(int64(3))\n":                "undefined variable int64; int64 is gone",
		"print(float64(3))\n":              "undefined variable float64; float64 is gone",
		"print([1] |> map(uint16))\n":      "undefined variable uint16; uint16 is gone",
		"x uint := 1u\n":                   "uint is not a type: the built-in types are capitalised, so write UInt",
		"print(uint(3))\n":                 "undefined variable uint; uint is gone: a 64-bit unsigned integer is a UInt",
	} {
		err := compileWhisker(src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error containing %q", src, err, want)
		}
	}
}

// TestAnIntegerLiteralPastInt64IsACompileError: an int is 64 bits, so a
// literal that does not fit is refused rather than wrapped.
func TestAnIntegerLiteralPastInt64IsACompileError(t *testing.T) {
	for src, want := range map[string]string{
		"x := 9223372036854775808\n":       "9223372036854775808 overflows int",
		"x := 18446744073709551615\n":      "18446744073709551615 overflows int",
		"print(99999999999999999999999)\n": "99999999999999999999999 overflows int",
	} {
		err := compileWhisker(src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error containing %q", src, err, want)
		}
	}
	c := compiler.New(nil)
	_, err := c.CompileToGo("nya(9223372036854775808)\n", "prog.nyan")
	if err == nil || !strings.Contains(err.Error(), "9223372036854775808 overflows int") {
		t.Errorf("meow: got %v, want the literal refused", err)
	}
	if err := compileWhisker("x := 9223372036854775807\nprint(x)\n"); err != nil {
		t.Errorf("the largest int is a literal: %v", err)
	}
}

// TestADeclaredTypeTakesANumericTypesName holds a struct or new type the
// program names uint8 to being that, not the predeclared numeric type.
func TestADeclaredTypeTakesANumericTypesName(t *testing.T) {
	for _, src := range []string{
		"type uint8 struct { v Int }\nx := uint8(1)\nprint(x.v)\n",
		"type uint8 String\nx := uint8(\"a\")\nprint(x.value)\n",
	} {
		if err := compileWhisker(src); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
}
