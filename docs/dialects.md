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
| keywords | the reserved words and the token each lexes to | `nyan`→`LET`, `meow`→`FUNC`, ... (34 words) | `let`→`LET`, `fn`→`FUNC`, ... (11 words) |
| builtins | each builtin name the dialect accepts → its canonical name | identity: `nya`→`nya` | `print`→`nya`, `map`→`lick`, ... |
| `LineComment` | what opens a comment to the end of the line | `#` | `//` |
| `BlockOpen`, `BlockClose` | what delimits a block comment | `-~` `~-` | `/*` `*/` |
| `Pipe` | how the pipe operator is written | `\|=\|` | `\|>` |
| tokenNames | how an error message names a token type | `LET` is named `NYAN` | `LET` is named `let` |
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

## Choosing a dialect

- `lexer.New(src, file)` reads meow; `lexer.NewWithDialect(src, file, d)` reads
  `d`.
- `compiler.New(logger)` reads meow; `(*Compiler).SetDialect(d)` chooses
  another.
- `checker.New()` checks meow; `checker.NewWithDialect(d)` resolves builtin
  names through `d` and rewrites each name that reaches a builtin to the
  canonical one.
