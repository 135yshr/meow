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
| keywords | the reserved words and the token each lexes to | `nyan`→`LET`, `meow`→`FUNC`, ... (45 words) | `let`→`LET` (reserved, but no longer a binding), `fn`→`FUNC`, ... (11 words) |
| builtins | each builtin name the dialect accepts → its canonical name | identity: `nya`→`nya` | `print`→`nya`, `map`→`lick`, ... |
| `LineComment` | what opens a comment to the end of the line | `#` | `//` |
| `BlockOpen`, `BlockClose` | what delimits a block comment | `-~` `~-` | `/*` `*/` |
| `Pipe` | how the pipe operator is written | `\|=\|` | `\|>` |
| `ShortBinding` | whether a binding is written `name := value` (and `name T := value`) instead of with a keyword | no: `nyan x = 1`, or a bare `x = 1` | yes |
| `Prefixes` | the name prefixes that mark a test function (see below) | `test_`, `prop_`, `fuzz_`, `catwalk_` | `test`, `prop`, `fuzz`, `example` |
| `RetiredPrefixes` | a prefix the dialect no longer reads → the one that replaced it | none | `catwalk_`→`example`, `test_`→`test`, `prop_`→`prop`, `fuzz_`→`fuzz`, `example_`→`example` |
| tokenNames | how an error message names a token type | `LET` is named `NYAN` | `LET` is named `let`, and `DEFINE` is named `:=` |
| terms | the dialect's word for a meow word in the checker's messages (`Dialect.Term`) | meow's words for the built-in sums: `Option`→`hunt`, `Result`→`landing`, `Some`→`caught`, `None`→`missed`, `Ok`→`landed`, `Err`→`tumbled` | `sniff`→`if`, `basket`→`dict`, `kitty`→`struct`, ... |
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

The checker writes its messages in meow's words — `sniff`, `basket`,
`paw(int) int` — and a checker made with `checker.NewWithDialect` puts each
through `Dialect.Term`, so a Whisker program reads `if` where a meow one
reads `sniff`, and `assigned fn(int) int`. Where a sentence takes a different shape
in Whisker, such as how to rename an import, the checker writes the Whisker
sentence itself.

The voice is the dialect's too. meow opens every message with `Hiss!` and
closes it with `nya~`; those two are terms like any other, and Whisker's are
`error:` and nothing, so its programs and its tool say `error: Division by
zero` where meow says `Hiss! Division by zero, nya~`. Messages are still
written in meow's voice and keep it inside, since some code tells a failure
apart by its words; `Dialect.Say` and
`meowrt.Say` put a message in the dialect's voice where it is printed: a
an uncaught error, the test runner's lines, the `whisker`
tool's own messages and the playground's.

A broken contract is not an error and has a voice of its own, the `Yowl!`
term: meow opens its report with `Yowl!` and closes it with `nya~` (`Yowl! abs
broke its vow: prey >= 0, nya~`), and Whisker says `contract violated:` and
names the clause (`contract violated: abs ensures result >= 0`). The report
is not an error value, so it is built in the runtime's voice, from the terms
`Yowl!`, `beg`, `vow` and `prey`, rather than put through `Say`; the clause
is quoted in the program's own words (`prey` or `result`).

The interpreter does the same for the one message that says part of the
program back — an import the playground cannot load — once
`Interpreter.SetDialect` has told it the dialect.

The runtime's messages go through a word table too, `meowrt.Word`, set with
`meowrt.UseWords` from `Dialect.RuntimeWords`: each builtin the dialect
renames, and its terms. A Whisker program's `map` on a non-list says
`map requires a List`, not `lick`; a function value prints as `<fn name>`;
the built-in sums print as `Some(1)` or `caught(1)`. A compiled program gets the
table from a `dialect_words.go` the compiler writes beside `main.go` — a file
of its own, so a Whisker program and its meow equivalent still transpile to
the same Go. The interpreter installs its own dialect's table at the start of every run, so a meow interpreter never speaks the last Whisker one's words.

### Builtins have one table and canonical names

`pkg/builtins` holds the one table of builtins. Each entry has:

- its **canonical name** — the meow name, `nya`, `lick`, `len`, ...;
- its arity;
- the Go function generated code calls (`meow.Nya`);
- the same function, for the interpreter to run;
- whether it has side effects, which a pure function may not call.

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
| `Test` | an assertion test | `test_` | `test` |
| `Prop` | a property, run on generated inputs | `prop_` | `prop` |
| `Fuzz` | a fuzz target, and the prefix of a fuzz file | `fuzz_` | `fuzz` |
| `Output` | a function whose printed output is compared with its trailing `Output:` comment block, as Go's `Example` functions are | `catwalk_` | `example` |

