package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/gopkg"
	"github.com/135yshr/meow/pkg/mutation"
	"github.com/135yshr/meow/pkg/token"
)

// Compiler orchestrates the compilation pipeline.
type Compiler struct {
	logger       *slog.Logger
	coverEnabled bool
	coverProfile string
	// propSeed and propCount, when set, are handed to the test binary for its
	// prop_ functions.
	propSeed  *uint64
	propCount int
	// goPins holds the versions the program pinned its Go imports to, by
	// import path. It is read where the program is, and used where the build's
	// go.mod is written. An import with no pin is left for the toolchain to
	// resolve like any other.
	goPins map[string]string
	// dialect is the surface language read; nil reads meow.
	dialect *dialect.Dialect
	// newGoSource, when set, replaces the go list reader of the build
	// directory, so that a test can see when the directory is read from and
	// answer without a toolchain.
	newGoSource func(dir string) gopkg.Source
}

// New creates a new Compiler.
func New(logger *slog.Logger) *Compiler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Compiler{logger: logger}
}

// propEnv is the seed and the number of cases a test binary is given for its
// prop_ functions, as the environment it reads them from. It is whatever
// -seed and -prop-count set, and nothing when they were not given.
func (c *Compiler) propEnv() []string {
	var env []string
	if c.propSeed != nil {
		env = append(env, "MEOW_PROP_SEED="+strconv.FormatUint(*c.propSeed, 10))
	}
	if c.propCount > 0 {
		env = append(env, "MEOW_PROP_COUNT="+strconv.Itoa(c.propCount))
	}
	return env
}

// SetPropSeed fixes the seed the prop_ functions of a test run draw their
// inputs from.
func (c *Compiler) SetPropSeed(seed uint64) { c.propSeed = &seed }

// SetPropCount sets how many inputs each prop_ function is run on.
func (c *Compiler) SetPropCount(n int) { c.propCount = n }

// EnableCoverage activates statement coverage for test runs.
func (c *Compiler) EnableCoverage(profile string) {
	c.coverEnabled = true
	c.coverProfile = profile
}

// CompileToGo compiles a .nyan file to Go source code.
func (c *Compiler) CompileToGo(source, filename string) (string, error) {
	return c.compileToGo(source, filename, nil)
}

// compileToGo is CompileToGo, reading the names of the program's Go packages
// from site when there is one (see goPackages).
func (c *Compiler) compileToGo(source, filename string, site *buildSite) (string, error) {
	prog, err := c.parse(source, filename)
	if err != nil {
		return "", err
	}

	c.logger.Debug("type checking", "file", filename)
	ch := c.newChecker()
	typeInfo, typeErrs := ch.Check(prog)
	if len(typeErrs) > 0 {
		var msgs []string
		for _, e := range typeErrs {
			msgs = append(msgs, e.Error())
		}
		return "", fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}

	if pinErr := c.recordGoPins(prog); pinErr != nil {
		return "", pinErr
	}

	c.logger.Debug("generating Go code", "file", filename)
	gen := codegen.New()
	// The generator says a contract's clause in the program's own words.
	gen.SetDialect(c.Dialect())
	gen.SetTypeInfo(typeInfo)
	goSrc, err := c.goPackages(prog, site)
	if err != nil {
		return "", err
	}
	gen.SetGoPackages(goSrc)
	raw, err := gen.Generate(prog)
	if err != nil {
		return "", err
	}
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		// If formatting fails, return raw code for debugging
		return raw, nil
	}
	return string(formatted), nil
}

// recordGoPins reads the versions the program pinned its Go imports to.
//
// One path pinned twice to two versions is a mistake rather than a choice,
// since a build holds one version of a module. Saying so beats keeping
// whichever came last.
func (c *Compiler) recordGoPins(prog *ast.Program) error {
	pins := make(map[string]string)
	for _, stmt := range prog.Stmts {
		fs, ok := stmt.(*ast.FetchStmt)
		if !ok || !fs.Go || fs.Version == "" {
			continue
		}
		if had, pinned := pins[fs.Path]; pinned && had != fs.Version {
			return fmt.Errorf("Hiss! %s is pinned to both %s and %s, nya~", fs.Path, had, fs.Version)
		}
		pins[fs.Path] = fs.Version
	}
	c.goPins = pins
	return nil
}

