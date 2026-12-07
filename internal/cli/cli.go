package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/linter"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// d is the dialect this CLI reads, and the build it reports.
var (
	d       *dialect.Dialect
	version string
	commit  string
	date    string
)

// BuildInfo is what the release build stamps into a binary.
type BuildInfo struct {
	Version, Commit, Date string
}

// Main runs the command line of a dialect's tool: meow for meow, whisker for
// Whisker. Every subcommand works the same way in both; only the file
// extension, the names in messages, and how a file is read differ.
func Main(dl *dialect.Dialect, b BuildInfo) {
	d = dl
	version, commit, date = b.Version, b.Commit, b.Date

	// Let the compiler pin the runtime module to this binary's version when it
	// generates a go.mod outside the meow source tree.
	compiler.Version = version

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Anything after the .nyan file of a run belongs to the program, so meow's
	// own flags are only looked for ahead of it. A program is entitled to its
	// own -v, and reading it here would leave env.haul unable to see it.
	args := os.Args[1:]
	ours, theirs := splitAtRunTarget(args)
	programArguments = theirs

	verbose := false
	filtered := make([]string, 0, len(ours))
	for _, a := range ours {
		if a == "--verbose" || a == "-v" {
			verbose = true
		} else {
			filtered = append(filtered, a)
		}
	}
	args = filtered

	logLevel := slog.LevelInfo
	if verbose {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel}))

	c := compiler.New(logger)
	c.SetDialect(d)

	switch args[0] {
	case "help":
		if len(args) >= 2 {
			printSubcommandHelp(args[1])
		} else {
			printUsage()
		}
	case "version":
		fmt.Printf("%s version %s (commit: %s, built: %s)\n", d.Name, version, commit, date)
	case "run":
		if len(args) < 2 {
			fmt.Fprintln(errOut, say("Hiss! Please specify a .nyan file, nya~"))
			os.Exit(1)
		}
		checkSource(args[1])
		runProgram(c, args[1])
	case "build":
		if len(args) < 2 {
			fmt.Fprintln(errOut, say("Hiss! Please specify a .nyan file, nya~"))
			os.Exit(1)
		}
		checkSource(args[1])
		output := ""
		if len(args) >= 4 && args[2] == "-o" {
			output = args[3]
		}
		if err := c.Build(args[1], output); err != nil {
			report(errOut, err)
			os.Exit(1)
		}
		fmt.Fprintln(outOut, "Build complete, nya~!")
	case "transpile":
		if len(args) < 2 {
			fmt.Fprintln(errOut, say("Hiss! Please specify a .nyan file, nya~"))
			os.Exit(1)
		}
		checkSource(args[1])
		source, err := os.ReadFile(args[1])
		if err != nil {
			cannotRead(errOut, args[1], err)
			os.Exit(1)
		}
		code, err := c.CompileToGo(string(source), args[1])
		if err != nil {
			report(errOut, err)
			os.Exit(1)
		}
		fmt.Print(code)
	case "test":
		runTestCommand(c, args[1:])
	case "fmt":
		runFmtCommand(args[1:])
	case "lint":
		runLintCommand(args[1:])
	case "verify":
		runVerifyCommand(args[1:])
	case "guard":
		runGuardCommand(args[1:])
	case "check":
		runCheckCommand(args[1:])
	case "export":
		runExportCommand(args[1:])
	default:
		// Treat as "run" if the argument looks like a file
		if len(args) >= 1 && args[0] != "" && args[0][0] != '-' {
			checkSource(args[0])
			runProgram(c, args[0])
		} else {
			printUsage()
			os.Exit(1)
		}
	}
}

// runProgram compiles and runs a .nyan file, handing it everything typed after
// its path and answering with the status it ended on.
//
// A program's status is how it tells a shell, cron or a CI step what it found,
// so passing it through matters as much as running the program at all. A
// failure to build reports 1, since nothing ran to have a status of its own.
func runProgram(c *compiler.Compiler, nyanPath string) {
	if err := c.Run(nyanPath, programArguments...); err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			// The program has already said whatever it had to say.
			os.Exit(exit.ExitCode())
		}
		report(errOut, err)
		os.Exit(1)
	}
}

