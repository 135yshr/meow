# Dialects

The compiler reads more than one surface language. **meow** is the original,
where every keyword is a cat word. Each surface language is a **dialect**: it
decides how a program is *read*, and nothing after that.

```text
 .nyan ─ lexer(meow) ─ parser (pkg/parser) ─┐
                                            ├─ shared AST ─ checker ─ codegen ─ Go
 other ─ lexer(dialect) ─ its own parser ───┘                      └ interpreter
```

Everything past the parser is shared: the AST, the checker, codegen, the
interpreter and the runtime. Two programs that mean the same thing in two
dialects become the same AST, and so the same Go.

This document is common to every dialect. `internals.md` describes the shared
stages in depth.

## What a dialect decides

A dialect is a `*dialect.Dialect` in `pkg/dialect`:

| Field | What it holds | meow | Whisker |
|---|---|---|---|
| keywords | the reserved words and the token each lexes to | `nyan`→`LET`, `meow`→`FUNC`, ... (37 words) | `let`→`LET` (reserved, but no longer a binding), `fn`→`FUNC`, ... (11 words) |
| builtins | each builtin name the dialect accepts → its canonical name | identity: `nya`→`nya` | `print`→`nya`, `map`→`lick`, ... |
| `LineComment` | what opens a comment to the end of the line | `#` | `//` |
| `BlockOpen`, `BlockClose` | what delimits a block comment | `-~` `~-` | `/*` `*/` |
| `Pipe` | how the pipe operator is written | `\|=\|` | `\|>` |
| `Catch` | the contextual word that spells the catch operator, or none when it is written with the tail `~>` | none: `x ~> 0`, `x ~> err { ... }` | `catch`: `x catch 0`, `x catch err { ... }` |
| `ShortBinding` | whether a binding is written `name := value` (and `name T := value`) instead of with a keyword | no: `nyan x = 1`, or a bare `x = 1` | yes |
| `Prefixes` | the name prefixes that mark a test function (see below) | `test_`, `prop_`, `fuzz_`, `catwalk_` | `test_`, `prop_`, `fuzz_`, `example_` |
| `RetiredPrefixes` | a prefix the dialect no longer reads → the one that replaced it | none | `catwalk_`→`example_` |
| tokenNames | how an error message names a token type | `LET` is named `NYAN` | `LET` is named `let`, and `DEFINE` is named `:=` |
| terms | the dialect's word for a meow word in the checker's messages (`Dialect.Term`) | none: each word is its own | `bring`→`return`, `basket`→`dict`, `groom`→`method`, ... |
| `Ext` | the source file extension | `.nyan` | `.wsk` |

### Token types are neutral

`pkg/token` names keyword tokens by what they do — `LET`, `FUNC`, `RETURN`,
`IF`, `FOR`, `LAMBDA`, ... — not by how one dialect spells them. The lexer asks
its dialect which token a word is (`Dialect.Lookup`); a word the dialect does
not reserve is an `IDENT`. So `let` is an ordinary name in meow, and `nyan` is
one in a dialect that does not reserve it.

meow's syntax errors have always named a keyword token by its upper-cased cat
word (`expected IDENT but got MEOW`). The meow dialect's `tokenNames` keeps
those messages as they were.

### Error messages speak the program's dialect

The checker writes its messages in meow's words — `bring`, `purr`, `basket`,
`paw(int) int` — and a checker made with `checker.NewWithDialect` puts each
through `Dialect.Term`, so a Whisker program reads `return used outside
function` and `assigned fn(int) int`. Where a sentence takes a different shape
in Whisker, such as how to rename an import, the checker writes the Whisker
sentence itself.

The voice is the dialect's too. meow opens every message with `Hiss!` and
closes it with `nya~`; those two are terms like any other, and Whisker's are
`error:` and nothing, so its programs and its tool say `error: Division by
zero` where meow says `Hiss! Division by zero, nya~`. Messages are still
written in meow's voice and keep it inside, since some code tells a failure
apart by its words; `Dialect.Say` and
`meowrt.Say` put a message in the dialect's voice where it is printed: a
`Furball`'s `String`, an uncaught error, the test runner's lines, the `whisker`
tool's own messages and the playground's.

A broken contract is not an error and has a voice of its own, the `Yowl!`
term: meow opens its report with `Yowl!` and closes it with `nya~` (`Yowl! abs
broke its vow: prey >= 0, nya~`), and Whisker says `contract violated:` and
names the clause (`contract violated: abs ensures result >= 0`). The report
is not a `Furball`, so it is built in the runtime's voice, from the terms
`Yowl!`, `beg`, `vow` and `prey`, rather than put through `Say`; the clause
is quoted in the program's own words (`prey` or `result`).