// fetchGoPins asks for the exact versions the program named, before the rest
// is left to the toolchain.
//
// It is `go get` rather than a require line written by hand because a pin
// names an import path, and only the toolchain knows which module provides
// one — the module is often a prefix of the path, and sometimes the whole of
// it. All the pins go in one call, in a settled order, so that two packages
// of one module are a conflict the toolchain reports rather than a race
// between two calls whose winner is whatever the map handed over first.
func (c *Compiler) fetchGoPins(dir string) error {
	if len(c.goPins) == 0 {
		return nil
	}
	specs := make([]string, 0, len(c.goPins))
	for path, version := range c.goPins {
		specs = append(specs, path+"@"+version)
	}
	sort.Strings(specs)

	c.logger.Debug("fetching pinned packages", "specs", specs)
	cmd := exec.Command("go", append([]string{"get"}, specs...)...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Hiss! Cannot fetch %s, nya~: %w", strings.Join(specs, " "), err)
	}
	return nil
}

// ReadError is a file the compiler could not read. The path is kept apart
// from the message, so that a tool saying the message in a dialect's voice
// can do so before the path is filled in, and never take part of a path for
// one of meow's markers.
type ReadError struct {
	What string // what the file is, as "companion ", or empty
	Path string
	Err  error
}

// Message is the error's text with %s for the path and %v for the cause.
func (e *ReadError) Message() string {
	return "Hiss! Cannot read " + e.What + "%s, nya~: %v"
}

func (e *ReadError) Error() string { return fmt.Sprintf(e.Message(), e.Path, e.Err) }

func (e *ReadError) Unwrap() error { return e.Err }