Whisker's prefixes carry no underscore, because its names are camelCase: the
prefix is followed by a capital (`testParse`, `exampleGreeting`), and
`testimony` is not a test. `catwalk_` is a cat word, so Whisker spells it
`example`, after Go's name for the same thing. The comment that opens the
block is the dialect's own line comment, `# Output:` in meow and
`// Output:` in Whisker. The mapping is by position in the table, not by
name: a meow `catwalk_greeting` and a Whisker `exampleGreeting` are the same
test.

A prefix belongs only to the dialect whose table holds it. In meow,
`example_greeting` is an ordinary function, never run as a test; in Whisker,
`catwalk_greeting` is not read as one either. Whisker keeps no migration
period: its `RetiredPrefixes` names `catwalk_`, `test_`, `prop_`, `fuzz_` and
`example_`, and `whisker test` stops with an error that says what to rename the
function to (`catwalk_greeting` to `exampleGreeting`, `test_add` to `testAdd`)
rather than leave it unrun.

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

## Numbers

Both dialects have exactly three numeric types: `int` (Whisker `Int`), 64-bit
signed; `uint` (`UInt`), 64-bit unsigned; and `float` (`Float`), IEEE 754
binary64. `uint` is a reserved word in meow, a type keyword with its own token
(`TYPE_UINT`); in Whisker `UInt` is a predeclared name, like `Int`. An unsigned
literal is written with the suffix `u` (`1024u`), the same in both: the lexer
reads it as `UINT`, and a literal past `18446744073709551615` is a parse error. The three
are never mixed: `h % 1024` with a `uint` is a type error, and `-1u` is one too.
Whisker's parser does not know `int8` … `uint64`, `uintptr`, `byte`, `rune`,
`float32` or `float64` as type names; they reach the checker as unknown names,
and `removedNumericHint` adds what to write instead.

An `int` does not wrap around. An operation that leaves the range — `+`, `-`,
`*`, unary `-` of the smallest `int`, and `/` or `%` of it by `-1` — is a
defect, as a division by zero is, and ends the program with status 3. A
literal past `9223372036854775807` is a parse error. A `uint` does not wrap
either: `+`, `-` and `*` that leave 0 … 18446744073709551615 are the same defect.

All three backends share one set of checked helpers in `runtime/meowrt`
(`AddInt`, `SubInt`, `MulInt`, `DivInt`, `ModInt`, `NegInt`, and `AddUInt`,
`SubUInt`, `MulUInt`, `DivUInt`, `ModUInt` for `uint`):

- The boxed operators (`meow.Add` …) call them on two `Int` values.
- Typed codegen, where both operands are native `int64` (or `uint64`), writes the call
  (`meow.AddInt(a, b)`, `meow.AddUInt(a, b)`) in place of Go's operator. `float` arithmetic stays
  Go's own.
- The interpreter uses the boxed operators, so it needs nothing of its own.

## How Whisker corresponds to meow

Whisker's own documents (`docs/whisker/`) describe it without reference to
meow. This table is for the maintainers of both: every one of meow's 45
keywords, and what it is in Whisker, except the three loop words (`purr`, `bolt` and `slink`) that are reserved only so the parser can refuse them. **Reserved** means a Whisker reserved
word; **contextual**, a contextual keyword; **predeclared**, a predeclared
identifier; **syntax**, a form written without a word of its own; **removed**,
no counterpart.

| meow | Whisker | Kind |
|------|---------|------|
| `nyan` | `x := v` | syntax (`let` stays reserved, and refused) |
| `meow` | `fn` | reserved |
| `bring` | `return` | reserved, and refused: removed, a function gives its last expression |
| `sniff` | `if` | reserved |
| `scratch` | `else` | reserved |
| `peek` | `match` | reserved |
| `nab` | `import` | reserved |
| `paw` | `fn(…) { … }` | syntax |
| `nya` | `print` | predeclared |
| `lick` | `map` | predeclared |
| `picky` | `filter` | predeclared |
| `curl` | `fold` | predeclared |
| `yarn` | `true` | predeclared |
| `hairball` | `false` | predeclared |
| `int` | `Int` | predeclared |
| `uint` | `UInt` | predeclared |
| `float` | `Float` | predeclared |
| `string` | `String` | predeclared |
| `bool` | `Bool` | predeclared |
| `litter` | `list` | predeclared |
| `basket` | `dict` | predeclared |
| `kitty` | `type X struct { … }` | contextual (`struct`) |
| `pose` | `type X interface { … }` | retired in both: an error says what to write |
| `pounce` | `effect fn` | contextual (`effect`) |
| `beg` | `requires` | contextual (`requires`) |
| `vow` | `ensures` | contextual (`ensures`) |
| `prey` | `result` | contextual (`result`) |
| `breed` | `type X = T` | syntax |
| `collar` | `type X T` | syntax |
| `groom` | `fn (x X) m() { … }` | retired in both: an error says what to write |
| `self` | the receiver's name | removed |
| `flaunt` | — | removed |