// programArguments holds what was typed after the .nyan file of a run, for the
// program to read through env.haul.
var programArguments []string

// splitAtRunTarget divides a command line into meow's own arguments and the
// ones belonging to a program it is being asked to run.
//
// Only `meow run prog.nyan ...` and the bare `meow prog.nyan ...` form have a
// program to hand arguments to; every other subcommand takes .nyan paths as its
// own arguments and is left whole.
func splitAtRunTarget(args []string) (ours, theirs []string) {
	command := ""
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			command = a
			break
		}
	}
	if command != "run" && !strings.HasSuffix(command, d.Ext) {
		return args, nil
	}
	for i, a := range args {
		if strings.HasSuffix(a, d.Ext) {
			return args[:i+1], args[i+1:]
		}
	}
	return args, nil
}

func runTestCommand(c *compiler.Compiler, args []string) {
	var files []string
	fuzz := false
	fuzzTime := ""
	mutate := false
	cover := false
	coverProfile := ""
	propSeed, propCount := "", ""
	seedGiven, countGiven := false, false

	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-seed" || args[i] == "-prop-count":
			if i+1 >= len(args) {
				fmt.Fprintf(errOut, "Hiss! %s needs a value, nya~\n", args[i])
				os.Exit(1)
			}
			i++
			if args[i-1] == "-seed" {
				propSeed, seedGiven = args[i], true
			} else {
				propCount, countGiven = args[i], true
			}
		case strings.HasPrefix(args[i], "-seed="):
			propSeed, seedGiven = strings.TrimPrefix(args[i], "-seed="), true
		case strings.HasPrefix(args[i], "-prop-count="):
			propCount, countGiven = strings.TrimPrefix(args[i], "-prop-count="), true
		case args[i] == "-fuzz":
			fuzz = true
		case args[i] == "-fuzztime":
			if i+1 < len(args) {
				i++
				fuzzTime = args[i]
			}
		case args[i] == "-mutate":
			mutate = true
		case args[i] == "-cover":
			cover = true
		case strings.HasPrefix(args[i], "-coverprofile="):
			coverProfile = strings.TrimPrefix(args[i], "-coverprofile=")
			cover = true
		case args[i] == "-coverprofile":
			if i+1 < len(args) {
				i++
				coverProfile = args[i]
				cover = true
			}
		default:
			if args[i] != "" && args[i][0] != '-' {
				files = append(files, args[i])
			}
		}
	}

	if cover {
		c.EnableCoverage(coverProfile)
	}

	if countGiven {
		n, err := strconv.Atoi(propCount)
		if err != nil || n < 1 {
			fmt.Fprintf(errOut, "Hiss! -prop-count must be 1 or more, got %q, nya~\n", propCount)
			os.Exit(1)
		}
		c.SetPropCount(n)
	}
	if seedGiven {
		n, err := strconv.ParseUint(propSeed, 10, 64)
		if err != nil {
			fmt.Fprintf(errOut, "Hiss! -seed must be a non-negative whole number, got %q, nya~\n", propSeed)
			os.Exit(1)
		}
		c.SetPropSeed(n)
	}

	if fuzz {
		if len(files) == 0 {
			var err error
			files, err = discoverFuzzFiles(".")
			if err != nil {
				report(errOut, err)
				os.Exit(1)
			}
		} else {
			var err error
			files, err = resolveFuzzPaths(files)
			if err != nil {
				report(errOut, err)
				os.Exit(1)
			}
		}
		if len(files) == 0 {
			fmt.Fprintln(errOut, "Hiss! No fuzz files found, nya~")
			os.Exit(1)
		}
		for _, f := range files {
			checkSource(f)
			fmt.Fprintf(os.Stdout, "=== Fuzzing %s ===\n", f)
			if err := c.RunFuzz(f, fuzzTime); err != nil {
				report(errOut, err)
				os.Exit(1)
			}
		}
		return
	}

	if mutate {
		runMutateCommand(c, files)
		return
	}

	if len(files) == 0 {
		var err error
		files, err = discoverTestFiles(".")
		if err != nil {
			report(errOut, err)
			os.Exit(1)
		}
	} else {
		var err error
		files, err = resolveTestPaths(files)
		if err != nil {
			report(errOut, err)
			os.Exit(1)
		}
	}

	if len(files) == 0 {
		fmt.Fprintln(errOut, "Hiss! No test files found, nya~")
		os.Exit(1)
	}

	if coverProfile != "" {
		if err := os.WriteFile(coverProfile, []byte("mode: set\n"), 0o644); err != nil {
			fmt.Fprintf(errOut, "Hiss! Cannot write coverage profile header, nya~: %v\n", err)
			os.Exit(1)
		}
	}

	hasFailure := false
	for _, f := range files {
		checkSource(f)
		fmt.Fprintf(os.Stdout, "=== Testing %s ===\n", f)
		if err := c.RunTest(f); err != nil {
			hasFailure = true
			reportTestError(errOut, err)
		}
	}
	if hasFailure {
		os.Exit(1)
	}
}