// Build compiles a .nyan file to an executable binary.
func (c *Compiler) Build(nyanPath, outputPath string) error {
	source, err := os.ReadFile(nyanPath)
	if err != nil {
		return &ReadError{Path: nyanPath, Err: err}
	}

	// The directory comes first: the names a Go package exports are read from
	// it while the Go is being made.
	site, err := newBuildSite("meow-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(site.dir)
	tmpDir := site.dir

	goCode, err := c.compileToGo(string(source), filepath.Base(nyanPath), site)
	if err != nil {
		return err
	}
	if err = c.finishBuildDir(site, buildFile{"main.go", goCode}); err != nil {
		return err
	}

	if outputPath == "" {
		base := strings.TrimSuffix(filepath.Base(nyanPath), c.Dialect().Ext)
		outputPath = base
	}

	absOutput, _ := filepath.Abs(outputPath)

	c.logger.Debug("building", "output", absOutput)
	cmd := exec.Command("go", "build", "-o", absOutput, ".")
	cmd.Dir = tmpDir
	var buildOut bytes.Buffer
	cmd.Stderr = &buildOut
	err = cmd.Run()
	if buildOut.Len() > 0 {
		fmt.Fprint(os.Stderr, c.Dialect().Say(explainBuildErrors(buildOut.String(), goCode, string(source), filepath.Base(nyanPath))))
	}
	if err != nil {
		return fmt.Errorf("Hiss! go build failed, nya~: %w", err)
	}

	return nil
}

// Run compiles and runs a .nyan file, passing args on to the program.
//
// The arguments are what env.haul reads, so `meow run prog.nyan --verbose` and
// running the built binary the same way agree. The program's exit status comes
// back as an *exec.ExitError, which the caller reports as its own — a program
// that scrams with 3 is no use if the tool that ran it answers 1.
func (c *Compiler) Run(nyanPath string, args ...string) error {
	tmpBin, err := os.CreateTemp("", "meow-run-*")
	if err != nil {
		return err
	}
	tmpBin.Close()
	defer os.Remove(tmpBin.Name())

	if err := c.Build(nyanPath, tmpBin.Name()); err != nil {
		// A build that fails because `go` exited non-zero is still a failure to
		// build. Handed up as it came, it would be taken for the program's own
		// exit status, which the caller passes through without a word.
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return errors.New(err.Error())
		}
		return err
	}

	cmd := exec.Command(tmpBin.Name(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

// CompileTestToGo compiles a .nyan file to Go source in test mode.
func (c *Compiler) CompileTestToGo(source, filename string) (string, error) {
	return c.compileTestFiles(nil, sourceFile{name: filename, text: source}, nil)
}

// sourceFile is one .nyan source together with the name its positions carry.
type sourceFile struct {
	name string
	text string
}

// compileTestFiles compiles a test file, optionally preceded by the companion
// source it tests. Each file is lexed and parsed on its own, so every position
// (compile errors, runtime locations, coverage blocks) names the file and line
// it really came from; only the parsed statements are joined, companion first.
func (c *Compiler) compileTestFiles(companion *sourceFile, test sourceFile, site *buildSite) (string, error) {
	files := []sourceFile{test}
	if companion != nil {
		files = []sourceFile{*companion, test}
	}

	// First pass: extract the Output: expectations of output-comparing tests from comments.
	c.logger.Debug("extracting test outputs", "file", test.name)
	catwalkOutputs := codegen.CatwalkOutput{}
	for _, f := range files {
		maps.Copy(catwalkOutputs, codegen.ExtractOutputs(c.lexer(f.text, f.name).Tokens(), c.Dialect().Prefixes.Output, c.Dialect().LineComment))
	}

	// Second pass: normal lex + parse.
	prog := &ast.Program{}
	// The functions of the source under test: their contracts are tried on
	// generated inputs, with no property written for them.
	var contractTargets []string
	for i, f := range files {
		part, err := c.parse(f.text, f.name)
		if err != nil {
			return "", err
		}
		stmts := part.Stmts
		if len(prog.Stmts) > 0 {
			stmts = dropRepeatedTypeDecls(prog.Stmts, stmts)
		}
		if companion != nil && i == 0 {
			for _, st := range stmts {
				if fn, ok := st.(*ast.FuncStmt); ok {
					contractTargets = append(contractTargets, fn.Name)
				}
			}
		}
		prog.Stmts = append(prog.Stmts, stmts...)
	}
	filename := test.name

	c.logger.Debug("type checking", "file", filename)
	ch := c.newChecker()
	typeInfo, typeErrs := ch.Check(prog)
	if len(typeErrs) > 0 {
		var msgs []string
		for _, e := range typeErrs {
			msgs = append(msgs, e.Error())
		}
		return "", fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}

	if err := c.recordGoPins(prog); err != nil {
		return "", err
	}

	c.logger.Debug("generating test Go code", "file", filename)
	gen := codegen.NewTest()
	gen.SetDialect(c.Dialect())
	gen.SetTypeInfo(typeInfo)
	goSrc, err := c.goPackages(prog, site)
	if err != nil {
		return "", err
	}
	gen.SetGoPackages(goSrc)
	gen.SetContractTargets(contractTargets)
	if c.coverEnabled {
		gen.EnableCoverage(filename)
	}
	// Always set, even when empty: an output-comparing test function with no Output: block
	// is an error, and the generator can only tell if it knows the (empty) set.
	gen.SetCatwalkOutput(catwalkOutputs)
	raw, err := gen.GenerateTest(prog)
	if err != nil {
		return "", err
	}
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return raw, nil
	}
	return string(formatted), nil
}

// BuildTest compiles a _test.nyan file to an executable binary.
// If a companion source file exists (e.g. math.nyan for math_test.nyan),
// it is automatically prepended so the test can call its functions.
func (c *Compiler) BuildTest(nyanPath, outputPath string) error {
	source, err := os.ReadFile(nyanPath)
	if err != nil {
		return &ReadError{Path: nyanPath, Err: err}
	}

	var companion *sourceFile
	if companionPath := companionSourcePath(nyanPath, c.Dialect().Ext); companionPath != "" {
		companionData, readErr := os.ReadFile(companionPath)
		if readErr == nil {
			c.logger.Debug("including companion source", "file", companionPath)
			companion = &sourceFile{name: filepath.Base(companionPath), text: string(companionData)}
		} else if !os.IsNotExist(readErr) {
			return &ReadError{What: "companion ", Path: companionPath, Err: readErr}
		}
	}

	goCode, err := c.compileTestFiles(companion, sourceFile{name: filepath.Base(nyanPath), text: string(source)}, nil)
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "meow-test-build-*")
	if err != nil {
		return fmt.Errorf("Hiss! Cannot create temp dir, nya~: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	goFile := filepath.Join(tmpDir, "main.go")
	if err = os.WriteFile(goFile, []byte(goCode), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write Go source, nya~: %w", err)
	}
	if wordsErr := c.writeDialectWords(tmpDir); wordsErr != nil {
		return wordsErr
	}

	modRoot := c.findModuleRoot()
	goVersion := goVersionFor(modRoot)
	modContent, err := buildModContent(goVersion, modRoot)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(modContent), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write go.mod, nya~: %w", err)
	}

	if err := c.fetchGoPins(tmpDir); err != nil {
		return err
	}

	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = tmpDir
	tidyCmd.Stderr = os.Stderr
	if err := tidyCmd.Run(); err != nil {
		return fmt.Errorf("Hiss! go mod tidy failed, nya~: %w", err)
	}

	if outputPath == "" {
		base := strings.TrimSuffix(filepath.Base(nyanPath), c.Dialect().Ext)
		outputPath = base
	}

	absOutput, _ := filepath.Abs(outputPath)

	c.logger.Debug("building test", "output", absOutput)
	cmd := exec.Command("go", "build", "-o", absOutput, ".")
	cmd.Dir = tmpDir
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Hiss! go build failed, nya~: %w", err)
	}

	return nil
}

// CompileFuzzToGo compiles a .nyan file to fuzz test Go source.
// Returns helper code and fuzz test code separately.
func (c *Compiler) CompileFuzzToGo(source, filename string) (helpers, fuzzTests string, fuzzNames []string, err error) {
	prog, perr := c.parse(source, filename)
	if perr != nil {
		return "", "", nil, perr
	}

	c.logger.Debug("type checking", "file", filename)
	ch := c.newChecker()
	typeInfo, typeErrs := ch.Check(prog)
	if len(typeErrs) > 0 {
		var msgs []string
		for _, e := range typeErrs {
			msgs = append(msgs, e.Error())
		}
		return "", "", nil, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}

	if pinErr := c.recordGoPins(prog); pinErr != nil {
		return "", "", nil, pinErr
	}

	c.logger.Debug("generating fuzz Go code", "file", filename)
	gen := codegen.New()
	gen.SetDialect(c.Dialect())
	gen.SetTypeInfo(typeInfo)
	goSrc, err := c.goPackages(prog, nil)
	if err != nil {
		return "", "", nil, err
	}
	gen.SetGoPackages(goSrc)
	helpers, fuzzTests, fuzzNames, err = gen.GenerateFuzz(prog)
	if err != nil {
		return "", "", nil, err
	}

	if formatted, fmtErr := format.Source([]byte(helpers)); fmtErr == nil {
		helpers = string(formatted)
	}
	if formatted, fmtErr := format.Source([]byte(fuzzTests)); fmtErr == nil {
		fuzzTests = string(formatted)
	}
	return helpers, fuzzTests, fuzzNames, nil
}

// RunFuzz compiles a .nyan file and runs Go fuzz testing.
// Each fuzz function in the file is executed individually.
func (c *Compiler) RunFuzz(nyanPath, fuzzTime string) error {
	source, err := os.ReadFile(nyanPath)
	if err != nil {
		return &ReadError{Path: nyanPath, Err: err}
	}

	helpers, fuzzTests, fuzzNames, err := c.CompileFuzzToGo(string(source), filepath.Base(nyanPath))
	if err != nil {
		return err
	}

	if len(fuzzNames) == 0 {
		return fmt.Errorf("Hiss! No %s functions found in %s, nya~", c.Dialect().Prefixes.Fuzz, nyanPath)
	}

	tmpDir, err := os.MkdirTemp("", "meow-fuzz-*")
	if err != nil {
		return fmt.Errorf("Hiss! Cannot create temp dir, nya~: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err = os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(helpers), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write main.go, nya~: %w", err)
	}
	if wordsErr := c.writeDialectWords(tmpDir); wordsErr != nil {
		return wordsErr
	}
	if err = os.WriteFile(filepath.Join(tmpDir, "main_test.go"), []byte(fuzzTests), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write main_test.go, nya~: %w", err)
	}

	modRoot := c.findModuleRoot()
	goVersion := goVersionFor(modRoot)
	modContent, err := buildModContent(goVersion, modRoot)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(modContent), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write go.mod, nya~: %w", err)
	}

	if err := c.fetchGoPins(tmpDir); err != nil {
		return err
	}

	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = tmpDir
	tidyCmd.Stderr = os.Stderr
	if err := tidyCmd.Run(); err != nil {
		return fmt.Errorf("Hiss! go mod tidy failed, nya~: %w", err)
	}

	if fuzzTime == "" {
		fuzzTime = "10s"
	}

	// Run each fuzz function individually (Go requires -fuzz to match exactly one target)
	for _, name := range fuzzNames {
		c.logger.Debug("running fuzz", "target", name, "fuzztime", fuzzTime)
		fmt.Fprintf(os.Stdout, "  --- %s ---\n", name)
		cmd := exec.Command("go", "test",
			// -run keeps the other targets' seed corpora out of this run: without
			// it a failing seed of FuzzB is reported as FuzzA's failure.
			fmt.Sprintf("-run=^%s$", regexp.QuoteMeta(name)),
			fmt.Sprintf("-fuzz=^%s$", regexp.QuoteMeta(name)), fmt.Sprintf("-fuzztime=%s", fuzzTime))
		cmd.Dir = tmpDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("Hiss! fuzz %s failed, nya~: %w", name, err)
		}
	}
	return nil
}

