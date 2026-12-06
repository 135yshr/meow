<p align="center">
<pre align="center">
    /\_____/\
   /  o   o  \
  ( ==  ^  == )
   )         (
  (           )
 ( (  )   (  ) )
(__(__)___(__)__)

 ███╗   ███╗███████╗ ██████╗ ██╗    ██╗
 ████╗ ████║██╔════╝██╔═══██╗██║    ██║
 ██╔████╔██║█████╗  ██║   ██║██║ █╗ ██║
 ██║╚██╔╝██║██╔══╝  ██║   ██║██║███╗██║
 ██║ ╚═╝ ██║███████╗╚██████╔╝╚███╔███╔╝
 ╚═╝     ╚═╝╚══════╝ ╚═════╝  ╚══╝╚══╝
</pre>
</p>

<p align="center">
  <b>The purrfect functional programming language 🐱</b>
</p>

<p align="center">
  <a href="https://github.com/135yshr/meow/actions"><img src="https://github.com/135yshr/meow/actions/workflows/ci.yml/badge.svg?branch=main" alt="Build Status"></a>
  <a href="https://pkg.go.dev/github.com/135yshr/meow"><img src="https://pkg.go.dev/badge/github.com/135yshr/meow.svg" alt="Go Reference"></a>
  <a href="https://goreportcard.com/report/github.com/135yshr/meow"><img src="https://goreportcard.com/badge/github.com/135yshr/meow" alt="Go Report Card"></a>
  <a href="https://github.com/135yshr/meow"><img src="https://img.shields.io/github/go-mod/go-version/135yshr/meow" alt="Go Version"></a>
  <a href="https://github.com/135yshr/meow/blob/main/LICENSE"><img src="https://img.shields.io/github/license/135yshr/meow" alt="License"></a>
</p>

<p align="center">
  <a href="https://github.com/135yshr/meow/issues"><img src="https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=flat" alt="Contributions Welcome"></a>
  <a href="https://github.com/135yshr/meow/stargazers"><img src="https://img.shields.io/github/stars/135yshr/meow?style=flat" alt="Stars"></a>
  <a href="https://github.com/135yshr/meow/issues"><img src="https://img.shields.io/github/issues/135yshr/meow" alt="Issues"></a>
  <a href="https://github.com/135yshr/meow/pulls"><img src="https://img.shields.io/badge/PRs-welcome-blue.svg" alt="PRs Welcome"></a>
</p>

---

# Meow Programming Language

**Meow Programming Language** (also known as **Meow Language**) is a cat-themed
functional programming language that transpiles `.nyan` files into Go source
code. It's a joke language — but one that actually works. Write real programs
with cat words, compile them to native binaries, and run them at full speed.

- Official Meow Programming Language website: <https://meow.oreha.dev/>
- Meow Programming Language Documentation: <https://meow.oreha.dev/doc/>
- Meow Programming Language Tutorial: <https://meow.oreha.dev/learn/tutorial/>
- Meow Programming Language Cookbook: <https://meow.oreha.dev/cookbook/>
- Meow Programming Language Specification: <https://meow.oreha.dev/doc/spec/>
- Meow Programming Language Playground: <https://meow.oreha.dev/playground/>
- Meow Programming Language vs MeowLang: <https://meow.oreha.dev/meow-programming-language-vs-meowlang/>

```
nyan name = "Nyantyu"
meow greet(who string) string {
  "Hello, " + who + "!"
}
nya(greet(name))
```

```
$ meow run hello.nyan
Hello, Nyantyu!
```

## Features

- **Purely functional** — everything is an expression and a function gives its last expression; there are no loops and nothing is reassigned. Functions are pure unless marked `pounce`, and tail calls run as loops
- **Cat-themed syntax** — Every keyword is a cat word (`nyan`, `meow`, `sniff`, `paw`, ...)
- **Transpiles to Go** — Generates clean, readable Go code
- **Native binaries** — Compiled output runs at full Go speed
- **Gradual typing** — Annotate function signatures; everything else is inferred. Signatures made of native types compile to native Go, the rest is boxed as `meow.Value`
- **First-class functions** — Lambdas with `paw(x) { x * 2 }`, and a named function taken as a value: `lick([1, 2], double)`
- **Structs & newtypes** — `kitty` (struct), `collar` (newtype), `breed` (alias)
- **Plain functions** — no methods and no interfaces: a function takes the value first, `show(c)` or `c |=| show`; a sum `kitty` or a function parameter stands where an interface would
- **Standard library** — `nab "env"`, `nab "clock"`, `nab "random"`
- **Go libraries** — `nab go "net/url"` reaches any Go package by its import path, with no wrapper written for it; files, HTTP and JSON are Go's `os`, `net/http` and `encoding/json`
- **List operations** — `lick` (map), `picky` (filter), `curl` (reduce)
- **Pattern matching** — `peek` expression with ranges, wildcards, constructors, lists (`[x, ..rest]`) and tuples (`(a, b)`); it has to cover every case
- **Data** — tuples, record update (`{ u | age: 21 }`), generics, and composition with `>>` and `<<`
- **Pipe operator** — Chain operations with `|=|`
- **Cat error messages** — `Hiss! "x" is not defined, nya~`
- **Errors in the signature** — `landing[int, string]` says a function can fail, and `hunt[int]` that a value may be missing; a failure is a value that `?` passes on, `settle` replaces with a default, and `peek` takes apart. There is no built-in error type: the failure is a type of your own
- **Contracts** — `beg` (precondition) and `vow` (postcondition) between a signature and its body, checked on every call. A broken one is a defect, not an error: nothing catches it, and the program ends with a `Yowl!` report and exit status 3
- **Property tests** — a `prop_` function runs on generated inputs and shrinks a failure to a small one
- **Proofs** — `meow verify` proves a contract with z3; `meow export lean` writes pure functions and their contracts as Lean 4
- **Modern Go internals** — Built with `iter.Seq`, `iter.Pull`, generics, `go:embed`

## Installation

### Homebrew

```bash
brew install 135yshr/homebrew-tap/meow
```

### From Source

```bash
git clone https://github.com/135yshr/meow.git
cd meow
go install ./cmd/meow
```

### Go Install

```bash
go install github.com/135yshr/meow/cmd/meow@latest
```

**Requires Go 1.27+**

## Whisker

**Whisker** is a plain-spoken dialect of Meow: eleven reserved words, `fn` for
every function, `type` for every type declaration, `//` comments and `|>` for
the pipe. It runs on the same compiler and runtime, so a Whisker program and the
Meow program it mirrors compile to the same Go. Names are camelCase and types
PascalCase (`Int`, `String`, `List[T]`, `Result[T, E]`), and `Int` is the one
integer type. The specification is [`docs/whisker/spec.md`](docs/whisker/spec.md).

```whisker
fn greet(who String) String {
  "Hello, " + who + "!"
}

effect fn show(i Int) {
  if i % 2 == 0 {
    print(greet("Nyantyu"))
  } else {
    print(i)
  }
}

each(range(1, 4), show)
```

Whisker files use the `.wsk` extension and the `whisker` command, which has the
same subcommands as `meow` (`run`, `build`, `transpile`, `test`, `fmt`, `lint`,
`verify`, `export lean`).
Both binaries are released together under one version.

### Install

```bash
brew install 135yshr/homebrew-tap/whisker
```

```bash
go install github.com/135yshr/meow/cmd/whisker@latest
```

```bash
whisker run hello.wsk
```

## Quick Start

Create `hello.nyan`:

```
nyan name = "Nyantyu"
nya("Hello, " + name + "!")
```

Run it:

```bash
meow run hello.nyan
# => Hello, Nyantyu!
```

Or build a binary:

```bash
meow build hello.nyan -o hello
./hello
```

## Language Reference

### Variables

```
nyan x = 42
nyan greeting = "Hello!"
nyan pi = 3.14
nyan cats_are_great = yarn      # true
nyan dogs_rule = hairball       # false
nyan nothing = ()               # unit
```

### Functions

```
meow add(a int, b int) int {
  a + b
}

nya(add(1, 2))   # => 3
```

A function is an expression: it gives its last expression. It is pure unless marked `pounce`, which says it has side effects (printing, the clock, Go calls):

```
pounce meow shout(who string) {
  nya(who + "!")
}
```

A value that is computed and never used is a compile error; discard one on purpose with `nyan _ = f()`.

### Control Flow

```
# if / else
sniff (x > 0) {
  nya("positive")
} scratch sniff (x == 0) {
  nya("zero")
} scratch {
  nya("negative")
}

# 0 to 9
prowl(pace(0, 10), paw(i) { nya(i) })

# 1 to 20
prowl(pace(1, 21), paw(i) { nya(i) })

# over a list
prowl(["Nyantyu", "Tyako"], paw(name) { nya(name) })
```

There are no loops and nothing is reassigned. A function whose last act is to call itself runs as a loop, in constant stack space:

```
meow sum_to(n int, acc int) int {
  sniff (n == 0) { acc } scratch { sum_to(n - 1, acc + n) }
}
```

### Lambdas

```
nyan double = paw(x) { x * 2 }
nya(double(5))   # => 10
```

### Lists

```
nyan nums = [1, 2, 3, 4, 5]

# map
nya(lick(nums, paw(x) { x * 2 }))         # => [2, 4, 6, 8, 10]

# filter
nya(picky(nums, paw(x) { x % 2 == 0 }))   # => [2, 4]

# reduce
nya(curl(nums, 0, paw(acc, x) { acc + x })) # => 15
```

### Error Handling

A function that can fail returns a `landing[T, E]`: `landed(v)` or `tumbled(e)`. `E` is a `string`, or a `kitty` of your own with a variant for each way the call can fail. A value that may be missing is a `hunt[T]`: `caught(v)` or `missed`.

```
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) { tumbled("division by zero") } scratch { landed(a / b) }
}

# Pass a failure on to the caller with ?
meow half(a int, b int) landing[int, string] {
  landed(divide(a, b)? / 2)
}

# A default, with settle
nyan val = settle(divide(10, 0), 0)
nya(val)   # => 0

# Take it apart, with peek (it has to cover both)
nyan msg = peek(divide(10, 0)) {
  landed(n) => "ok " + voice(n),
  tumbled(why) => "caught: " + why
}
nya(msg)   # => caught: division by zero

# Give your own type as the error, with r ? f (or o ? f for a hunt)
kitty ParseError { NotNumber(text: string) }
meow read(s string) landing[int, ParseError] {
  landed(chew_int(s) ? paw() { NotNumber(s) })
}
```

`sift` splits a litter of results into the values and the errors, so no failure is lost.

### Pattern Matching

```
nyan result = peek(score) {
  0 => "zero",
  1..10 => "low",
  11..100 => "high",
  _ => "off the charts"
}

# lists and tuples are taken apart too
meow sum(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    [x, ..rest] => x + sum(rest)
  }
}
```

### Records and Tuples

```
kitty User { name: string, age: int }
nyan u = User("Tama", 20)
nyan older = { u | age: 21 }      # a copy; u is unchanged

nyan (q, r) = (17 / 5, 17 % 5)    # a tuple, taken apart by a binding
```

### Comments

```
# This is a line comment

-~ This is a
   block comment ~-
```

## Language Cheat Sheet

> Full reference: [docs/reference.md](docs/reference.md)

### Keywords

| Meow | Meaning | Example |
|------|---------|---------|
| `nyan` | Variable declaration | `nyan x = 42` |
| `meow` | Function definition (it gives its last expression) | `meow add(a int, b int) int { a + b }` |
| `pounce` | Marks a function that has side effects | `pounce meow log(s string) { nya(s) }` |
| `bring` | Return value (deprecated: write the value last) | `bring x + 1` |
| `sniff` | If condition | `sniff (x > 0) { ... }` |
| `scratch` | Else branch | `} scratch { ... }` |
| `paw` | Lambda (anonymous function) | `paw(x) { x * 2 }` |
| `nya` | Print | `nya("Hello!")` |
| `lick` | Map over list | `lick(nums, paw(x) { x * 2 })` |
| `picky` | Filter list | `picky(nums, paw(x) { x > 0 })` |
| `curl` | Reduce list | `curl(nums, 0, paw(a, x) { a + x })` |
| `peek` | Pattern match | `peek(v) { 0 => "zero", _ => "other" }` |
| `beg` | Precondition of a function | `beg x > 0` |
| `vow` | Postcondition of a function | `vow prey >= 0` |
| `prey` | The returned value, inside a `vow` | `vow prey >= lo` |
| `landed` / `tumbled` | The two cases of a `landing[T, E]` | `tumbled("something went wrong")` |
| `caught` / `missed` | The two cases of a `hunt[T]` | `caught(1)`, `missed` |
| `kitty` | Struct definition | `kitty Cat { name: string }` |
| `breed` | Type alias | `breed Name = string` |
| `collar` | Newtype wrapper | `collar UserId = int` |
| `nab` | Import stdlib package | `nab "clock"` |
| `nab go` | Import a Go package by path | `nab go "net/url"` |
| `flaunt` | Export *(planned)* | — |
| `yarn` | True (boolean literal) | `nyan ok = yarn` |
| `hairball` | False (boolean literal) | `nyan ng = hairball` |
| `()` | Unit (no value) | `nyan nothing = ()` |

### Operators

| Operator | Meaning | Example |
|----------|---------|---------|
| `+` `-` `*` `/` `%` | Arithmetic | `1 + 2`, `10 % 3` |
| `==` `!=` | Equality | `x == 0` |
| `<` `>` `<=` `>=` | Comparison | `x < 10` |
| `&&` `\|\|` `!` | Logical | `x > 0 && !done` |
| `\|=\|` | Pipe | `nums \|=\| lick(double)` |
| `?` | Pass a failure on to the caller | `divide(a, b)?` |
| `r ? f` | Map the failure with `f`, then pass it on | `chew_int(s) ? paw() { NotNumber(s) }` |
| `>>` `<<` | Compose functions | `inc >> double` |
| `{ u \| f: v }` | Record update | `{ u \| age: 21 }` |
| `..` | Range | `1..10` |
| `=>` | Match arm | `0 => "zero"` |
| `=` | Bind a name (bindings are immutable) | `nyan x = 1` |

### Literals & Delimiters

| Token | Meaning |
|-------|---------|
| `42`, `3.14` | Integer / Float |
| `"hello"` | String |
| `( )` `{ }` `[ ]` | Parens / Braces / Brackets |
| `,` | Separator |
| `#` | Line comment |
| `-~ ... ~-` | Block comment |

## CLI Usage

```
Meow Language Compiler 🐱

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
  export lean <file> [-o out]  Write pure functions and contracts as Lean 4
  version                      Show version info
  help [command]               Show help for a command

  meow <file.nyan>             Shorthand for 'meow run'

Flags:
  --verbose, -v                Enable debug logging

Use "meow help <command>" for more information about a command.
```

## How It Works

```
.nyan → [Lexer] → iter.Seq[Token] → [Parser] → AST → [Codegen] → .go → go build → Binary
```

The compiler pipeline:

1. **Lexer** (`pkg/lexer`) — Tokenizes source using `iter.Seq[Token]`
2. **Parser** (`pkg/parser`) — Pratt parser with `iter.Pull` for push-to-pull conversion
3. **Codegen** (`pkg/codegen`) — Transforms AST into Go source code
4. **Compiler** (`compiler`) — Orchestrates the pipeline, runs `go build`
5. **Runtime** (`runtime/meowrt`) — Provides `Value` interface, operators, and builtins

## Examples

Check the [`examples/`](examples/) directory:

| File | Description |
|------|-------------|
| [`hello.nyan`](examples/hello.nyan) | Hello World with functions |
| [`fibonacci.nyan`](examples/fibonacci.nyan) | Recursive Fibonacci sequence |
| [`fizzbuzz.nyan`](examples/fizzbuzz.nyan) | Classic FizzBuzz with `sniff`/`scratch` chains |
| [`list_ops.nyan`](examples/list_ops.nyan) | `lick`, `picky`, `curl` demo |
| [`error_handling.nyan`](examples/error_handling.nyan) | `landing`, `peek`, `settle` and `?` demo |
| [`pure_function.nyan`](examples/pure_function.nyan) | pure functions by default, `pounce` for side effects, checked at compile time |
| [`contract.nyan`](examples/contract.nyan) | `beg` / `vow` contracts; try them with `contract_test.nyan`, prove them with `meow verify` |
| [`prop_example_test.nyan`](examples/prop_example_test.nyan) | `prop_` property tests with `seed` examples |
| [`file_io.nyan`](examples/file_io.nyan) | File I/O with Go's `os`, through `nab go` |
| [`healthcheck.nyan`](examples/healthcheck.nyan) | HTTP checks with Go's `net/http` |
| [`go_import.nyan`](examples/go_import.nyan) | Calling Go packages directly with `nab go` |
| [`aws_sts.nyan`](examples/aws_sts.nyan) | Calling the AWS SDK with `nab go`, no wrapper written for it |
| [`aws_logs.nyan`](examples/aws_logs.nyan) | Paging CloudWatch Logs with `nab go` |

## Project Structure

```
meow/
├── main.go                  # CLI entry point
├── cmd/meow/                # Alternative CLI entry
├── compiler/                # Pipeline orchestration + E2E tests
├── pkg/
│   ├── token/               # Token types, keywords, positions
│   ├── lexer/               # iter.Seq-based tokenizer
│   ├── ast/                 # AST node definitions + tree walker
│   ├── parser/              # Pratt parser (iter.Pull)
│   ├── checker/             # Type checker (gradual typing)
│   ├── codegen/             # AST → Go source generation
│   ├── verify/              # Contracts → SMT-LIB, proved by z3 (meow verify)
│   └── leanexport/          # Pure functions and contracts → Lean 4 (meow export lean)
├── runtime/
│   ├── meowrt/              # Core: Value, operators, builtins
│   └── testing/             # Test framework (nab "testing")
├── examples/                # Sample .nyan programs
└── testdata/                # Golden file tests
```

## Contributing

Contributions are welcome! Whether it's a bug fix, new feature, or just a better cat pun — we'd love your help.

1. Fork the repository
2. Create your feature branch (`git checkout -b feat/amazing-feature`)
3. Write tests for your changes
4. Ensure all tests pass (`go test ./...`)
5. Commit your changes
6. Push to the branch and open a Pull Request

### Ideas for Contributions

- [ ] More cat-themed error messages
- [ ] String interpolation (`"Hello, {name}!"`)
- [ ] `flaunt` (export) for multi-file support
- [ ] REPL mode (`meow repl`)
- [ ] Syntax highlighting for popular editors
- [x] Homebrew formula
- [ ] Playground website

## Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Update golden files
go test ./compiler/ -update
```

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.

---

<p align="center">
<pre align="center">
  /\_/\
 ( o.o )  Made with 🐱 and Go
  > ^ <
</pre>
</p>

<p align="center">
  <sub>If this project made you smile, consider giving it a ⭐</sub>
</p>
