package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/leanexport"
)

// exportFormats are the formats `export` can write.
var exportFormats = []string{"lean"}

func runExportCommand(args []string) {
	os.Exit(runExport(args, os.Stdout, os.Stderr))
}

// runExport writes the pure functions of a file, and the theorems their
// contracts state, in another language's syntax. It answers the exit status.
func runExport(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "Hiss! Please say which format to export to (%s), nya~\n", strings.Join(exportFormats, ", "))
		return 1
	}
	format := args[0]
	if format != "lean" {
		fmt.Fprintf(stderr, "Hiss! Cannot export to %q: the formats are %s, nya~\n", format, strings.Join(exportFormats, ", "))
		return 1
	}

	var file, out string
	for i := 1; i < len(args); i++ {
		switch {
		case args[i] == "-o":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "Hiss! -o needs a file name, nya~")
				return 1
			}
			i++
			out = args[i]
		case strings.HasPrefix(args[i], "-o="):
			out = strings.TrimPrefix(args[i], "-o=")
		case strings.HasPrefix(args[i], "-"):
			fmt.Fprintf(stderr, "Hiss! Unknown flag for export: %s, nya~\n", args[i])
			return 1
		case file != "":
			fmt.Fprintln(stderr, "Hiss! export takes one file, nya~")
			return 1
		default:
			file = args[i]
		}
	}
	if file == "" {
		fmt.Fprintln(stderr, say("Hiss! Please specify a .nyan file, nya~"))
		return 1
	}

	source, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(stderr, "Hiss! Cannot read %s, nya~: %v\n", file, err)
		return 1
	}
	checkSource(file)
	prog, perrs := parseFile(string(source), file)
	if len(perrs) > 0 {
		for _, e := range perrs {
			fmt.Fprintln(stderr, e)
		}
		return 1
	}
	info, terrs := checker.NewWithDialect(d).Check(prog)
	if len(terrs) > 0 {
		for _, e := range terrs {
			fmt.Fprintln(stderr, e)
		}
		return 1
	}

	res := leanexport.Export(prog, info, leanexport.Options{
		Theorems: true,
		Language: strings.ToUpper(d.Name[:1]) + d.Name[1:],
		Tool:     d.Name,
	})
	for _, s := range res.Skipped {
		fmt.Fprintf(stderr, "skipped: %s (%s)\n", s.Func, s.Reason)
	}
	if len(res.Exported) == 0 {
		fmt.Fprintln(stderr, "Hiss! No functions to export: a function needs to be pure and to use only what Lean can say, nya~")
		return 1
	}
	if out != "" {
		if err := os.WriteFile(out, []byte(res.Source), 0o644); err != nil {
			fmt.Fprintf(stderr, "Hiss! Cannot write %s, nya~: %v\n", out, err)
			return 1
		}
		return 0
	}
	// A destination that cannot take the whole file leaves a partial one, which
	// must not pass for an export that worked.
	if _, err := fmt.Fprint(stdout, res.Source); err != nil {
		fmt.Fprintf(stderr, "Hiss! Cannot write the Lean file, nya~: %v\n", err)
		return 1
	}
	return 0
}