// TestsFailed is how RunTest says the test binary ran and came back unhappy,
// as opposed to never having got that far.
//
// The binary names the tests it failed and counts them on its way out, so a
// caller has nothing to add. Everything else that can go wrong does need
// saying, and there are two ways to arrive at the same silence from here: a
// `go build` fails with an exit status of its own, and a binary that never
// starts — a TMPDIR mounted noexec, an executable bit that did not survive —
// fails with something that is not an exit status at all. Only a process that
// really ran is quiet.
type TestsFailed struct{ Err error }

func (e *TestsFailed) Error() string { return e.Err.Error() }
func (e *TestsFailed) Unwrap() error { return e.Err }

// RunTest compiles and runs a _test.nyan file.
func (c *Compiler) RunTest(nyanPath string) error {
	tmpBin, err := os.CreateTemp("", "meow-test-run-*")
	if err != nil {
		return err
	}
	tmpBin.Close()
	defer os.Remove(tmpBin.Name())

	if err := c.BuildTest(nyanPath, tmpBin.Name()); err != nil {
		return err
	}

	cmd := exec.Command(tmpBin.Name())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = os.Environ()
	if c.coverProfile != "" {
		cmd.Env = append(cmd.Env, "MEOW_COVERPROFILE="+c.coverProfile)
	}
	cmd.Env = append(cmd.Env, c.propEnv()...)
	if err := cmd.Run(); err != nil {
		// An exit status means the binary ran and spoke for itself. Anything
		// else means it never started, and only this says so.
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return &TestsFailed{Err: err}
		}
		return err
	}
	return nil
}

