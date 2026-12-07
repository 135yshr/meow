# Dialects

The compiler reads its source through a **dialect**: a table that decides how a
program is *read*, and nothing after that. **meow**, where every keyword is a
cat word, is the only dialect now. Whisker, which used to be the second one,
has become a separate language with its own compiler, maintained in
[whisker-site](https://github.com/135yshr/whisker-site)
(<https://whisker.oreha.dev/>). The mechanism stays, and meow uses it.

```text
 .nyan ─ lexer(meow) ─ parser (pkg/parser) ─ AST ─ checker ─ codegen ─ Go
                                                            └ interpreter
```

Everything past the parser reads the AST only: the checker, codegen, the
interpreter and the runtime. A dialect decides how source becomes that AST and
how messages are worded, nothing more.

`internals.md` describes the later stages in depth.

## What a dialect decides

A dialect is a `*dialect.Dialect` in `pkg/dialect`:

| Field | What it holds | meow |
|---|---|---|
| keywords | the reserved words and the token each lexes to | `nyan`→`LET`, `meow`→`FUNC`, ... (45 words) |
| builtins | each builtin name the dialect accepts → its canonical name | identity: `nya`→`nya` |
| `LineComment` | what opens a comment to the end of the line | `#` |
| `BlockOpen`, `BlockClose` | what delimits a block comment | `-~` `~-` |
| `Pipe` | how the pipe operator is written | `\|=\|` |
| `ShortBinding` | whether a binding is written `name := value` (and `name T := value`) instead of with a keyword | no: `nyan x = 1`, or a bare `x = 1` |
| `Prefixes` | the name prefixes that mark a test function (see below) | `test_`, `prop_`, `fuzz_`, `catwalk_` |
| `RetiredPrefixes` | a prefix the dialect no longer reads → the one that replaced it | none |
| tokenNames | how an error message names a token type | `LET` is named `NYAN` |
| terms | the dialect's word for a meow word in the checker's messages (`Dialect.Term`) | meow's words for the built-in sums: `Option`→`hunt`, `Result`→`landing`, `Some`→`caught`, `None`→`missed`, `Ok`→`landed`, `Err`→`tumbled` |
| `Ext` | the source file extension | `.nyan` |

### Token types are neutral

`pkg/token` names keyword tokens by what they do — `LET`, `FUNC`, `RETURN`,
`IF`, `FOR`, `LAMBDA`, ... — not by how one dialect spells them. The lexer asks
its dialect which token a word is (`Dialect.Lookup`); a word the dialect does
not reserve is an `IDENT`. So `let` is an ordinary name in meow.

meow's syntax errors have always named a keyword token by its upper-cased cat
word (`expected IDENT but got MEOW`). The meow dialect's `tokenNames` keeps
those messages as they were.

### Error messages speak the program's dialect

The checker writes its messages in meow's words — `sniff`, `basket`,
`paw(int) int` — and a checker made with `checker.NewWithDialect` puts each
through `Dialect.Term`, so a dialect with other words would have its own read
back.

The voice is the dialect's too. meow opens every message with `Hiss!` and
closes it with `nya~`; those two are terms like any other. Messages are still
written in meow's voice and keep it inside, since some code tells a failure
apart by its words; `Dialect.Say` and
`meowrt.Say` put a message in the dialect's voice where it is printed: an
uncaught error, the test runner's lines and the playground's.

A broken contract is not an error and has a voice of its own, the `Yowl!`
term: meow opens its report with `Yowl!` and closes it with `nya~` (`Yowl! abs
broke its vow: prey >= 0, nya~`). The report
is not an error value, so it is built in the runtime's voice, from the terms
`Yowl!`, `beg`, `vow` and `prey`, rather than put through `Say`; the clause
is quoted in the program's own words.

The interpreter does the same for the one message that says part of the
program back — an import the playground cannot load — once
`Interpreter.SetDialect` has told it the dialect.

The runtime's messages go through a word table too, `meowrt.Word`, set with
`meowrt.UseWords` from `Dialect.RuntimeWords`: each builtin the dialect
renames, and its terms. A function value prints as `<fn name>`;
the built-in sums print as `caught(1)`. A compiled program gets the
table from a `dialect_words.go` the compiler writes beside `main.go` — a file
of its own, so the rest of the generated Go does not depend on the dialect.
The interpreter installs its own dialect's table at the start of every run.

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

| Field | Marks | meow |
|---|---|---|
| `Test` | an assertion test | `test_` |
| `Prop` | a property, run on generated inputs | `prop_` |
| `Fuzz` | a fuzz target, and the prefix of a fuzz file | `fuzz_` |
| `Output` | a function whose printed output is compared with its trailing `Output:` comment block, as Go's `Example` functions are | `catwalk_` |

The comment that opens the block is the dialect's own line comment, `# Output:`
in meow.

A prefix belongs only to the dialect whose table holds it. In meow,
`example_greeting` is an ordinary function, never run as a test. A dialect's
`RetiredPrefixes` names prefixes it no longer reads; its test runner stops with
an error that says what to rename such a function to, rather than leave it
unrun. meow retires none.

### Binding is spelled by the dialect

A binding is one statement in the AST, an `ast.VarStmt`; what differs is
how it is written. meow writes `nyan x = 1`, or a bare `x = 1`
(`Dialect.ShortBinding` is off).

`:=` is the token `DEFINE`. The one lexer reads it for every dialect; meow's
parser has no rule for it and refuses it like any other stray token.

## Choosing a dialect

- `lexer.New(src, file)` reads meow; `lexer.NewWithDialect(src, file, d)` reads
  `d`.
- `compiler.New(logger)` reads meow; `(*Compiler).SetDialect(d)` chooses
  another.
- `checker.New()` checks meow; `checker.NewWithDialect(d)` resolves builtin
  names through `d` and rewrites each name that reaches a builtin to the
  canonical one.

## Numbers

meow has exactly three numeric types: `int`, 64-bit
signed; `uint`, 64-bit unsigned; and `float`, IEEE 754
binary64. `uint` is a reserved word in meow, a type keyword with its own token
(`TYPE_UINT`). An unsigned
literal is written with the suffix `u` (`1024u`): the lexer
reads it as `UINT`, and a literal past `18446744073709551615` is a parse error. The three
are never mixed: `h % 1024` with a `uint` is a type error, and `-1u` is one too.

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

### The built-in sums: one type, spelled by the dialect

`hunt[T]` with `caught(x)` and `missed`, and `landing[T, E]` with `landed(v)`
and `tumbled(e)`, are one pair of types, defined once
in `pkg/prelude`, and held under the internal names `__Option`, `__Some`,
`__None`, `__Result`, `__Ok` and `__Err` (`prelude.Option` and the rest). A
user cannot write a name that starts with `__`, so a program may declare its own
`Option` or `Result` without touching them.

Each dialect gives a word to the shared name (`dialect.SumPrefix`,
`Dialect.SpellSum`): meow's parser turns the keyword tokens `hunt`, `caught`,
`missed`, `landing`, `landed` and `tumbled` into the internal names when it
reads them. Messages, `String()` of a value and the checker's types go back through
`SpellSum`, so a program sees its own dialect's words. A name the user declared is
never respelled.

There is no built-in error type, so no type word for one: `furball` is
refused where a type is written, with a message that names the choices (a
type of the program's own, `string` for a message, or `hunt` when
no reason is needed).

### `x ? f` and `x?` are one node

`x?` and `x ? f` are one node in the AST, `ast.TryExpr`, with an
optional `Map` for the `f`. The parser decides which form it has from what
follows the `?` on the same line (`pkg/parser.parseTry`). The desugar pass turns it into
a match (see `pkg/desugar`), `f(e)` in the arm that passes an `Err` on, and the
checker retargets the arms for an `Option`.

### Imports

meow's own packages are `env`, `clock`, `random` and `testing`. (`file`, `http`
and `json` are gone: a program reaches Go's `os`, `net/http` and
`encoding/json` with `nab go`.) A dialect with a `GoInstead` table
(`pkg/dialect/dialect.go`) has none of meow's own packages: it refuses every
import written without `go`, and the checker's error names what to write
instead. meow has no `GoInstead` table. An import written with `go` is never
refused, and the bridge reads a Go package's values the same way whatever the
dialect, including a Go struct's field with a dot.