The interpreter does the same for the one message that says part of the
program back — an import the playground cannot load — once
`Interpreter.SetDialect` has told it the dialect.

The runtime's messages go through a word table too, `meowrt.Word`, set with
`meowrt.UseWords` from `Dialect.RuntimeWords`: each builtin the dialect
renames, and its terms. A Whisker program's `map` on a non-list says
`map requires a List`, not `lick`; a function value prints as `<fn name>`;
an error value's type is `Error`, not `Furball`; and `nil` prints as `nil`,
not `catnap`. A compiled program gets the
table from a `dialect_words.go` the compiler writes beside `main.go` — a file
of its own, so a Whisker program and its meow equivalent still transpile to
the same Go. The interpreter installs its own dialect's table at the start of every run, so a meow interpreter never speaks the last Whisker one's words.

### Builtins have one table and canonical names

`pkg/builtins` holds the one table of builtins. Each entry has:

- its **canonical name** — the meow name, `nya`, `lick`, `len`, ...;
- its arity;
- the Go function generated code calls (`meow.Nya`);
- the same function, for the interpreter to run;
- whether a pure (`trill`) function may call it.

The checker, codegen and the interpreter all read that table, so a builtin is
added once. A dialect may write a builtin under another name; its builtin table
maps the name it writes to the canonical one. Which builtin a name reaches is
settled by the checker, which knows the scope the name was written in: a name a
program has bound reaches the binding, and only a name nothing took over
reaches the builtin. From there on, codegen and the interpreter see the
canonical name only.

### Test-function prefixes are in the table

A test file marks its functions by a name prefix. The prefixes are the
dialect's `Prefixes`, so codegen, the compiler and the CLI read them from the
table and none writes one as a string:

| Field | Marks | meow | Whisker |
|---|---|---|---|
| `Test` | an assertion test | `test_` | `test_` |
| `Prop` | a property, run on generated inputs | `prop_` | `prop_` |
| `Fuzz` | a fuzz target, and the prefix of a fuzz file | `fuzz_` | `fuzz_` |
| `Output` | a function whose printed output is compared with its trailing `Output:` comment block, as Go's `Example` functions are | `catwalk_` | `example_` |

Only `Output` differs: `catwalk_` is a cat word, so Whisker spells it
`example_`, after Go's name for the same thing. The comment that opens the
block is the dialect's own line comment, `# Output:` in meow and
`// Output:` in Whisker. The mapping is by position in the table, not by
name: a meow `catwalk_greeting` and a Whisker `example_greeting` are the same
test.

A prefix belongs only to the dialect whose table holds it. In meow,
`example_greeting` is an ordinary function, never run as a test; in Whisker,
`catwalk_greeting` is not read as one either. Whisker keeps no migration
period: its `RetiredPrefixes` names `catwalk_`, and `whisker test` stops with
an error that says what to rename the function to (`catwalk_greeting` to
`example_greeting`) rather than leave it unrun.

### Binding is spelled by the dialect

A binding is one statement in the shared AST, an `ast.VarStmt`; what differs is
how it is written. meow writes `nyan x = 1`, or a bare `x = 1`. Whisker writes
`x := 1`, and `x int := 1` with a type, the order a parameter `x int` has
(`Dialect.ShortBinding`).

`:=` is the token `DEFINE`. The one lexer reads it for every dialect, since no
program of either had a valid use for that pair of characters before; meow's
parser has no rule for it and refuses it like any other stray token.

Whisker keeps no migration period. `let` stays a reserved word, so it can name
nothing, and the Whisker parser still reads `let x = 1`, `let x int = 1` and a
bare `x = 1` that binds a name nothing has bound: only to refuse them with an
error that says what to write, `x := ...`. `x = 1` for a name that is bound is
still read as the reassignment it looks like, and the checker refuses it, again
pointing at `:=`, which makes a new binding in the inner block. `whisker fmt`
rewrites the retired forms. It reads tokens, not a tree, so it follows scopes by
their braces and leaves a `x = 1` alone where `x` is already bound.

`whisker lint` has one more rule than meow's linter: `shadows-outer` reports a
`:=` that hides a name bound by an outer block of the same function. A name from
the top level is not reported.

## Choosing a dialect

- `lexer.New(src, file)` reads meow; `lexer.NewWithDialect(src, file, d)` reads
  `d`.
- `compiler.New(logger)` reads meow; `(*Compiler).SetDialect(d)` chooses
  another.
- `checker.New()` checks meow; `checker.NewWithDialect(d)` resolves builtin
  names through `d` and rewrites each name that reaches a builtin to the
  canonical one.