// RunMutationTest runs mutation testing on a source file using the given test files.
func (c *Compiler) RunMutationTest(sourcePath string, testPaths []string) error {
	// Read and parse the source file
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return &ReadError{Path: sourcePath, Err: err}
	}

	prog, err := c.parse(string(source), filepath.Base(sourcePath))
	if err != nil {
		return err
	}

	// Parse test files and combine ASTs (source AST nodes are shared so mutant closures remain valid)
	combinedProg := &ast.Program{Stmts: append([]ast.Stmt{}, prog.Stmts...)}
	for _, tp := range testPaths {
		data, readErr := os.ReadFile(tp)
		if readErr != nil {
			return &ReadError{Path: tp, Err: readErr}
		}
		testProg, parseErr := c.parse(string(data), filepath.Base(tp))
		if parseErr != nil {
			return parseErr
		}
		combinedProg.Stmts = append(combinedProg.Stmts, testProg.Stmts...)
	}

	// The program is checked before any code is made from it, as it is for every
	// other way of running it: the checker rewrites what the generator reads
	// (a dialect's builtin names, a returned error that is a failure) and holds
	// the types it generates from.
	c.logger.Debug("type checking", "file", filepath.Base(sourcePath))
	typeInfo, typeErrs := c.newChecker().Check(combinedProg)
	if len(typeErrs) > 0 {
		var msgs []string
		for _, e := range typeErrs {
			msgs = append(msgs, e.Error())
		}
		return fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}

	// Enumerate mutations. This is after the check, which rewrites a returned
	// error into the failure it is: a mutant that undoes itself restores what
	// it saw, so it has to see the rewritten tree.
	mutants := mutation.Enumerate(prog)
	if len(mutants) == 0 {
		fmt.Println(c.Dialect().Say("No mutations found, nya~"))
		return nil
	}
	fmt.Println(c.Dialect().Say(fmt.Sprintf("Found %d mutations, nya~", len(mutants))))

	// Build schema using source-only mutants to avoid mutating test code
	schema := mutation.BuildSchema(combinedProg, mutants)

	// Generate mutated test binary
	if pinErr := c.recordGoPins(combinedProg); pinErr != nil {
		return pinErr
	}

	gen := codegen.NewTest()
	gen.SetDialect(c.Dialect())
	gen.SetTypeInfo(typeInfo)
	goSrc, err := c.goPackages(combinedProg, nil)
	if err != nil {
		return err
	}
	gen.SetGoPackages(goSrc)
	gen.SetMutations(schema)
	raw, err := gen.GenerateTest(combinedProg)
	if err != nil {
		return err
	}

	formatted, fmtErr := format.Source([]byte(raw))
	if fmtErr != nil {
		formatted = []byte(raw)
	}

	// Build the mutated binary
	tmpDir, err := os.MkdirTemp("", "meow-mutate-*")
	if err != nil {
		return fmt.Errorf("Hiss! Cannot create temp dir, nya~: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err = os.WriteFile(filepath.Join(tmpDir, "main.go"), formatted, 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write Go source, nya~: %w", err)
	}
	if wordsErr := c.writeDialectWords(tmpDir); wordsErr != nil {
		return wordsErr
	}

	modRoot := c.findModuleRoot()
	goVersion := goVersionFor(modRoot)
	modContent, err := buildModContent(goVersion, modRoot)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(modContent), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write go.mod, nya~: %w", err)
	}

	if err := c.fetchGoPins(tmpDir); err != nil {
		return err
	}

	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = tmpDir
	tidyCmd.Stderr = os.Stderr
	if err := tidyCmd.Run(); err != nil {
		return fmt.Errorf("Hiss! go mod tidy failed, nya~: %w", err)
	}

	binPath := filepath.Join(tmpDir, "mutant_test")
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	buildCmd.Dir = tmpDir
	buildCmd.Stderr = os.Stderr
	if err := buildCmd.Run(); err != nil {
		return fmt.Errorf("Hiss! go build failed, nya~: %w", err)
	}

	// Run mutation tests
	runner := mutation.NewRunner(binPath, 10*time.Second)
	runner.Env = c.propEnv()
	results := runner.RunAll(mutants)

	// Report
	mutation.Report(os.Stdout, mutants, results)
	return nil
}