// reportTestError says what went wrong with a test file, unless the file's own
// test binary has already said it.
//
// A binary that ran and failed has named the tests it failed and counted them,
// so its exit status adds nothing. Everything else — a file the checker turned
// down, a build that never finished — stopped before the binary existed, and
// saying nothing left the file failing without a word about why.
//
// The two are told apart by which stage failed, not by the kind of error: a
// `go build` that dies also comes back as an exit status, and one that dies
// without a word of its own has to be reported or nothing is.
func reportTestError(stderr io.Writer, err error) {
	if err == nil {
		return
	}
	if _, ok := errors.AsType[*compiler.TestsFailed](err); ok {
		return
	}
	report(stderr, err)
}

func discoverFiles(dir, pattern string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return nil, fmt.Errorf("Hiss! Cannot search for files, nya~: %w", err)
	}
	return matches, nil
}

func discoverFilesRecursive(root string, match func(string) bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && match(d.Name()) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("Hiss! Cannot search for files, nya~: %w", err)
	}
	return files, nil
}

func resolvePaths(patterns []string, discover, discoverRecursive func(string) ([]string, error)) ([]string, error) {
	var result []string
	seen := make(map[string]struct{})
	add := func(paths []string) {
		for _, p := range paths {
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			result = append(result, p)
		}
	}
	for _, p := range patterns {
		if strings.HasSuffix(p, "/...") || strings.HasSuffix(p, string(filepath.Separator)+"...") {
			root := strings.TrimSuffix(p, "/...")
			root = strings.TrimSuffix(root, string(filepath.Separator)+"...")
			if root == "." || root == "" {
				root = "."
			}
			found, err := discoverRecursive(root)
			if err != nil {
				return nil, err
			}
			add(found)
		} else {
			info, err := os.Stat(p)
			if err != nil {
				add([]string{p})
				continue
			}
			if info.IsDir() {
				found, err := discover(p)
				if err != nil {
					return nil, err
				}
				add(found)
			} else {
				add([]string{p})
			}
		}
	}
	return result, nil
}

func discoverTestFiles(dir string) ([]string, error) {
	return discoverFiles(dir, "*_test"+d.Ext)
}

func discoverTestFilesRecursive(root string) ([]string, error) {
	return discoverFilesRecursive(root, func(name string) bool {
		return strings.HasSuffix(name, "_test"+d.Ext)
	})
}

func resolveTestPaths(patterns []string) ([]string, error) {
	return resolvePaths(patterns, discoverTestFiles, discoverTestFilesRecursive)
}