## Sized integers

Whisker has integers of a given width and signedness (`int8` … `uint64`,
`uint`) and `float32`; meow has only `int` and `float`. The types are shared
code — `types.NumType` in the checker, `meowrt.Sized` at run time — but only
Whisker's parser writes their names, so a meow program never meets one: in
meow, `uint8` is an unknown type and `uint8(x)` an undefined name.

### In the checker

- A sized type is `types.NumType{Kind}`. Two sized types meet in an operation
  only when they are the same kind; anything else is `mismatched types`.
  `int` and `float` keep meow's own rules.
- An integer literal is an `int` until something gives it a type. Used beside
  a sized value — the other side of `+`, a binding's annotation, a parameter, a
  return type, a field — it takes that value's type, as an untyped constant
  does in Go (`adaptConst`). A literal that does not fit is an error then and
  there. A literal too large for `int` must be given `uint64` (or `uint`), or
  it is an error once checking is done.
- A call of a numeric type's name, `uint8(x)`, is a conversion, recorded in
  `TypeInfo.Conversions` by the type converted to. Converting a literal that
  does not fit is an error, as in Go.
- `TypeInfo.Sized` says whether a program uses any of this at all.

### In generated code

A value whose sized type is known is a native Go value: `uint8`, `int16`, …
(`int64` and `uint` share Go's `int64` and `uint64`). Arithmetic on it is Go's,
so it wraps around as Go's does. A constant is written with its type and its
sign inside the conversion — `int8(-128)` — so Go accepts it. A conversion of
a native number is Go's conversion; a float converted to an integer goes
through `int64` first, so the truncation is a defined one.

Where a sized value has to be a `meow.Value` it is boxed as
`meow.NewSized(kind, v)`, and read back with `meow.AsSized[T]`. Division and
remainder go through the runtime unless the divisor is a nonzero literal, so
that a zero divisor is a Furball `~>` can catch rather than a Go panic.

### At run time

`meowrt.Sized` holds a kind and the value's bits, truncated to the kind's
width; a float32 holds `math.Float32bits`. The operators handle it in the
branch they reach only when neither operand is an `Int`, `Float`, `Byte` or
`String` pair, so meow's own arithmetic takes exactly the path it always did.
A plain `Int` met beside a `Sized` value takes its kind — it is a constant
written in an unannotated context — and two different kinds are a Furball.

### In the interpreter

The interpreter reads the same `TypeInfo`: a literal the checker gave a sized
type evaluates to a `Sized` value, a conversion calls the runtime's
`Convert`, and a top-level function's sized parameters and result are held to
their type as the compiled program's native signature holds them. When
`TypeInfo.Sized` is false none of this is asked, so a meow program runs as it
did. `BenchmarkIntOnlyMeow` measures that path.

## How Whisker corresponds to meow

Whisker's own documents (`docs/whisker/`) describe it without reference to
meow. This table is for the maintainers of both: every one of meow's 37
keywords, and what it is in Whisker. **Reserved** means a Whisker reserved
word; **contextual**, a contextual keyword; **predeclared**, a predeclared
identifier; **syntax**, a form written without a word of its own; **removed**,
no counterpart.

| meow | Whisker | Kind |
|------|---------|------|
| `nyan` | `x := v` | syntax (`let` stays reserved, and refused) |
| `meow` | `fn` | reserved |
| `bring` | `return` | reserved |
| `sniff` | `if` | reserved |
| `scratch` | `else` | reserved |
| `purr` | `for` | reserved |
| `bolt` | `break` | reserved |
| `slink` | `continue` | reserved |
| `peek` | `match` | reserved |
| `nab` | `import` | reserved |
| `paw` | `fn(…) { … }` | syntax |
| `nya` | `print` | predeclared |
| `lick` | `map` | predeclared |
| `picky` | `filter` | predeclared |
| `curl` | `reduce` | predeclared |
| `hiss` | `fail` | predeclared |
| `catnap` | `nil` | predeclared |
| `yarn` | `true` | predeclared |
| `hairball` | `false` | predeclared |
| `int` | `int` | predeclared |
| `float` | `float` | predeclared |
| `string` | `string` | predeclared |
| `bool` | `bool` | predeclared |
| `furball` | `error` | predeclared |
| `litter` | `list` | predeclared |
| `basket` | `dict` | predeclared |
| `kitty` | `type X struct { … }` | contextual (`struct`) |
| `pose` | `type X interface { … }` | contextual (`interface`) |
| `trill` | `pure fn` | contextual (`pure`) |
| `beg` | `requires` | contextual (`requires`) |
| `vow` | `ensures` | contextual (`ensures`) |
| `prey` | `result` | contextual (`result`) |
| `breed` | `type X = T` | syntax |
| `collar` | `type X T` | syntax |
| `groom` | `fn (x X) m() { … }` | syntax |
| `self` | the receiver's name | removed |
| `flaunt` | — | removed |

The output-comparing test function is `catwalk_*` in meow and `example_*` in
Whisker (`Prefixes.Output`; the other test prefixes are the same).

meow's operators `|=|` (pipe) and its comments `#` and `-~ … ~-` are written
`|>`, `//` and `/* … */` in Whisker. Every other operator is the same, except
the tail `~>`, which Whisker spells `catch` (below). meow's keywords are
ordinary names in Whisker: `nyan := 1` is valid there.

### `catch` and `~>` are one construct

`x ~> 0` and `x ~> err { ... }` in meow, `x catch 0` and `x catch err { ... }`
in Whisker, are one node in the shared AST, `ast.CatchExpr`, spelled two ways.
The node has a default value (`Right`) or a handler (`Handler`, a lambda of one
parameter, the error), never both; a handler is told from a default value by
the name and block it is written with, not by what the value turns out to be at
run time. A function written as a default value is returned, never called.

The Whisker dialect's `Catch` field holds the word. It is contextual: the
Whisker parser reads it as an operator after an operand (the lowest precedence
there is) and leaves it an ordinary name everywhere else, so `catch := 1` is a
binding. Whisker refuses `~>`, and meow has no word for it.

Both parsers keep reading the forms they retired, so that the checker can
refuse them with a pointer to the new spelling and the formatter can rewrite
them: Whisker's `recover(x, v)` and `x |> recover(v)` (marked `Recover` on the
node), and meow's `x ~> paw(err) { ... }` (a lambda in `Right`). The formatter
leaves a `recover` whose fallback may be a function as written, since `catch`
returns a function where `recover` called it. A dialect with
parentheses around every header's subject, as meow has, needs no rule about a
brace after a name; Whisker's parser reads `x catch name {` in an `if`, `for`
or `match` header as a default value, and the brace as the body.

