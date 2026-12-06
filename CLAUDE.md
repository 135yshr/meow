# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Meow is a cat-themed functional language whose `.nyan` files **transpile to Go**, then compile to native binaries via the Go toolchain. Every keyword is a cat word (`nyan`=var, `meow`=func, `sniff`=if, `paw`=lambda, `nya`=print). Errors are cat-flavored: `Hiss! ... , nya~`. Standard library only — the runtime has no third-party dependencies, and none should be added. A program that needs one reaches it with `nab go "path"`, which imports the Go package into the program being built rather than into meow itself.

**Requires Go 1.27+.**

## Common commands

```bash
make build            # go build -o meow ./cmd/meow   (NOTE: entry is ./cmd/meow, not root)
make test             # go test ./...
make test-update      # go test ./compiler/ -update    — regenerate golden files
make lint             # golangci-lint run ./...  (v2, config in .golangci.yml)
make vet              # go vet ./...
make generate         # go install stringer, then go generate ./...  — after changing token types
make wasm             # build playground/meow.wasm from ./cmd/playground
make cover            # coverage.out + coverage.html

# Run/inspect a .nyan program without installing the binary:
go run ./cmd/meow run examples/hello.nyan
go run ./cmd/meow transpile examples/hello.nyan   # dump generated Go, no build/run

# Single Go test:
go test ./pkg/parser/ -run TestParseLambda -v
```

Pre-commit runs go-fmt, `go vet`, `golangci-lint run --new-from-rev=origin/main`, and `go test ./...`. Commit messages use gitmoji prefixes (e.g. `✨ feat: ...`, `📝 docs: ...`).

Open pull requests ready for review, not as drafts — the review bots skip a draft, so a draft only delays the first round.

## The `meow` CLI vs `go test`

Two separate test systems — don't confuse them:
- `go test ./...` tests the **Go implementation** of the compiler.
- `meow test` (see `runTestCommand` in `cmd/meow/main.go`) runs **`*_test.nyan`** programs written in Meow itself, plus `-fuzz`, `-mutate`, and `-cover` modes. `meow fmt` and `meow lint` operate on `.nyan` source.

## Architecture

Pipeline (CLI path): `.nyan → lexer → parser → checker → codegen → .go → go build → binary`, orchestrated by `compiler/compiler.go`.