var validGoVersion = regexp.MustCompile(`^\d+\.\d+(\.\d+)?$`)

// defaultGoVersion is the go directive used when no meow source tree is in
// scope to read one from.
const defaultGoVersion = "1.27"

// goVersionFor returns the go directive for the generated module. Inside the
// meow source tree it mirrors that tree's go.mod; outside it there is no go.mod
// to consult, so the compiler's own baseline is used.
func goVersionFor(modRoot string) string {
	if modRoot == "" {
		return defaultGoVersion
	}
	return readGoVersion(filepath.Join(modRoot, "go.mod"))
}

// readGoVersion parses a go.mod file and returns the Go version directive.
// Falls back to defaultGoVersion if the file cannot be read or parsed.
func readGoVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultGoVersion
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(line, "go "); ok {
			fields := strings.Fields(after)
			if len(fields) > 0 && validGoVersion.MatchString(fields[0]) {
				return fields[0]
			}
			return defaultGoVersion
		}
	}
	return defaultGoVersion
}

// meowModulePath is the import path of the module that hosts runtime/*, which
// generated programs link against.
const meowModulePath = "github.com/135yshr/meow"

// Version is the version of the meow compiler, used to pin the runtime module
// when compiling from outside the meow source tree. cmd/meow overwrites it with
// the value baked in at release time; when it is left at "dev" (a plain
// `go build`) the version is recovered from the embedded build info instead.
var Version = "dev"