### `int | error` and `int | furball` are one signature

A function that can fail says so in its result type: `fn parse(s string) int |
error` in Whisker, `meow parse(s string) int | furball` in meow. The two read
into one node, `ast.ResultType`, with the type returned on success in `Value`
and the one error type in `Err`. The bar is its own token, `token.BAR`, in both
dialects, and neither names it any other way. `error` and `furball` are the
same type word (the table above), so the right of the bar is a `BasicType` named
`furball` in both ASTs, or a `NamedType` for a type the program defined
(`int | ParseError`).

A result of `error` or `furball` alone is not a `ResultType` but the same
`BasicType`: the checker reads it as a function that returns no value on
success and may fail. Only that one type word is special; `fn make()
ParseError` returns a value.

The checker keeps what a function declares in `types.FuncType.Fail` (nil when it
declares nothing, `FurballType` for `| error`, the type itself for `|
ParseError`), apart from `Return`, so that codegen and the interpreter, which
read `Return`, are not told anything new. What they do read is
`TypeInfo.FailReturns`: the `return` statements in such a function whose value
may be an error, which both backends raise instead of handing back. Messages
that name the signature are spelled by the dialect: `int | error` and
`fail` in Whisker, `int | furball` and `hiss` in meow.

The builtins Whisker renames are those in its builtin table in
`pkg/dialect/whisker.go`: `nya`→`print`, `hiss`→`fail`, `gag`→`try`,
`is_furball`→`is_error`, `scram`→`exit`, `lick`→`map`, `picky`→`filter`,
`curl`→`reduce`, `whiff`→`contains`, `track`→`index_of`, `shred`→`split`,
`tangle`→`join`, `nibble`→`slice`, `judge`→`assert`, `expect`→`assert_eq`,
`refuse`→`assert_not`, and `to_int`/`to_float`/`to_string`→`int`/`float`/`string`.
The others keep their names.

meow's own packages (`file`, `http`, `env`, `clock`, `random`, `json` and
`testing`) have no counterpart in Whisker. A dialect with a `GoInstead` table
(`pkg/dialect/dialect.go`) refuses every import written without `go`, including
one that happens to be a Go path, such as `import "strings"`; an import written
with `go` is never refused. The checker's error names what to write instead:
`import go "os"` for `file`, `assert` for `testing`, and for any other name the
form `import go "path"`. The Go packages reached with
`nab go` / `import go` are the same in both, and so is how the bridge reads their
values, including a Go struct's field with a dot.