- **`pkg/token`** — token types with neutral names (`LET`, `FUNC`, ...). Token names are stringer-generated (`tokentype_string.go`); run `make generate` after editing the `const` block.
- **`pkg/dialect`** — what a surface language spells its own way: the keyword table (meow: `nyan`→`LET`), the builtin names (source name → canonical name), comment syntax, the pipe, and how errors name tokens. See `docs/dialects.md`.
- **`pkg/builtins`** — the one builtin table: canonical name, arity, the Go function codegen calls, the same function for the interpreter, purity (pure or has effects). Checker, codegen and interpreter all read it.
- **`pkg/gopkg`** — reads the exported names of a Go package (`go list -json` for its files, `go/parser` for the names) and matches a member written in the program's spelling (`time.rfc3339`) against them. Codegen uses it for `nab go` members; standard library only.
- **`pkg/lexer`** — tokenizer exposing `iter.Seq[Token]`; reads keywords, comments and the pipe from a dialect (`lexer.New` = meow).
- **`pkg/parser`** — Pratt parser; uses `iter.Pull` to adapt the lexer's push sequence to pull-based lookahead.
- **`pkg/checker`** + **`pkg/types`** — gradual type checker; produces type info that codegen consumes (typed vs `meow.Value`-boxed output). It also enforces effects (`pkg/checker/effects.go`): functions are pure unless marked `pounce` (Whisker: `effect`).
- **`pkg/codegen`** — AST → Go source. `genCall`/`genTypedCall` map Meow builtin names to `runtime/*` Go functions.
- **`pkg/formatter`**, **`pkg/linter`**, **`pkg/mutation`** — back the `meow fmt`, `meow lint`, and `meow test -mutate` subcommands.
- **`pkg/verify`**, **`pkg/leanexport`** — back `meow verify` (a pure function's `beg`/`vow` contract to SMT-LIB, proved by z3) and `meow export lean` (the function and a theorem per `vow`, as Lean 4). Both read the checked AST and the same contract fields (`FuncStmt.Requires`/`Ensures`) that codegen and the interpreter check at run time.
- **`runtime/`** — Go support code linked into generated binaries: `meowrt` (core `Value` interface, operators, builtins, the Go FFI bridge), `clock`, `env`, `random`, `testing` (also property tests: `prop.go`, `gen.go`, `shrink.go`), `coverage`. `nab "clock"` and the like in `.nyan` map to these. There is no module for files, HTTP or JSON: programs reach Go's `os`, `net/http` and `encoding/json` with `nab go`.

**Two execution backends.** The CLI transpiles to Go. The **WASM playground** (`cmd/playground/main_wasm.go`) instead uses **`pkg/interpreter`**, a tree-walking evaluator over the same AST — there is no Go toolchain in the browser, so it calls only the Go packages built into it (`strings`, `strconv`, `math`, `unicode`, `unicode/utf8`, `regexp`, `encoding/json`, `time`: the table in `internal/gotable`, generated by `go generate ./internal/gotable`, imported by the playground alone) and refuses any other import before running. A language change that touches semantics generally must be reflected in **both** codegen and the interpreter.

## Naming conventions (decided by the owner — follow them for every new name)

The language is purely functional (design and decisions: `docs/whisker/functional-redesign.md`). When adding anything, prefer the form that is standard in functional languages, and never add a second way to do something the language already does.

| What | meow (`.nyan`) | Whisker (`.wsk`) |
|---|---|---|
| Keywords and contextual words | lowercase cat words (`nyan`, `meow`, `sniff`, `peek`, `paw`, `pounce`) | lowercase plain English (`fn`, `if`, `match`, `effect`) |
| Built-in functions | lowercase **cat words**, like `lick` (map), `picky` (filter), `curl` (fold), `nya` (print). Never add a meow builtin under a plain English name | **camelCase** English (`map`, `filter`, `fold`, `flatMap`, `unwrapOr`) |
| Built-in types | lowercase (`int`, `uint`, `float`, `bool`, `string`, `unit`, `mystery` (not yet known until run time), `palate[T]` (a decoder), `litter[T]`, `basket[V]`, `furball`) | **PascalCase** (`Int`, `UInt`, `Float`, `Bool`, `String`, `Unit`, `Dynamic` (the same type as meow's `mystery`), `Decoder[T]`, `List[T]`, `Dict[V]`, `Error`); conversions are exactly seven functions: `parseInt`, `parseFloat` (String → Result), `toString`, `toFloat` (Int or UInt → Float), `truncate` (Float → Int), `toUInt` (Int → Option[UInt]), `toInt` (UInt → Option[Int]); no others in the core — finer conversions go through Go packages in effect code |
| Built-in sum types and their constructors | lowercase **cat-word keywords**: `hunt[T]` = `caught(x)` / `missed`, `landing[T, E]` = `landed(v)` / `tumbled(e)` | **PascalCase**: `Option[T]` = `Some(x)` / `None`, `Result[T, E]` = `Ok(v)` / `Err(e)` |
| Types, variants and constructors a program declares | PascalCase | PascalCase |
| Type parameters | PascalCase, usually one letter (`T`, `A`, `E`) | same |
| Functions, bindings, parameters, fields | `snake_case` | **camelCase** (`parseAge`, `userName`); test functions `testXxx`, `propXxx`, `fuzzXxx`, `exampleXxx`; Go members are written with a lowercase first letter, and an acronym lowercase too (`strings.toUpper`, `time.rfc3339`, `json.htmlEscape`); meow writes them snake_case (`json.html_escape`) |

In Whisker the first letter alone tells the kind of a name: uppercase is a type or constructor, lowercase is a value or function; no underscores. The canonical name of a builtin (in `pkg/builtins`) is meow's spelling; Whisker's spelling goes in the builtin map of `pkg/dialect/whisker.go`. In a `match` pattern, a capitalised name (or, in meow, a constructor keyword) takes a value apart; a lowercase name is compared with the subject.

## Testing conventions

- **Golden tests** live in `testdata/` as `.nyan` + `.golden` pairs, driven by `compiler/compiler_test.go`. When you change compiler output intentionally, regenerate with `make test-update` and review the diff.
- Adding a keyword or builtin is a cross-cutting change. The full checklist (token → dialect tables → parser → AST → codegen → interpreter → tests → docs) is in **`docs/contributing.md`** — read it before such changes. A keyword goes into each dialect's table in `pkg/dialect/`; a builtin goes into the one table in `pkg/builtins/`. Deeper design notes are in `docs/internals.md`; the language spec is `docs/spec.md`.