func discoverFuzzFiles(dir string) ([]string, error) {
	return discoverFiles(dir, d.Prefixes.Fuzz+"*"+d.Ext)
}

func discoverFuzzFilesRecursive(root string) ([]string, error) {
	return discoverFilesRecursive(root, func(name string) bool {
		return strings.HasPrefix(name, d.Prefixes.Fuzz) && strings.HasSuffix(name, d.Ext)
	})
}

func resolveFuzzPaths(patterns []string) ([]string, error) {
	return resolvePaths(patterns, discoverFuzzFiles, discoverFuzzFilesRecursive)
}

func runFmtCommand(args []string) {
	write := false
	var files []string
	for _, a := range args {
		switch {
		case a == "-w":
			write = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(errOut, "Hiss! Unknown flag for fmt: %s, nya~\n", a)
			os.Exit(1)
		default:
			files = append(files, a)
		}
	}

	if len(files) == 0 {
		fmt.Fprintln(errOut, say("Hiss! Please specify .nyan files to format, nya~"))
		os.Exit(1)
	}

	for _, f := range files {
		source, err := os.ReadFile(f)
		if err != nil {
			cannotRead(errOut, f, err)
			os.Exit(1)
		}
		checkSource(f)
		// The syntax is migrated first, then Go struct fields written as
		// indexes become dots. Files with no `nab go` never reach the toolchain.
		formatted := compiler.FormatWithGoFields(string(source), f, d)
		if write {
			if _, err := writeFormatted(f, string(source), formatted); err != nil {
				fmt.Fprintf(errOut, "Hiss! Cannot write %s, nya~: %v\n", f, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(formatted)
		}
	}
}

func runLintCommand(args []string) {
	var patterns []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(errOut, "Hiss! Unknown flag for lint: %s, nya~\n", a)
			os.Exit(1)
		}
		patterns = append(patterns, a)
	}

	files, err := resolveLintPaths(patterns)
	if err != nil {
		report(errOut, err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Fprintln(errOut, say("Hiss! No .nyan files found, nya~"))
		os.Exit(1)
	}

	l := linter.NewWithDialect(d)
	hasIssues := false

	for _, f := range files {
		source, err := os.ReadFile(f)
		if err != nil {
			cannotRead(errOut, f, err)
			os.Exit(1)
		}
		checkSource(f)
		prog, parseErrs := parseFile(string(source), f)
		if len(parseErrs) > 0 {
			for _, e := range parseErrs {
				fmt.Fprintln(errOut, e)
			}
			hasIssues = true
			continue
		}
		diags := l.Lint(prog)
		for _, d := range diags {
			fmt.Fprintln(errOut, d)
			hasIssues = true
		}
	}

	if hasIssues {
		os.Exit(1)
	}
}

func discoverNyanFiles(dir string) ([]string, error) {
	return discoverFiles(dir, "*"+d.Ext)
}

func discoverNyanFilesRecursive(root string) ([]string, error) {
	return discoverFilesRecursive(root, func(name string) bool {
		return strings.HasSuffix(name, d.Ext)
	})
}

func resolveLintPaths(patterns []string) ([]string, error) {
	if len(patterns) == 0 {
		return discoverNyanFiles(".")
	}
	return resolvePaths(patterns, discoverNyanFiles, discoverNyanFilesRecursive)
}

func runMutateCommand(c *compiler.Compiler, files []string) {
	// Explicit mode: first file is source, rest are test files.
	if len(files) >= 2 && !isPattern(files[0]) {
		for _, f := range files {
			checkSource(f)
		}
		if err := c.RunMutationTest(files[0], files[1:]); err != nil {
			report(errOut, err)
			os.Exit(1)
		}
		return
	}

	// Auto-discovery mode: resolve patterns to find test files,
	// then infer source files by stripping _test suffix.
	var testFiles []string
	if len(files) == 0 {
		var err error
		testFiles, err = discoverTestFiles(".")
		if err != nil {
			report(errOut, err)
			os.Exit(1)
		}
	} else {
		var err error
		testFiles, err = resolveTestPaths(files)
		if err != nil {
			report(errOut, err)
			os.Exit(1)
		}
	}

	if len(testFiles) == 0 {
		fmt.Fprintln(errOut, "Hiss! No test files found, nya~")
		os.Exit(1)
	}

	// Group test files by their inferred source file.
	type mutationPair struct {
		source string
		tests  []string
	}
	pairMap := make(map[string]*mutationPair)
	var pairOrder []string
	var skipped []string

	for _, tf := range testFiles {
		src := inferSourceFile(tf)
		if _, err := os.Stat(src); err != nil {
			skipped = append(skipped, tf)
			continue
		}
		if p, ok := pairMap[src]; ok {
			p.tests = append(p.tests, tf)
		} else {
			pairMap[src] = &mutationPair{source: src, tests: []string{tf}}
			pairOrder = append(pairOrder, src)
		}
	}

	if len(pairOrder) == 0 {
		fmt.Fprintln(errOut, "Hiss! No source files found for mutation testing, nya~")
		fmt.Fprintln(errOut, say("  Each foo_test.nyan needs a matching foo.nyan source file."))
		if len(skipped) > 0 {
			fmt.Fprintf(errOut, "  Skipped %d test file(s) with no matching source.\n", len(skipped))
		}
		os.Exit(1)
	}

	hasFailure := false
	for _, src := range pairOrder {
		pair := pairMap[src]
		fmt.Fprintf(os.Stdout, "=== Mutating %s ===\n", src)
		if err := c.RunMutationTest(pair.source, pair.tests); err != nil {
			report(errOut, err)
			hasFailure = true
		}
	}
	if hasFailure {
		os.Exit(1)
	}
}

// inferSourceFile returns the source file path for a test file.
// e.g. "testdata/math_test.nyan" → "testdata/math.nyan"
func inferSourceFile(testFile string) string {
	dir := filepath.Dir(testFile)
	base := filepath.Base(testFile)
	name := strings.TrimSuffix(base, "_test"+d.Ext)
	return filepath.Join(dir, name+d.Ext)
}

// isPattern returns true if the path contains a glob/recursive pattern.
func isPattern(p string) bool {
	return strings.HasSuffix(p, "/...") ||
		strings.HasSuffix(p, string(filepath.Separator)+"...")
}

func printUsage() {
	fmt.Fprintln(errOut, say(`Meow Language Compiler 🐱

Usage:
  meow <command> [arguments]

Commands:
  run <file.nyan> [args...]    Run a .nyan file, passing args to the program
  build <file.nyan> [-o name]  Build a binary
  transpile <file.nyan>        Show generated Go code
  test [files...]              Run _test.nyan files
  fmt [-w] <files...>          Format .nyan source files
  lint [files/patterns...]     Run static analysis
  verify [files...]            Prove contracts of pure functions with z3
  guard -since <rev> [files]   Report declarations loosened since a git revision
  check [-since <rev>] [files] Run verify -strict and guard together, the CI gate
  export lean <file> [-o out]  Write pure functions and contracts as Lean 4
  version                      Show version info
  help [command]               Show help for a command

  meow <file.nyan>             Shorthand for 'meow run'

Flags:
  --verbose, -v                Enable debug logging

Use "meow help <command>" for more information about a command.`))
}

func printSubcommandHelp(cmd string) {
	helps := map[string]string{
		"run": `Usage: meow run <file.nyan> [program arguments...]

Run a .nyan program. The file is compiled to Go and executed immediately.

Everything after the .nyan file is passed to the program, where env.haul reads
it, so a program may use flags of its own spelling — including -v. meow exits
with whatever status the program ended on.

Examples:
  meow run hello.nyan
  meow run examples/hello.nyan
  meow run check.nyan --target https://example.com`,

		"build": `Usage: meow build <file.nyan> [-o name]

Compile a .nyan file into a standalone binary.

Flags:
  -o <name>  Set the output binary name

Examples:
  meow build hello.nyan
  meow build hello.nyan -o hello`,

		"transpile": `Usage: meow transpile <file.nyan>

Show the generated Go source code without compiling or running it.

Examples:
  meow transpile hello.nyan`,

		"test": `Usage: meow test [flags] [files/patterns...]

Run test files. Without arguments, discovers and runs all *_test.nyan files
in the current directory.

Patterns:
  ./...                  Recursively find all *_test.nyan in current directory
  dir/...                Recursively find all *_test.nyan under dir/
  dir/                   Find *_test.nyan in dir/ (non-recursive)
  file_test.nyan         Run a specific test file

Flags:
  -seed <n>              Seed for the inputs of prop_ functions (printed on failure)
  -prop-count <n>        Inputs per prop_ function (default: 100)
  -fuzz                  Run fuzz tests
  -fuzztime <duration>   Fuzz test duration (default: 10s)
  -mutate                Run mutation tests (explicit or auto-discover pairs)
  -cover                 Enable statement coverage
  -coverprofile=<file>   Write coverage profile to file (Go-compatible format)

Examples:
  meow test
  meow test ./...
  meow test testdata/...
  meow test testdata/
  meow test math_test.nyan
  meow test -seed 42 -prop-count 500 math_test.nyan
  meow test -fuzz math_test.nyan
  meow test -fuzz -fuzztime 30s math_test.nyan
  meow test -mutate math.nyan math_test.nyan
  meow test -mutate ./...
  meow test -cover math_test.nyan
  meow test -coverprofile=coverage.out ./...`,

		"fmt": `Usage: meow fmt [-w] <files...>

Format .nyan source files. By default, prints the formatted output to stdout.

In a file with nab go, fmt calls the Go toolchain to read the types of the Go
packages, so that v["x"] on a Go struct becomes v.x. It stays off the network:
it fetches no module and downloads no toolchain, so a module that is not in the
Go module cache is not read, and v["x"] is left as written. The toolchain's own
messages are not shown.

Flags:
  -w  Write the formatted output back to the file, through a temporary file and
      a rename. A file whose formatted text is the same is not written.

Examples:
  meow fmt hello.nyan
  meow fmt -w hello.nyan
  meow fmt examples/fibonacci.nyan`,

		"export": `Usage: meow export lean <file.nyan> [-o out.lean]

Write the pure functions of a file (those not marked pounce) as Lean 4, so that they
can be proved about there. Each function becomes a def, ordered so that every one comes after
those it calls; for each beg / vow of a function, a theorem whose proof is left as
sorry:

  theorem abs_ensures_1 (x : Int64) (h1 : x > 0) : abs x >= 0 := by sorry

The output goes to standard output, or to the file given with -o. A function that
cannot be written (it uses a litter or a basket, or has a parameter
with no type) is reported on standard error as "skipped: f (reason)". So is
a function with side effects ("skipped: f (has side effects)"), in the order they appear in the file. None of
them changes the exit status; the command fails only when nothing can be written.

Lean's fixed-width integers divide by zero to 0 where Meow raises a Furball, and
wrap around as Meow's do; the file says so where it matters.

Formats:
  lean                   Lean 4

Examples:
  meow export lean abs.nyan
  meow export lean abs.nyan -o Abs.lean`,

		"verify": `Usage: meow verify [-strict] [-timeout <duration>] [files/patterns...]

Prove that no input breaks a contract. For each pure function that has a
contract (requires / ensures, written beg / vow in meow), meow asks the z3 solver
whether some input satisfies every requires and still breaks an ensures. z3 must
be on the PATH.

Each function is reported as one of:
  proved: f                           no input breaks its contract
  counterexample: f (x = -128)        this input does; the exit status is 1
  unknown: f (reason)                 z3 did not decide in time; the exit status is 1
  skipped: f (reason)                 outside what can be proved (recursion,
                                      float, string, litter, basket); no effect on the
                                      exit status, unless -strict is given for a
                                      function with a contract

Integers are bit vectors of their own width, so overflow wraps around as it does
in the program. A division adds a proof that the divisor is not zero.

Flags:
  -strict                Verify every pure function, not only those with a contract:
                         one with none is proved for its divisions and for the
                         requires of the functions it calls. A skipped function with
                         a contract is a failure, and the exit status is 1 (the skipped
                         lines are printed as before; one without a contract is only
                         reported). Check purity strictly too: a pure function may not
                         call a value of no known type, or a method of a Go value
  -timeout <duration>    Time given to z3 for each obligation of a function, so a
                         function with several can take several times as long (default: 10s)

Examples:
  meow verify abs.nyan
  meow verify -strict ./...
  meow verify -timeout 30s ./...`,

		"guard": `Usage: meow guard -since <rev> [files/patterns...]

Report what a change loosened. A person reviews a program's declarations (what a
function promises and what it may do) and the machine checks the rest; guard
finds the declarations that changed for the worse, so that deleting or weakening
one cannot pass unseen. It reads each file as it was at the git revision and as
it is now, and prints one line for each of:
  - a requires / ensures clause (beg / vow in meow) removed or changed; a clause
    is compared as written, so a rewritten one counts, whether stronger or not
  - a pure function made an effect function (pounce in meow)
  - a function that had a contract removed (or renamed)
  - a Go import (nab go) added
Adding a clause, removing an import and removing a function with no contract are
not reported. The exit status is 1 if anything is reported.

With no files, every .nyan file changed since the revision is compared,
including those deleted and those not yet added to git.

Flags:
  -since <rev>           The git revision to compare with (required), such as
                         HEAD, main or a commit; -since=<rev> works too

Examples:
  meow guard -since HEAD
  meow guard -since main ./...
  meow guard -since=v1.2.0 abs.nyan`,

		"check": `Usage: meow check [-since <rev>] [-timeout <duration>] [files/patterns...]

The one gate to put in CI or an agent hook. It runs two steps on the same files,
and always runs both, so every problem is shown and not only the first:
  1. verify -strict: each pure function must be proved, one with no contract too
     (for its divisions and the requires of what it calls), and no function with
     a contract may be skipped or count as a purity failure (see meow verify).
     z3 must be on the PATH.
  2. guard -since <rev>, when -since is given: no declaration may have been
     loosened since that git revision (see meow guard).

The exit status is 1 if either step failed, and 0 if both passed. The last line
says which: "All checks passed" or "check refused this change".

Flags:
  -since <rev>           Also run guard against this git revision; -since=<rev> works too
  -timeout <duration>    Time given to z3 for each obligation (default: 10s);
                         -timeout=<duration> works too

Examples:
  meow check ./...
  meow check -since main ./...
  meow check -since=HEAD abs.nyan`,

		"lint": `Usage: meow lint [files/patterns...]

Run static analysis on .nyan files. Without arguments, checks all *.nyan files
in the current directory.

Patterns:
  ./...                  Recursively check all *.nyan files
  dir/...                Recursively check all *.nyan under dir/
  dir/                   Check *.nyan in dir/ (non-recursive)
  file.nyan              Check a specific file

Rules:
  snake-case             Identifiers must use snake_case
  unused-var             Declared variables must be used
  unreachable-arm        A peek arm the arms before it already cover
  empty-block            Function/if bodies must not be empty
  shadows-builtin        A binding must not take a builtin's name

Examples:
  meow lint hello.nyan
  meow lint ./...
  meow lint examples/`,

		"version": `Usage: meow version

Print the version, commit hash, and build date of the meow compiler.`,

		"help": `Usage: meow help [command]

Show help for the meow compiler or a specific command.

Examples:
  meow help
  meow help run
  meow help build`,
	}

	text, ok := helps[cmd]
	if !ok {
		fmt.Fprintf(errOut, "Hiss! Unknown command %q, nya~\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
	fmt.Fprintln(errOut, say(text))
}

// voiced is a writer that says what is written to it in the dialect's voice
// (dialect.Say) before handing it to w. The tool's own messages go through it;
// a program the tool runs writes to the real stderr and speaks for itself.
type voiced struct{ w func() io.Writer }

func (v voiced) Write(p []byte) (int, error) {
	if d == dialect.Meow {
		return v.w().Write(p)
	}
	if _, err := io.WriteString(v.w(), d.Say(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}

// cannotRead reports a file the tool could not read.
func cannotRead(w io.Writer, name string, err error) {
	report(w, &compiler.ReadError{Path: name, Err: err})
}

// report writes err on a line of its own. A file that could not be read has
// its message put in the dialect's voice before the path and the cause are
// filled in, so neither is ever taken for one of meow's markers.
func report(w io.Writer, err error) {
	if re, ok := errors.AsType[*compiler.ReadError](err); ok && re.Error() == err.Error() {
		sayf(w, re.Message()+"\n", re.Path, re.Err)
		return
	}
	fmt.Fprintln(w, err)
}

// sayf writes a message whose format is in meow's voice and whose arguments
// are names and values: the format is put in the dialect's voice first and the
// arguments are filled in after, so none of them is ever taken for one of
// meow's markers.
func sayf(w io.Writer, format string, args ...any) {
	if v, ok := w.(voiced); ok {
		w = v.w()
	}
	fmt.Fprintf(w, d.Say(format), args...)
}

// errOut is where the tool writes its messages: os.Stderr, as it is at the
// time of writing, in the dialect's voice.
var errOut io.Writer = voiced{func() io.Writer { return os.Stderr }}

// outOut is errOut for the few messages the tool writes to stdout. Data the
// tool writes there (generated Go, formatted source, a Lean file) bypasses it.
var outOut io.Writer = voiced{func() io.Writer { return os.Stdout }}

// say writes a message in the dialect's own words. meow's messages are written
// for meow, so they are left exactly as they are; another dialect's tool names
// itself and its own file extension, and speaks in its own voice.
func say(s string) string {
	if d == dialect.Meow {
		return s
	}
	s = d.Say(s)
	title := strings.ToUpper(d.Name[:1]) + d.Name[1:]
	return strings.NewReplacer(
		".nyan", d.Ext,
		// Words only meow spells this way; whisker writes the neutral ones.
		"requires / ensures, written beg / vow in meow", "requires / ensures",
		"for each beg / vow of a function", "for each requires / ensures of a function",
		"(those not marked pounce)", "(those not marked effect)",
		"clause (beg / vow in meow) removed", "clause removed",
		"an effect function (pounce in meow)", "an effect function",
		"a Go import (nab go) added", "a Go import added",
		"a litter or a basket", "a list or a dict",
		"float, string, litter, basket", "float, string, list, dict",
		"Meow", title,
		"meow", d.Name,
	).Replace(s)
}

// dialects are every dialect a tool might be handed a file of.
var dialects = []*dialect.Dialect{dialect.Meow, dialect.Whisker}

// checkSource stops on a file written in another dialect: whisker does not
// read a .nyan file, and meow does not read a .wsk one.
func checkSource(path string) {
	for _, other := range dialects {
		if other != d && strings.HasSuffix(path, other.Ext) {
			sayf(errOut, "Hiss! %s is a %s file; %s reads %s files, nya~\n", path, other.Name, d.Name, d.Ext)
			os.Exit(1)
		}
	}
}

// parseFile reads one file of the tool's dialect.
func parseFile(source, file string) (*ast.Program, []*parser.ParseError) {
	if d == dialect.Whisker {
		return whisker.Parse(source, file)
	}
	return parser.New(lexer.New(source, file).Tokens()).Parse()
}