// runtimeRequirement returns the module version generated programs should
// require, and whether one is known at all. It prefers the release version
// baked into the binary and falls back to the version recorded by `go install`.
func runtimeRequirement() (string, bool) {
	if v, ok := asModuleVersion(Version); ok {
		return v, true
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		// A build made from a checkout is stamped with a version derived from the
		// commit, which the proxy knows nothing of unless that commit was pushed,
		// and with +dirty when the tree was modified. Requiring one fails the
		// build of every program, so such a binary leaves the requirement to be
		// resolved, as one with no version at all does.
		if v, ok := asModuleVersion(bi.Main.Version); ok && !isDevelopmentVersion(v) {
			return v, true
		}
		for _, dep := range bi.Deps {
			if dep.Path != meowModulePath {
				continue
			}
			if v, ok := asModuleVersion(dep.Version); ok {
				return v, true
			}
		}
	}
	return "", false
}

// asModuleVersion normalizes a version string into a go.mod requirement.
// Release tooling stamps the tag without its "v" prefix, so it is restored
// here; anything that is not a semantic version ("dev", "(devel)", "") is
// rejected so the caller can fall back.
func asModuleVersion(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	if !semverLike.MatchString(v) {
		return "", false
	}
	return v, true
}

// pseudoVersion matches a version Go derives from a commit, such as
// v0.0.0-20261123001255-2fa51f44a78d.
var pseudoVersion = regexp.MustCompile(`[-.]\d{14}-[0-9a-f]{12}(\+|$)`)

// isDevelopmentVersion reports whether a version names a working copy rather
// than a release: one derived from a commit, or one with local modifications.
func isDevelopmentVersion(v string) bool {
	return strings.Contains(v, "+dirty") || pseudoVersion.MatchString(v)
}