The output-comparing test function is `catwalk_*` in meow and `exampleXxx` in
Whisker (`Prefixes.Output`); Whisker's other test prefixes are `testXxx`,
`propXxx` and `fuzzXxx`.

meow's operators `|=|` (pipe) and its comments `#` and `-~ … ~-` are written
`|>`, `//` and `/* … */` in Whisker. Every other operator is the same. meow's keywords are
ordinary names in Whisker: `nyan := 1` is valid there.

### The built-in sums: one type, two spellings

`hunt[T]` with `caught(x)` and `missed`, and `landing[T, E]` with `landed(v)`
and `tumbled(e)`, are `Option[T]` with `Some(x)` and `None`, and `Result[T, E]`
with `Ok(v)` and `Err(e)`, in Whisker. They are one pair of types, defined once
in `pkg/prelude`, and held under the internal names `__Option`, `__Some`,
`__None`, `__Result`, `__Ok` and `__Err` (`prelude.Option` and the rest). A
user cannot write a name that starts with `__`, so a program may declare its own
`Option` or `Result` without touching them.

Each dialect gives a word to the shared name (`dialect.SumPrefix`,
`Dialect.SpellSum`): meow's parser turns the keyword tokens `hunt`, `caught`,
`missed`, `landing`, `landed` and `tumbled` into the internal names when it
reads them, and Whisker's records the names it reads (`Option`, `Some`, ...)
and renames them at the end of the parse unless the program declares the name
itself. Messages, `String()` of a value and the checker's types go back through
`SpellSum`, so each dialect sees its own words. A name the user declared is
never respelled.

There is no built-in error type, so no type word for one: `furball` and `Error`
are refused where a type is written, with a message that names the choices (a
type of the program's own, `string` for a message, or `hunt` or `Option` when
no reason is needed).

### `x ? f` and `x?` are one node

`x?` and `x ? f` are one node in the shared AST, `ast.TryExpr`, with an
optional `Map` for the `f`. The two dialects write it the same way, and the
parser decides which form it has from what follows the `?` on the same line
(`pkg/parser.parseTry`, `pkg/whisker.parseTry`). The desugar pass turns it into
a match (see `pkg/desugar`), `f(e)` in the arm that passes an `Err` on, and the
checker retargets the arms for an `Option`.

The builtins Whisker renames are those in its builtin table in
`pkg/dialect/whisker.go`: `nya`→`print`,
`scram`→`exit`, `lick`→`map`, `picky`→`filter`,
`curl`→`fold`, `whiff`→`contains`, `track`→`index_of`, `shred`→`split`,
`tangle`→`join`, `nibble`→`slice`, `judge`→`assert`, `expect`→`assert_eq`,
`refuse`→`assert_not`, `settle`→`unwrapOr`, `knead`→`flatMap`, `pace`→`range`,
`prowl`→`each`, `scent`→`keys`, `snag`→`get`, `stalk`→`find`, and the five
conversions `chew_int`→`parseInt`, `chew_float`→`parseFloat`, `voice`→`toString`,
`fluff`→`toFloat` and `clip`→`truncate`. The others keep their names.

meow's own packages (`env`, `clock`, `random` and `testing`) have no
counterpart in Whisker. (`file`, `http` and `json` are gone from meow too: both
dialects reach Go's `os`, `net/http` and `encoding/json` with `nab go` /
`import go`.) A dialect with a `GoInstead` table
(`pkg/dialect/dialect.go`) refuses every import written without `go`, including
one that happens to be a Go path, such as `import "strings"`; an import written
with `go` is never refused. The checker's error names what to write instead:
`import go "os"` for `file`, `assert` for `testing`, and for any other name the
form `import go "path"`. The Go packages reached with
`nab go` / `import go` are the same in both, and so is how the bridge reads their
values, including a Go struct's field with a dot.