var semverLike = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.\-]+)?(\+[0-9A-Za-z.\-]+)?$`)

// buildModContent generates go.mod content for a temporary build directory.
//
// modRoot is the meow source tree to link against, or "" when the compiler is
// running outside it. With a source tree we point at it with a `replace` so the
// working copy of runtime/* is used; without one we pin the published module by
// version, which is what lets a .nyan file anywhere on disk compile.
func buildModContent(goVersion, modRoot string) (string, error) {
	if strings.ContainsAny(modRoot, "\n\r") {
		return "", fmt.Errorf("hiss! module root path contains invalid characters, nya~")
	}
	if modRoot == "" {
		version, ok := runtimeRequirement()
		if !ok {
			// No version is known, so there is nothing meaningful to pin —
			// "latest" is not a version and does not belong in a go.mod. Leave
			// the requirement out entirely and let `go mod tidy` resolve the
			// import it finds in the generated source.
			return fmt.Sprintf("module meow_build\n\ngo %s\n", goVersion), nil
		}
		return fmt.Sprintf("module meow_build\n\ngo %s\n\nrequire %s %s\n",
			goVersion, meowModulePath, version), nil
	}
	// go.mod tokenises on whitespace, so a path containing a space has to be
	// quoted to stay parseable.
	return fmt.Sprintf("module meow_build\n\ngo %s\n\nrequire %s v0.0.0\n\nreplace %s => %s\n",
		goVersion, meowModulePath, meowModulePath, strconv.Quote(modRoot)), nil
}

// companionSourcePath returns the inferred source file path for a test file.
// e.g. "testdata/math_test.nyan" → "testdata/math.nyan", for the extension
// of the compiler's dialect.
func companionSourcePath(testPath, ext string) string {
	dir := filepath.Dir(testPath)
	base := filepath.Base(testPath)
	if !strings.HasSuffix(base, "_test"+ext) {
		return ""
	}
	name := strings.TrimSuffix(base, "_test"+ext)
	return filepath.Join(dir, name+ext)
}

// findModuleRoot locates the meow source tree to compile against, or returns ""
// when there is none in scope.
//
// It searches upward from the working directory and from the compiler binary's
// own location, so both `meow run` inside a checkout and `go run ./cmd/meow`
// are covered. Crucially it only accepts a directory that really is the meow
// module: any other go.mod (the user's own project, or a parent directory that
// merely happens to have one) is ignored, because pointing the generated
// `replace` at it produces a go.mod that cannot resolve runtime/meowrt.
func (c *Compiler) findModuleRoot() string {
	var starts []string
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		starts = append(starts, filepath.Dir(exe))
	}
	for _, start := range starts {
		if root := findMeowModuleFrom(start); root != "" {
			return root
		}
	}
	return ""
}

// findMeowModuleFrom walks up from dir looking for the root of the meow module.
func findMeowModuleFrom(dir string) string {
	for {
		if isMeowModuleRoot(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// isMeowModuleRoot reports whether dir is the root of the meow module: its
// go.mod must declare the meow module path, and it must actually carry the
// runtime package that generated code imports.
func isMeowModuleRoot(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	if modulePath(string(data)) != meowModulePath {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, "runtime", "meowrt"))
	return err == nil && info.IsDir()
}

// modulePath extracts the module path from go.mod content.
func modulePath(content string) string {
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(line, "module "); ok {
			path := strings.TrimSpace(after)
			// The module path may be quoted; go.mod allows either form.
			if unquoted, err := strconv.Unquote(path); err == nil {
				return unquoted
			}
			return path
		}
	}
	return ""
}

// dropRepeatedTypeDecls removes from a test file the type declarations
// (kitty, breed, collar) that its companion already made exactly as
// written. A test file often restates the types it exercises; a declaration
// that differs is kept, so the checker reports the clash.
func dropRepeatedTypeDecls(earlier, stmts []ast.Stmt) []ast.Stmt {
	seen := map[string]string{}
	for _, st := range earlier {
		if name, shape, ok := typeDeclShape(st); ok {
			seen[name] = shape
		}
	}
	kept := stmts[:0:0]
	for _, st := range stmts {
		if name, shape, ok := typeDeclShape(st); ok && seen[name] == shape {
			continue
		}
		kept = append(kept, st)
	}
	return kept
}

// typeDeclShape names a type declaration and renders it without positions, so
// that two declarations written in different files can be compared.
func typeDeclShape(st ast.Stmt) (name, shape string, ok bool) {
	switch d := st.(type) {
	case *ast.KittyStmt:
		name = d.Name
	case *ast.BreedStmt:
		name = d.Name
	case *ast.CollarStmt:
		name = d.Name
	default:
		return "", "", false
	}
	var b strings.Builder
	writeShape(&b, reflect.ValueOf(st))
	return name, b.String(), true
}

// writeShape renders a value's contents, following pointers and interfaces and
// leaving out token positions.
func writeShape(b *strings.Builder, v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		writeShape(b, v.Elem())
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[token.Position]() {
			return
		}
		b.WriteString(v.Type().String() + "{")
		for _, field := range v.Fields() {
			writeShape(b, field)
			b.WriteString(",")
		}
		b.WriteString("}")
	case reflect.Slice:
		b.WriteString("[")
		for i := range v.Len() {
			writeShape(b, v.Index(i))
			b.WriteString(",")
		}
		b.WriteString("]")
	default:
		fmt.Fprintf(b, "%v", v)
	}
}

// writeDialectWords writes dialect_words.go beside the generated main.go for a
// program whose dialect renames meow's words: its init hands the runtime the
// dialect's words, so a Whisker program's runtime messages name map, not lick.
// It is a file of its own, not part
// of the generated code, so a Whisker program and its meow equivalent still
// transpile to the same Go, and `whisker transpile` shows only the program.
func (c *Compiler) writeDialectWords(dir string) error {
	words := c.Dialect().RuntimeWords()
	if len(words) == 0 {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by %s. DO NOT EDIT.\n\n", c.Dialect().Name)
	b.WriteString("package main\n\n")
	b.WriteString("import meow \"github.com/135yshr/meow/runtime/meowrt\"\n\n")
	b.WriteString("func init() {\n\tmeow.UseWords(map[string]string{\n")
	for _, k := range slices.Sorted(maps.Keys(words)) {
		fmt.Fprintf(&b, "\t\t%q: %q,\n", k, words[k])
	}
	b.WriteString("\t})\n}\n")
	if err := os.WriteFile(filepath.Join(dir, "dialect_words.go"), []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("Hiss! Cannot write dialect_words.go, nya~: %w", err)
	}
	return nil
}
