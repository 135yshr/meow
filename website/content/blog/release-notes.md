---
title: "Meow Programming Language Release Notes"
description: "Summary of features and changes in each Meow Programming Language release, organized from newest to oldest."
weight: 1
---

A summary of features and changes in each Meow Programming Language release, organized from newest to oldest. Each release from v0.20.0 to v0.21.4 also has its own post, with runnable `.nyan` examples and upgrade notes; see the [blog index]({{< relref "blog/_index.md" >}}). The notes below cover every release.

---

## Unreleased: a purely functional language

Meow and Whisker are now purely functional. Everything is an expression, a
function gives its last expression, functions are pure unless marked as having
effects, and a failure is a `Result` and nothing else. Most of what was removed
is a compile error whose message says what to write, and `meow fmt` and
`whisker fmt` rewrite the mechanical part. **Several of these changes break
existing programs.**

### Breaking changes

**Removed**

- **Loops and reassignment.** `for`, `break`, `continue` (meow: `purr`, `bolt`,
  `slink`) and assigning to a name again. Iterate with `map`, `filter`, `fold`,
  `each`, `range` and recursion (meow: `lick`, `picky`, `curl`, `prowl`,
  `pace`). A function whose last act is to call itself runs as a loop.
- **Sized integers.** `int8` … `uint64`, `byte`, `rune` and `float32`. `Int`
  (meow: `int`) is 64-bit and signed, and an overflow is a defect. There is one
  unsigned type, `UInt` (meow: `uint`), described below.
- **The built-in error type.** `T | error` (meow: `T | furball`), `catch`
  (meow: `~>`), `err` (meow: `hiss`) and the types `Error` and `furball`.
- **Methods and interfaces.** `groom` and `pose` in meow, `fn (x T) m()` and
  `interface` in Whisker. Write a function that takes the value first, a sum
  type for a closed set of cases, or a function parameter.
- **The `file`, `http` and `json` modules.** Use Go's `os`, `net/http` and
  `encoding/json` with `import go` (meow: `nab go`).
- **Conversions.** `int()`, `float()`, `string()`, `to_int`, `to_bytes`,
  `to_runes` and `round`. What is left is `parseInt`, `parseFloat`, `toString`,
  `toFloat` and `truncate` (meow: `chew_int`, `chew_float`, `voice`, `fluff`,
  `clip`), and `toUInt` and `toInt` (meow: `sheathe`, `unsheathe`) between
  `Int` and `UInt`: seven in all.

**Changed**

- **Go calls are checked against Go's types.** The compiler reads the types of
  the Go packages a program imports, so a wrong number or type of argument to a
  Go function or method is a compile error instead of a defect when the program
  runs (`Argument 1: expected String but got Int`), and what a call answers has
  the type Go gives it instead of `Dynamic` (meow: `mystery`). Several results of
  a Go function are a tuple, not a list. A Go array is a `List`, and only a byte
  slice is a `String`. A program that treated a result as another type than Go
  says it is, which used to fail when it ran, now fails when it is compiled. If
  the types of a package cannot be read (no Go toolchain, a package that will not
  load), its calls are checked when the program runs, as before.
- **A field of a Go struct is read with a dot.** `parsed.host` is the way, and
  `parsed["host"]` is a compile error that says so. A `Dynamic` (what
  `json.unmarshal(text, _)` gives) and a `Dict` are still read by key. A Go
  struct no longer goes where a `Dict` is expected. A method of a Go value is
  typed: one with no result of its own answers its receiver, one that can fail
  answers a `Result` that cannot be dropped as a statement of its own, and a
  method read without a call is a function of its signature.
- **A Go named number keeps its Go type through arithmetic.** `time.second * 90`
  is a `time.Duration`, as it is in Go, so `(time.second * 90).string()` works and
  shows `1m30s`; before, the result lost the type at run time and the call failed
  with `Cannot call string on a Int`. A plain number takes the place of Go's
  untyped constant, so `90 * time.second`, `time.second + n` and `-time.second`
  are a `time.Duration` too, and `time.second / time.millisecond` is one that is
  still an `Int` where an `Int` is wanted. It prints as the number it is. The same
  holds for a type read as a `UInt`, a `Float` or a `String`, in the compiled
  program and the playground. **Breaking:** two different named types no longer
  meet. `time.second + time.january` (a `Duration` and a `Month`) was accepted and
  is now a compile error, as it is in Go. A result that does not fit a type
  narrower than an `Int` (an `os.FileMode`) is a defect.
- **A Go `uint`, `uint64` or `uintptr` is a `UInt`.** A parameter of that type
  takes a `UInt` and nothing else, so an `Int` there is now a compile error:
  `strconv.formatUint(5, 10)` is written `strconv.formatUint(5u, 10)`. A result
  past the largest `Int` is a number to calculate with and no longer an opaque
  value that shows as `<uint64 …>`. A `uint8` … `uint32` is still an `Int`.
- **A Go pointer to a number or text is a value of its own.** `flag.int(...)`,
  a `*string` field and the like are no longer read as the `Int` or `String`
  they point at: they are typed `*Int` (meow: `*int`), held as the pointer, shown
  as `<*Int>`, and `()` when nil, so `p == ()` asks. Read what they point at
  with `.deref()`, which reads again each time (a defect on nil). **A program
  that used such a result as a number or text no longer compiles**: write
  `n.deref() + 1` where it wrote `n + 1`, and `flag.parse()` first. The error
  names `.deref()`. Two pointers are compared only with `()` (`p == q` is a
  compile error that names `.deref()`). A Go parameter of type `*T` takes a
  pointer, `()` or a `T`, and the Go type pointed at must match: a `*Int` from
  `flag.int` is not a `*int64`. A pointer type cannot be written in an annotation (`*Int` is a parse
  error that names `.deref()`).
- **A property's `litter[T]` is made of `T`s.** A `prop_` function (and the
  contract check of a function with a `vow`) used to give every `litter`
  parameter a list of ints, whatever its element type. A `litter[string]`,
  `litter[uint]`, `litter[float]`, `litter[bool]` or `litter[litter[int]]`
  (Whisker: `List[String]` and so on) now gets elements of that type, and a
  failing list is shrunk by shrinking its elements. A property that passed on
  the wrong values may now fail. A `litter` of an element that cannot be
  generated (`litter[basket[int]]`, a tuple, a declared type) is refused, where
  it used to run on ints. A `litter` with no type argument is still a list of
  ints.
- **Everything is an expression.** A function gives its last expression, and
  `if`/`else`, `match` and blocks have values. `return` (meow: `bring`) is
  **removed**: a compile error that says what to write instead (the word stays
  reserved), and the `no-return` and `unreachable-code` lint rules are gone
  (there is no statement left that code can follow unreached). For an early
  exit, give each path its value with `if`/`else` or `match` (meow:
  `sniff`/`scratch` or `peek`), or use `?`.
- **The interpreter stops a deep recursion at 10000 calls** (it was 250000),
  the same limit as the playground, which a recursion written as an `if`/`else`
  or `match` value fits in the
  stack with room to spare; a deeper one is the `recursion depth exceeded`
  defect it always was. A self tail call takes no depth, and a compiled program
  is not limited.
- **Deeply nested source no longer overflows the stack.** The parsers (meow and
  Whisker) refuse expressions and blocks nested more than 1000 levels deep, as
  a parse error at the place it passes. The interpreter behind the playground
  counts the expressions being evaluated in the same budget as the calls (a
  call is worth 32, an expression one level deeper 1), so a recursion under
  hundreds of levels of expression ends in `recursion depth exceeded` instead
  of taking the tab down. A program written by a person is not affected.
- **An overflow names the type the way the program writes it.** In Whisker the
  defect reads `does not fit in an Int` (or `a UInt`); meow still says `int`
  and `uint`.
- **Pure by default.** A function that prints, reads the clock or calls Go has to
  be marked `effect fn` (meow: `pounce meow`). Only an effect function, or the
  top level, may call one.
- **`match` / `peek` must be exhaustive**, and conditions must be `Bool`.
- **An unused non-unit value is a compile error.** Discard one on purpose with
  `_ := f()` (meow: `nyan _ = f()`).
- **`Result` is the only way to fail.** Whisker has `Result[T, E]` with
  `Ok`/`Err` and `Option[T]` with `Some`/`None`; meow has `landing[T, E]` with
  `landed`/`tumbled` and `hunt[T]` with `caught`/`missed`. `E` is a type of your
  own, a `String`, or nothing at all (`Option`).
- **`?` has four forms**: `r?`, `r ? f` (map the error, then stop), `o ? f`
  (an `Option` becomes an `Err`) and `o?` (in a function that returns an
  `Option`).
- **Text and Go.** `parseInt` and `parseFloat` (meow: `chew_int`, `chew_float`)
  give an `Option`. A Go call whose last result is an `error` gives a
  `Result[T, String]`, so `os.readFile(path)` is `os.readFile(path)?` or a
  `match`. A Go out-parameter is written `_`: `json.unmarshal(text, _)`.
- **Names.** Whisker's functions, bindings, parameters and fields are camelCase
  (`unwrapOr`, `parseAge`, `testAdd`), its types PascalCase (`Int`, `String`,
  `List[T]`, `Dict[V]`, `Unit`), and Go members start in lower case
  (`strings.toUpper`). Meow's built-in functions are cat words, and its
  built-in sum types and constructors are keywords.
- **Contracts are unchanged**: `requires` / `ensures` / `result`
  (meow: `beg` / `vow` / `prey`).
- **A test function gives nothing back.** A function of a test file whose name
  starts with a test prefix (meow: `test_`, `prop_`, `fuzz_`, `catwalk_`;
  Whisker: `testXxx`, `propXxx`, `fuzzXxx`, `exampleXxx`) with a return type
  written, `bool` or even `unit`, is a compile error: `test function test_eq
  returns nothing: state what it checks with judge` (Whisker: `assert`). A
  `prop_` or `fuzz_` function that returned `false` used to pass, because only
  an assertion or a `?` fails a test; a `test_` one failed in `go build`. Drop
  the return type and write the check with `judge`, `expect` or `refuse`
  (Whisker: `assert`, `assertEq`, `assertNot`).
- **The seeds of a property or a fuzz target are checked.** A `seed(...)` in a
  `prop_` or `fuzz_` function (Whisker: `propXxx`, `fuzzXxx`) takes one value
  for each parameter, of exactly that parameter's type, and `Int`, `UInt` and
  `Float` are never mixed: `seed(7)` for a `UInt` is a compile error that says
  to write `7u`, `seed(7u)` for an `Int` says `7`, `seed(7)` for a `Float` says
  `7.0`, and `seed(7.0)` for an `Int` says `7`. The same goes for the number of
  values, and a property's seed still may not use a parameter or a name the body
  binds. A fuzz seed has to be a literal (a number, a string, a bool), because
  it becomes an entry of Go's fuzz corpus, and a fuzz parameter has to be an
  `Int`, `UInt`, `Float`, `String` or `Bool`; a seed that was an expression used
  to become `0` without a word, and a parameter of another type was fuzzed as an
  `Int`. These are errors with a position when the program is checked, so
  `meow test` finds them without `-fuzz`, where a seed of the wrong type used to
  end as a Go build error.

**Added**

- **`UInt`** (meow: `uint`), a 64-bit unsigned integer from `0` to
  `18446744073709551615`, written with the suffix `u`: `1024u`, the same in meow
  and Whisker. It is never mixed with `Int` or `Float` (`h % 1024` is an error,
  write `h % 1024u`), and has no negative: `-1u` is an error, and a subtraction that
  goes below `0u` is a defect. `+` `-` `*` `/` `%` and the comparisons work on it, and an
  overflow or a division by zero is a defect, as for `Int`. `toUInt` and `toInt`
  (meow: `sheathe`, `unsheathe`) move between `Int` and `UInt`, giving `None`
  (meow: `missed`) when the number does not fit; `toString` and `toFloat` (meow:
  `voice`, `fluff`) take a `UInt` as well. `uint` is now a reserved word in meow,
  so a program that used it as a name must rename it. `verify` proves over it as
  an unsigned 64-bit vector, and `export lean` writes it as `Nat` with a
  hypothesis `x < 2 ^ 64` for each `UInt` argument, and for each `UInt` inside a
  tuple or list argument. A property test (`prop_`) and a fuzz test (`fuzz_`)
  take a `UInt` parameter: the generator draws from the whole range, with `0`,
  `1`, the largest `Int`, one past it (`2^63`), the largest `UInt` and one below it as edge
  values, and a failing input is shrunk toward `0u`; a seed may be `5u`. An
  untyped Go integer constant past the largest `Int` that fits 64 unsigned bits,
  `math.MaxUint64` among them (meow: `math.max_uint64`, Whisker:
  `math.maxUint64`), is a `UInt`, in the playground too; a constant that fits
  neither is still refused. `test -mutate` changes a `UInt` literal as it does an
  `Int` one (`0u` to `1u`, any other to `0u`). Limit: a Go `Float` parameter does
  not take a `UInt` (convert it with `toFloat`).
- **Go types can be converted to.** A Go type written as a call is a conversion,
  as in Go: `time.Duration(5)`, `time.Month(3)`, `os.FileMode(420)`. The result
  has the type's methods, so `time.Duration(n).string()` works for a number read
  from a file or the command line. The type is written as Go spells it, with its
  capital, in Whisker and meow alike; `time.duration(5)` is a compile error that
  says to write `time.Duration(5)`. The argument has to be what the type is read
  as (`Float` is not an `Int`: `time.Duration(1.5)` is a compile error), a type
  narrower than an `Int` is held to its range (`os.FileMode(-1)` is a defect),
  and a struct has nothing it is read as, so `url.URL(x)` is refused when the
  program is compiled, not by `go build`. The playground converts to the types of
  the packages it has.
- **Go types can be written.** A type of an imported package is written
  `pkg.Type` wherever a type may be written: `fn hostOf(u url.URL) String`.
- **`fmt` moves `v["field"]` to `v.field`.** `meow fmt` and `whisker fmt` rewrite
  the index of a Go struct, chains included (`r["url"]["host"]` becomes
  `r.url.host`), and leave a `Dict`, a `url.Values` and a `Dynamic` alone. They
  need the Go packages' types, so a program with no Go import is not touched and
  nothing is rewritten when the packages cannot be read. They read them with no
  network (`GOPROXY=off`, `GOTOOLCHAIN=local`, `-mod=mod` added to `GOFLAGS`) and
  without showing the toolchain's messages, so a module that is not in the module
  cache is not read: build the program once, and `fmt` rewrites it. `fmt -w`
  writes through a temporary file and a rename, keeps the file's permissions,
  follows a symbolic link, and does not write a file that would not change.
- Record update `{ u | age: 21 }` and composition `f >> g`, `f << g`.
- Generics, with `comparable` and `ordered` constraints.
- List patterns `[]`, `[a, b]`, `[x, ..rest]`, and tuples `(a, b)` with tuple
  patterns and destructuring. `verify`, `export lean` and `test -mutate`
  handle them too: `verify` proves a function that calls itself on the rest of
  a list by induction on its length, `export lean` writes them as Lean's
  `List` and `×` with structural recursion, and `test -mutate` mutates tuple
  elements, pattern literals and ranges, and whether a list pattern has a
  rest.
- `sift` (Whisker: `partition`), which splits a list of results into values and
  errors.
- **Decoders, as in Elm.** A value of no known type, such as what
  `json.unmarshal(text, _)` gives back (a `Dynamic`, meow: `mystery`), is read
  into your own types by a `Decoder[T]` (meow: `palate[T]`), applied with
  `decode` (meow: `taste`), which gives a `Result[T, String]` (meow:
  `landing[T, string]`). The failure says where the value did not fit
  (`at .age: expected Int, found String`). Decoders are built from `asInt`,
  `asFloat`, `asString`, `asBool`, `asList`, `asDict`, `field` and
  `optionalField`, and combined with `decodeMap` … `decodeMap8`,
  `decodeAndThen`, `decodeSucceed`, `decodeFail` and `decodeOneOf` (meow:
  `taste_int` … `taste_basket`, `sniff_out`, `sniff_maybe`, `taste_map` …
  `taste_map8`, `taste_then`, `taste_serve`, `taste_spit`, `taste_any`). Every
  decoder is pure.
- **Whisker bindings may span lines.** `(\n  c,\n  d\n) := q` and
  `q (\n  Int,\n  Int\n) := (3, 4)` now work, as does a line break inside any
  parenthesis of a tuple or a call. The parser reads the left of `:=` as an
  expression and takes it for a pattern or a type once `:=` follows, instead of
  looking ahead for it. A binding's left side that is not a name, `_` or a tuple
  of them says so (`the left of := must be a name, _ or a tuple of them`).

### Guardrails for code an AI writes

`meow` and `whisker` can now gate a change an AI made, so that a person reviews
only its declarations and the machine refuses the rest. The declarations are
which functions are pure (no `effect`, meow: `pounce`), their contracts
(`requires` / `ensures`, meow: `beg` / `vow`) and the Go packages imported
(`import go`, meow: `nab go`). What cannot be shown sound is refused: a check
that does not reach a decision is a failure, not a pass. [Using Whisker as a
Guardrail for AI-Written Code](guardrails.md) describes the setup, with a GitHub
Actions job and a Claude Code hook, and what is not caught yet.

- **`check`, the one command for CI and agent hooks.** `meow check` and
  `whisker check [-since <rev>] [files]` run `verify -strict` and, with
  `-since`, `guard` on the same files. Both always run, so every problem is
  shown, and the exit status is 1 if either refuses.
- **`verify -strict` proves every pure function.**
  - A function with a contract must be proved. A counterexample, a function z3
    could not decide, and a function outside what is translated (`skipped`) are
    failures.
  - A function with no contract is proved for its divisions and for the
    `requires` of the functions it calls, so a division by a parameter that may
    be zero is a counterexample. Nothing is shown about its result. If it is
    outside what is translated, it is reported as skipped and does not fail,
    but a function that calls it is reported as unknown and fails.
- **`verify -strict` checks purity strictly.**
  - Calling a value whose type is not known (`Dynamic`, meow: `mystery`), or a
    method of a Go value, counts as an effect, so a pure function or a contract
    clause that does it is an error.
  - A value of no known type, or a builtin that has effects (`print`, meow:
    `nya`), may not stand where a pure function type is wanted: as an argument,
    a binding's value, a result, a field or an element of a list or dict. The
    same holds for a type that holds a pure function (`List[fn(Int) Int]`,
    `Option[fn(Int) Int]`, a tuple, a struct with such a field), and for a
    value whose type is only partly known (a `List[Dynamic]`, a tuple with an
    unknown member, a function whose result is unknown) where the type wanted
    holds a pure function at that place.
- **`guard -since <rev>`, for the declarations a change loosened.** It compares
  each file with the one it had at a git revision and reports each declaration
  that was loosened: a contract clause removed or changed, a pure function made
  an effect function, a function with a contract removed (or renamed), or a Go
  import added. A clause is compared as written, so a rewritten one is reported
  whether it is stronger or weaker. With no files, every file changed since the
  revision is compared, deleted ones and ones not yet added to git included. The
  exit status is 1 when anything is reported.

Without `-strict` (and outside `check` and `guard`) nothing changes.

### Updating a program

1. **Run the formatter once** over every source file, tests included:

   ```sh
   whisker fmt -w *.wsk
   meow fmt -w *.nyan
   ```

   It rewrites what can be moved without a change of meaning:

   - Whisker names: snake_case to camelCase (`unwrap_or` to `unwrapOr`), `int`
     to `Int`, `list[int]` to `List[Int]`, `string(v)` to `toString(v)`,
     `reduce` to `fold`, and Go members to a lowercase first letter
     (`strings.ToUpper` to `strings.toUpper`);
   - meow names: `Option` `Result` `Some` `None` `Ok` `Err` to `hunt` `landing`
     `caught` `missed` `landed` `tumbled`, and the old builtin names
     (`range`, `each`, `flat_map`, `keys`, `get`, `find`, `unwrap_or`,
     `parse_int`, `parse_float`, `to_string`, `to_float`, `truncate`) to
     `pace`, `prowl`, `knead`, `scent`, `snag`, `stalk`, `settle`, `chew_int`,
     `chew_float`, `voice`, `fluff`, `clip`;
   - the markers `pure` (before `fn`) and `trill`, which are gone;
   - the index of a Go struct, `v["host"]`, which becomes `v.host`;
   - the `return` / `bring` that can go without copying code: one that ends a
     body, one in each branch of a final `if`/`else` or `match`, an early exit
     at any depth (it becomes an `else`), an else-if chain, and a bare one in a
     function that gives nothing. In a lambda, only a final one, or branches
     whose values are all literals of one kind. A return whose removal would
     copy the rest of a block into more than one branch (such as
     `if a { if b { return 1 } } return 2`) is left as written.

   It leaves a source that does not parse as it is.

2. **Follow the compiler's messages**, each of which says what to write:

   - a loop or `purr`/`bolt`/`slink`: use `map` / `filter` / `fold` / `each` or
     recursion (meow: `lick` / `picky` / `curl` / `prowl`);
   - `T | error`, `catch`, `err`: declare `Result[T, E]` with an `E` of your own,
     and handle the result with `match`, `unwrapOr` or `?` (meow:
     `landing[T, E]`, `peek`, `settle`);
   - `int(v)`, `float(v)`: `parseInt` or `truncate` for `int(v)`, `parseFloat`
     or `toFloat` for `float(v)`, depending on the type of `v`;
   - a method or an interface: a plain function, a sum type, or a function
     parameter;
   - a call into `os`, `net/http` or `encoding/json`: add `?` or a `match`,
     since it now gives a `Result`;
   - an argument the compiler says is not the type Go wants (`Argument 1:
     expected UInt but got Int`): write the type Go asks for, `5u` for a Go
     `uint64` parameter, or `toFloat(n)` to give a `UInt` to a `Float`
     parameter;
   - a value that is computed and never used: use it, or bind it to `_`.

3. **Mark side effects.** A function the checker says is pure but prints or
   reads the outside world is an `effect fn` (meow: `pounce meow`).

4. **Do the rest by hand**: the `return` / `bring` that `fmt` could not remove
   (the compiler refuses each one, and says what to write), and the functions that were
   written with a counter that the loop body assigns to, which become a fold or
   a function that calls itself.

5. **Compile and test.** `whisker run`, `whisker lint`, `whisker test` (meow:
   `meow run`, `meow lint`, `meow test`) name whatever is left.

### Known gaps

- `verify` skips a list of tuples and any recursion other than on the rest of
  a list; `export lean` skips a range or a compared name inside a list or
  tuple pattern. Each is reported as `skipped`, with the reason.

---

## v0.42.0: a failure is a value — `?`, `err`, and defects — #253

A call of a function that can fail is now a value: the result it returns, or
the failure. Nothing passes a failure on by itself any more. The program says
where it goes: `x?` passes it on to the caller, and `x catch fallback` (meow:
`x ~> fallback`) turns it into a value. A failure is made with `return err(...)`
(meow: `bring hiss(...)`), and it is stored, put in a list and passed like any
other value until it is handled. What goes wrong because the program is wrong
(a division by zero, an index out of range, a builtin used wrongly) is not an
error but a **defect**, and nothing handles it: the program ends with a report
and exit status 3.

**There is no migration period**, as in v0.41.0. The old forms are compile
errors, each with a message that says what to write, and the formatter rewrites
the mechanical part. See the steps below.

### Updating a program

1. **Run the formatter once**, over every source file of the program and its
   tests:

   ```sh
   whisker fmt -w *.wsk
   meow fmt -w *.nyan
   ```

   It rewrites:

   - `| ParseError` (any kind after the bar) to `| error` (meow: `| furball`);
     the kind is no longer part of the type;
   - a statement that fails the function, `fail(V)` (meow: `hiss(V)`), to
     `return err(V)` (meow: `bring hiss(V)`), in a function or lambda;
   - a call of a function the same file declares `| error` (meow: `| furball`),
     made where a failure used to pass on by itself, to `f(x)?`.

   It leaves as written what it cannot move without risking a change of
   meaning, and the compiler's message says what to write: a `fail` in a handler
   block or at the top level, a call of a function declared in another file, and
   everything in step 2.

2. **Follow the compiler's messages.** `whisker run` and `meow run` (or
   `whisker build`, `meow build`) stop at what is left, each message naming what
   to write:

   - `try(fn)` / `gag(fn)` and `is_error(v)` / `is_furball(v)` are gone. Call the
     function that can fail and handle it where it is called, with
     `x catch fallback` or `x catch err { ... }` (meow: `x ~> fallback`,
     `x ~> err { ... }`). A failure can be kept in a variable first, and handled
     where it is used: `r := divide(1, 0)`, then `r catch err { ... }`.
   - A call that may fail, used as a number, a condition or an argument, or left
     as a statement, no longer compiles until it is handled with `?` or `catch`.
     The builtins that exist to look at whatever there is still take a result
     as it is, so `nya(parse(s))` prints the failure and needs no `?`: `nya`,
     `hiss`, `seed`, `scram`, `judge`, `expect`, `refuse` and `betray`.
   - `catch` / `~>` on something that cannot fail is an error that says to
     remove it. This includes a division by zero and an index out of range: they
     are not errors any more (next step).
   - A `fail` / `hiss` as a statement is an error, since it no longer fails
     anything by itself. Write `return err(...)` / `bring hiss(...)`.

3. **Check what the compiler cannot see.**
   - A program that relied on `catch` / `~>` or `try` / `gag` to take a division
     by zero, an index out of range, recursion that is too deep or a builtin
     used wrongly now ends there with exit status 3. Check the input where it
     comes in and make an error with `err` / `hiss`, as for a broken contract.
   - A program that relied on a failure passing on by itself, through a function
     with no declared result type, a lambda or the top level, now holds the
     failure as a value, and an operation on it is a defect. Add `?` where it
     should pass on, or handle it.
   - A failed `assert` / `assert_eq` / `assert_not` (meow: `judge`, `expect`,
     `refuse`) fails the test it is in, or ends a program with status 1, and
     nothing catches it.

4. **Compile and test.** `whisker run`, `whisker lint` and `whisker test` (meow:
   `meow run`, `meow lint`, `meow test`) name anything that is left.

The steps were tried on a v0.41.0 program that used `fail`, `try`, `is_error`,
`| ParseError` and a caught division by zero: the formatter made the first
three rewrites, the compiler named `try` / `is_error` and the division, and the
migrated program printed what the old one did except where the old one caught a
division by zero.

### Breaking changes

- **A failure is a value.** A call of a function declared `| error` (meow:
  `| furball`), `error` alone included, has a result type that has to be handled
  with `?` or `catch`. `x?` passes the failure on and is a compile error where
  the enclosing function cannot return one; at the top of a program, or in a
  `test_` / `example_` function, a failure that `?` meets ends the program with
  exit status 1 (the test fails).
- **`err(...)`** (meow: `hiss(...)`) makes an error and gives it back; it no
  longer fails the function. `return err(...)` is how a function fails. A type
  with a method `message() string` (meow: `mew()`) can be returned directly
  without `err`.
- **`fail`, `try`, `is_error`** (meow: `hiss` as a statement, `gag`,
  `is_furball`) are removed, and `fail` is renamed `err`.
- **The right of `|` is `error`** (meow: `furball`) and nothing else:
  `int | ParseError` is a compile error. The kind of a failure is for `match`
  (meow: `peek`) to tell.
- **Defects.** A division by zero, an index out of range, recursion that is too
  deep, a read of a name that is not bound yet, a builtin or a library call made
  wrongly (the wrong kind of argument, the wrong number, an unknown option), an
  `exit(256)` / `scram(256)`, and a failure used as a condition, an operand, an
  index, a builtin's argument or a function to call, are defects. `catch` /
  `~>` do not take them; the program ends with exit status 3 and a report.
- **Results from outside.** `int(text)`, `float(text)` and the sized
  conversions of text (meow: `to_int`, `to_float`), `file.snoop` and
  `file.stalk`, every call of `http`, and a Go function that returns an `error`
  are results to handle. A conversion of something known to be a number cannot
  fail and is not a result. `float` of text reads a plain decimal number only:
  `"NaN"`, `"Inf"` and `"0x1p3"` are failures.
- **Assertions.** A failed `assert` and the rest end the test, or the program
  with status 1; they are not errors a program handles.
- **`env`, `clock` and `random`** (meow): a call made wrongly is a defect,
  like every other library call.
- **`?` and a handler.** `(x catch err { ... })?` needs its parentheses, and a
  `?` is refused where its operand may not run (the right of `&&` / `||`, the
  fallback of a `catch`, an arm of a `match`, a loop's condition).

### Known gaps

These are not bugs of the new model, but places where it is not yet as strict
as it could be:

- The checker does not count the arguments of calls into `file`, `http` or a Go
  package, so `file.snoop()` is caught when the Go program is built rather than
  by the checker.
- `json.unravel` is not typed as a result, so text from outside that is not
  JSON is a failure the checker does not ask the program to handle.
- A conversion of a value of unknown type (`Any`) yields an unknown type, so a
  failure can reach a typed variable that way.
- `peek` on a failure takes the `_` arm instead of being refused.
- The depth at which recursion is a defect is not the same in the playground
  (250,000 calls) as in a compiled program.

---

## v0.41.0: errors and defects, `catch`, result types, and `:=` in Whisker — #236

This release gives meow and Whisker one error model. An *error* is something
the outside world does to a program (a missing file, text that is not a
number), and a correct program meets errors, so an error is a value with a type
and a structure, and a function that can fail says so in its signature. A
*defect* is a mistake in the program itself, such as a broken contract, and
nothing handles it: the program stops with a report that says whose mistake it
was. Whisker's bindings are written `:=`, and its output tests are `example_*`.

**There is no migration period.** The releases come out several times a day, so
"one release of warning" would mean nothing, and the language is still before
1.0. The old forms are compile errors from this version on, each with a message
that says what to write, and the formatter rewrites most of them. Update a
program in the steps below.

### Updating a program

1. **Run the formatter once**, over every source file of the program and its
   tests:

   ```sh
   whisker fmt -w *.wsk
   meow fmt -w *.nyan
   ```

   It rewrites:

   - `recover(x, 0)` and `x |> recover(0)` to `x catch 0`, and
     `recover(x, fn(err error) { ... })` to `x catch err { ... }` (Whisker);
   - `x ~> paw(err) { ... }` to `x ~> err { ... }` (meow);
   - `let x = 1`, `let x int = 1` and a bare `x = 1` that binds a new name to
     `x := 1` and `x int := 1`, and `_ = expr` to `_ := expr` (Whisker).

   It leaves as written what it cannot move without a risk of changing its
   meaning, and the compiler's message says what to write: a `recover` call
   spread over lines or holding a comment, a `recover` whose fallback is a bare
   name or a member that may be a function (a function declared in the file, a
   parameter or binding of a function, a method value, a name the file does not
   bind to a literal; convert it by hand to `x catch err { handler(err) }`), a
   handler written in the header of
   an `if`, `for` or `match`, and a bare `x = 1` for a name that is already
   bound (turning it into `:=` would hide the name rather than refuse the
   program).

2. **Check what the formatter does not decide.**
   - `recover(x, handler)` where `handler` may hold a function: the formatter
     leaves it as written (step 1), and the compiler reports it as a leftover
     `recover` and says to write `x catch err { handler(err) }`. Convert it by
     hand to that form; writing `x catch handler` would return the function
     instead of calling it.
   - meow's `x ~> handler` was already spelled that way, so nothing reports it
     as old syntax, and it now means something different: a function after `~>`
     (Whisker: `catch`) is a value and is no longer called, so the expression
     yields `handler` itself. Check each one by hand and write
     `x ~> err { handler(err) }` where the function was meant to be called.
     `whisker lint` and `meow lint` help (`catch-function`) but do not see
     everything: they know a name holds a function only when the same file
     declares it as one (a function, a binding of a lambda, a name written with
     a function type). A name bound to another name (`h := report`, then
     `x catch h`; meow: `nyan h = report`, then `x ~> h`), or a function that
     comes from another file, is not reported.
   - A Whisker test function named `catwalk_*` is an error: `whisker test`
     stops and says to rename it. Rename each one, for example with
     `sed -i 's/catwalk_/example_/g' *_test.wsk`. meow keeps `catwalk_*`.
   - A function with a declared result type that calls `fail` / `hiss`, or
     calls a function that can fail without handling it, no longer compiles
     until it says `| error` (meow: `| furball`). The message names the
     signature to write. Add it, or handle the call with `catch` / `~>`.
   - Code that caught a broken contract with `catch`, `~>`, `try` or `gag` now
     ends at it with exit status 3. Fix the call that broke the contract, or,
     if the condition depends on outside input, check it with `fail` / `hiss`
     where it comes in. `whisker lint` and `meow lint` flag such a handler
     (`catch-contract`) only when the function's contract is in the same file:
     a test file that catches `clamp` declared in `app.wsk` gets no warning, so
     look for those by hand. A test of a contract uses `assert_violates` (meow:
     `betray`).

3. **Compile and test.** `whisker run`, `whisker lint` and `whisker test` (meow:
   `meow run`, `meow lint`, `meow test`) name anything that is left.

### Errors and defects

- Errors travel until something handles them, with `catch` / `~>` or `try` /
  `gag`; a defect is not handled by any of them.
- A program's exit status says how it ended: 0 for the end or `exit(0)`
  (meow: `scram(0)`), 1 for an error nothing handled, a failed build or a failed
  test, **3** for a broken contract. 2 is never used, because the Go runtime
  ends a program with 2 for a panic of its own.
- Division by zero, an index out of range, recursion that is too deep and a
  failed `assert` / `judge` are still errors, and `catch` / `~>` still take
  them.

### `catch` and the `~>` handler form; `recover` is retired — #238

Whisker has a `catch` operator, and meow's `~>` has a handler form, the same
construct under two spellings. Each has two forms:

```whisker
a := parse(s) catch 0                       // a default value
b := parse(s) catch err { handle(err) }     // a handler: err is the error
c := read(path) |> parse() catch 0          // catch takes the whole pipe
```

```meow
nyan a = parse(s) ~> 0
nyan b = parse(s) ~> err { handle(err) }
```

`catch` has the lowest precedence of any operator and is a contextual keyword,
so `catch := 1` is still a binding. In the header of an `if`, `for` or `match`,
`x catch name {` is read as a default value and the brace starts the body, as
Go reads a composite literal there; put the handler form in parentheses to use
it in a header. meow writes every header's subject in parentheses, so it has no
such case. `return`, `break` and `continue` are compile errors inside a handler
block for now.

- `recover` is gone from Whisker. `recover(x, y)` and `x |> recover(y)` are
  compile errors that name `catch`.
- meow's `x ~> paw(err) { ... }` is a compile error that points at
  `x ~> err { ... }`.
- A function after `~>` or `catch` is a value and is no longer called: the
  fallback of `x ~> handler` is the function `handler` itself. A handler is
  written `x ~> err { handler(err) }`. This is the one change that is not a
  compile error, since the program still means something; the linters flag a
  name that the same file declares as a function in that place (the
  `catch-function` rule). A name bound to another name, or a function from
  another file, is not flagged.

### Result types: `int | error` says a function can fail — #239

A function that can fail says so in its result type. In Whisker it is
`int | error`, in meow `int | furball`; the two mean the same:

```whisker
fn divide(a Int, b Int) Int | Error {
  if b == 0 { fail("division by zero") }
  return a / b
}

fn parse(s String) Int | ParseError { ... }

fn validate(x Int) Error {           // returns no value, and may fail
  if x < 0 { fail("negative") }
}
```

```meow
meow divide(a int, b int) int | furball {
  sniff (b == 0) { hiss("division by zero") }
  bring a / b
}
```

- The right of `|` holds exactly one error type: `error` (meow: `furball`) for a
  failure of any kind, or a type of your own such as a sum type, a struct or a
  new type for that kind alone. `int | string` and `int | ParseError |
  IOError` are compile errors.
- A function that declares a result type and calls `fail` (meow: `hiss`), or
  calls a function that can fail without handling the call with `catch`, `~>`,
  `try` or `gag`, must itself be declared `| error`. It is a compile error
  otherwise, and the message says what to write. A failure the function does not
  handle flows to its caller, so a function declared `| error` needs no `catch`
  to call another. **This is the one change that can make an existing program
  stop compiling**: add `| error` (meow: `| furball`) to each such signature, or
  handle the call.
- Not checked, as before: a function with no result type, a lambda and the top
  level, which still fail at run time. A failure an operation causes (division
  by zero, an index out of range) is not counted either; it flows as it always
  did.
- `| ParseError` is strict. Only a `ParseError` may be passed to `fail` there,
  and calling a function that can fail with another kind (or with plain
  `error`) has to be handled, converting it:
  `lookup(s) catch err { fail(NotFound) }`. In the handler of a call to a `|
  ParseError` function, `err` is known to carry a `ParseError`. A `match` on it
  still needs a `_` arm, since a runtime fault can arrive there too.
- `error` alone as the result is a function that returns no value on success and
  may fail. Only `error` is special: `fn make() ParseError` returns a value.
- A function declared `| error` or `error` that returns an error value (the
  `err` from a handler, or what `try` returned) fails with that error, as in Go.
  It can no longer return an error as an ordinary value.
- `pure fn` (meow: `trill`) still cannot call `fail`, and `pure fn f() int |
  error` is a compile error that says so. `verify` and the Lean export are
  unchanged.
- A result type is also a function type's: `f fn(string) int | error := parse`.
  `whisker fmt` and `meow fmt` write `int | error`.
- A function that can fail is accepted only where a function type or an
  interface method says it may: a `fn(string) int` parameter no longer takes
  `parse`, so a failure cannot slip past the check. **Existing code can stop
  compiling**: declare that parameter, field or method `| error` (meow:
  `| furball`). A function that cannot fail, one with no result type and a
  lambda are still accepted anywhere.
- `s |> parse` is checked like `s |> parse()`, and a call of a function that
  returns `error` alone is a statement: binding it or passing it on is a compile
  error (`validate returns no value`).

### Structured errors: `fail` and `hiss` carry a value — #237

`fail(V)` (meow: `hiss(V)`) with exactly one argument whose value is of a type
the program defined, a variant of a sum type, a struct or a new type, raises an
error that carries `V`. A handler takes it apart with `match` (meow: `peek`) and
constructor patterns, kind by kind:

```whisker
type ParseError struct {
  Empty
  BadDigit(ch String)
}

fn parse(s String) Int | Error {
  if s == "" { fail(Empty) }
  if s == "x" { fail(BadDigit(s)) }
  return len(s)
}

print(parse("x") catch err {
  match err { BadDigit(c) => 1, Empty => 2, _ => 3 }   // 1
})
```

```meow
nya(parse("x") ~> err { peek(err) { BadDigit(c) => 1, Empty => 2, _ => 3 } })
```

- Any other call, two or more arguments or only strings and numbers, is the
  message form it always was, and a message-only error falls to the `_` arm, as
  does every error the runtime raises (`Division by zero` and the like).
- An error that carries a value prints as that value written out with its type's
  name and fields, a string in quotes: `error: BadDigit("x")` in Whisker,
  `Hiss! BadDigit("x")` in meow; a struct reads `P{line: 3, col: 7}` and a new
  type `Code(404)`. Unhandled, it ends the program with
  exit status 1, after `file:line:column:` as before.
- `is_error` and `is_furball` are true for it, `try` and `gag` are unchanged,
  and what they return can be passed straight to `match`. `fail(err)` on a
  caught structured error raises it again with its value.
- In a `catch` or `~>` handler, `err` is now known to be an error, so its arms
  may name constructors of different types, and a `match` on it that names
  constructors needs a `_` arm. The same holds for a parameter of type `error`
  (meow: `furball`).
- The handler's parameter is now typed as an error, so `"x: " + err`, or passing
  `err` to a `string` parameter, is a compile error where it used to fail at run
  time. Convert it first with `string(err)` (meow: `to_string(err)`).
- `match` on an error value reads the value the error carries. `err == Empty`
  does not compare that value: it is not `false` but an error (a compile error
  where the types are known, `Cannot compare furball and ParseError`), so write
  `match err { Empty => ... }`, which does match.

### A broken contract is a defect, not an error — #240

A function that breaks its contract no longer answers with an error. `beg` /
`vow` in meow, `requires` / `ensures` in Whisker state what is true of a
correct program, so a clause that does not hold is a mistake in the program,
and nothing handles it: a program that caught a violation with `~>`, `catch`,
`gag` or `try` now stops at it.

- `~>`, `catch`, `gag` and `try` do not catch a broken contract, and
  `is_furball` / `is_error` never see one. The program writes a report to
  standard error and ends with exit status **3**.
- The report names where the fault is. A `requires` (meow: `beg`) is the
  caller's, so its position is the call that broke it (for a call of a named
  function and for a pipe into one; a call through a function value, a method
  call or a partial application reports the statement it is in); an `ensures` (meow:
  `vow`) is the function's own, so its position is the function:

  ```text
  main.wsk:20:7: contract violated: clamp requires lo <= hi
    lo = 5
    hi = 2
  ```

  ```text
  main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~
    lo = 5
    hi = 2
  ```

  Its five fields are `kind`, `function`, `clause`, `values` and `position`.
  `values` lists `result` (meow: `prey`) for an `ensures` / `vow` and the
  parameters the clause names, not every argument the function was called
  with; a global the clause reads is not listed. A value is shown on one line,
  strings quoted and control characters written out (`\n`, `\x1b`), cut to 80
  characters with a cut string closed before the `…`, and kept whole in
  `values`. Meow writes the clause in its own words (`beg`, `vow`, `prey`), so
  the old `Hiss! abs: ensures result >= 0 was violated` is gone from meow too.
  `Yowl!` is the cry of a defect, where `Hiss!` is the cry of an error.
- `assert_violates(fn() { ... })` (meow: `betray(paw() { ... })`) is how a test
  looks at a violation. It passes when the call breaks a contract and returns
  the report, so `v.kind`, `v.clause` and the rest can be checked; it fails when
  the call runs to the end or fails with an ordinary error. A failed
  `assert_violates` / `betray` is an ordinary assertion failure, like a failed
  `assert` / `judge`, so a `catch` / `~>` / `try` / `gag` around it would hide
  it: leave it unwrapped.
- A test that ends at a broken contract fails and the run goes on to the next
  test, with exit status 1 as for any failed test. The contracts `meow test`
  tries on generated inputs, `-fuzz` and `-mutate` still see violations.
- `meow lint` and `whisker lint` flag a `~>` / `catch` / `gag` / `try` around a
  call to a function that has a contract (`catch-contract`), since its handler
  can never see a violation. The rule sees a contract only in the same file as
  the call. A handler with more to catch, around a function
  that is also declared to fail or around another call that may fail, is left
  alone.
- What depends on input from outside is not a contract. Check it where it comes
  in with `fail` (meow: `hiss`), and guard what is inside with the contract:

  ```whisker
  fn clampInput(x Int, lo Int, hi Int) Int | Error {
    if lo > hi { fail("lo is above hi") }
    return clamp(x, lo, hi)
  }
  ```

### Whisker: bindings are written `:=` — #242

A Whisker binding is now `x := 1`, and `x int := 1` with a type, the order a
parameter `x int` has. `let` is gone, and so is a bare `x = 1` as a binding.
`=` is left free for a future assignment. meow is unchanged: it keeps
`nyan x = 1`, and has no `:=`.

```whisker
count := 0
size uint8 := 255
f fn(Int) Int := fn(x) { x * 2 }

fn shadow() Int {
  count := 5   // a new binding; the outer count is still 0
  return count
}
```

`let x = 1`, `let x int = 1` and a `x = 1` that binds a new name are compile
errors that say to write `:=`. `x = 1` for a name that is already bound is still
refused, and its message now says to use `x := ...` for a new binding. `let`
stays a reserved word, so `let := 1` and `fn let()` are errors too. `_ = expr`
is no longer accepted either, since it is a bare `x = 1`. To run an expression
and drop its value, write `_ := expr`.

**What's new:**

- `whisker lint` has a rule, on by default, that reports a `:=` hiding a name
  from an outer block of the same function (`shadows-outer`). A name from the
  top level is not reported.
- `:=` is a token of its own (`DEFINE`), and `Dialect.ShortBinding` says which
  dialects bind with it.

### Whisker: `catwalk_` becomes `example_` — #243

In Whisker, the test function that compares what it prints with the `// Output:`
comment at the end of its body is now named `example_*`, after Go's `Example`
functions. meow keeps `catwalk_*`.

```whisker
fn exampleGreeting() {
  print("Hello, Tama!")
  // Output:
  // Hello, Tama!
}
```

A Whisker test file that still has a `catwalk_*` function is an error:
`whisker test` stops and says to rename it (`catwalk_greeting` to
`example_greeting`), so the function is never left unrun. Nothing else about
the function changes. An `example_*` function with no `// Output:` block is
treated as a `catwalk_*` one was. In meow, `example_*` is an ordinary function,
not an output test.

**What's new:**

- The test-function prefixes (`test_`, `prop_`, `fuzz_`, and the output-comparing
  one) are now entries in the dialect table (`pkg/dialect`) instead of strings
  in codegen, the compiler and the CLI.

### Both backends

The compiled program and the playground's interpreter give the same results for
everything above.

---

## WASM Playground & AST Interpreter

Browser-based Playground for writing and running `.nyan` code without installing Go.

```meow
nya("Hello from the Playground!")

meow fib(n int) int {
    sniff (n <= 1) { bring n }
    bring fib(n - 1) + fib(n - 2)
}
nya(fib(10))
```

**What's new:**

- **AST Interpreter** (`pkg/interpreter/`) — tree-walking interpreter that executes the AST directly
  - Reuses existing Lexer, Parser, Checker, and `runtime/meowrt` packages
  - `Environment` scope chain for variable bindings
  - `returnSignal` panic/recover for `bring` (return) handling
  - Output captured to `io.Writer` (not stdout)
  - Step limit for infinite loop protection (default 10M steps)
  - `RunSafe()` converts panics to errors
- **WASM entry point** (`cmd/playground/main_wasm.go`) — exports `runMeow(source)` to JavaScript
- **Frontend** (`playground/`) — editor, Run button (Ctrl+Enter), output panel, example selector
- **`ClearMethods()`** added to `runtime/meowrt/tricks.go` for method registry cleanup between runs
- 8 built-in example programs: Hello World, Fibonacci, FizzBuzz, List Ops, Kitty & Groom, Pattern Matching, Error Handling, Collar

**Supported features:** All core language features including variables, functions, recursion, lambdas, closures, lists, maps, pipes (`|=|`), catch (`~>`), pattern matching (`peek`), kitty, collar, groom, and all builtins.

**Limitation:** `nab` (stdlib imports like `file`, `http`) is not available in the Playground.

---

## Kitty (Struct) Types — PR #26

User-defined composite types with typed fields.

```meow
kitty Cat {
  name: string
  age: int
}

nyan nyantyu = Cat("Nyantyu", 3)
nya(nyantyu.name)   # => Nyantyu
```

**What's new:**
- `kitty` keyword for struct definitions
- Field definitions with `name: type` syntax
- Constructor functions (call type name with positional args)
- Field access with `.` notation
- Structural equality for kitty instances
- `KittyStmt` and `KittyField` AST nodes
- Runtime `Kitty` value type with `GetField` method

---

## Go-style Grouped Parameter Types — PR #25

Parameters can share type annotations using Go-style grouping:

```meow
meow add(a, b int) int {
  bring a + b
}
# a and b are both int
```

**What's new:**
- Right-to-left type propagation in parameter lists
- `(a, b int, c, d string)` groups `a,b` as `int` and `c,d` as `string`

---

## Immutable Variables and Range-based Purr — PR #23

Variables are now immutable by default. The `purr` loop gains range-based forms.

```meow
purr i (10) { nya(i) }       # count: 0 to 9
purr i (1..20) { nya(i) }    # range: 1 to 20 (inclusive)
```

**What's new:**
- `purr i (n)` — count form (0 to n-1)
- `purr i (a..b)` — range form (a to b inclusive)
- `RangeStmt` AST node with `Start`, `End`, `Inclusive` fields
- Loop variable automatically bound in each iteration

---

## Formatter and Linter — PR #21, #22

New CLI subcommands for code quality.

```bash
meow fmt my_file.nyan    # Auto-format
meow lint my_file.nyan   # Check style
```

**What's new:**
- `meow fmt` — auto-formats `.nyan` files (indentation, spacing, alignment)
- `meow lint` — checks for style issues
  - `snake-case` rule: identifiers must use snake_case
- Recursive file discovery with `./...` pattern

---

## Static Type System (Gradual Typing) — PR #20

Optional type annotations for compile-time checking and faster code generation.

```meow
meow add(a int, b int) int {
  bring a + b
}
nyan x int = 42
```

**What's new:**
- Type keywords: `int`, `float`, `string`, `bool`, `furball`, `litter`
- Variable type annotations: `nyan x int = 42`
- Function parameter types: `meow f(a int, b int)`
- Return type annotations: `meow f(a int) int`
- Type checker (`pkg/checker/`) with two-pass analysis
- Typed code generation — fully typed functions emit native Go types (`int64`, `float64`, etc.)
- Gradual typing — typed and untyped code coexist

---

## Mutation Testing — PR #18, #19

Automated mutation testing to verify test suite strength.

```bash
meow test -mutate my_test.nyan
```

**What's new:**
- `meow test -mutate` — mutation testing mode
- Auto-discovery of test files
- Schemata-based mutation (arithmetic, comparison, boolean operators)
- Kill/survive report
- Unified snake_case naming convention

---

## Statement Coverage — PR #17

Statement-level coverage tracking for `.nyan` programs.

```bash
meow test -cover my_test.nyan
```

**What's new:**
- `meow test -cover` — coverage instrumentation
- Coverage report output
- Coverage profile export (`MEOW_COVERPROFILE`)

---

## Catwalk Output Tests — PR #16

Output verification tests inspired by Go's `Example` tests.

```meow
meow catwalk_hello() {
  nya("Hello!")
}
# Output:
# Hello!
```

**What's new:**
- `catwalk_` prefix for output verification functions
- `# Output:` comment blocks to specify expected output
- `Catwalk()` runtime function — captures stdout and compares
- Recursive test file discovery with `./...` pattern

---

## Comprehensive Test Suite — PR #15

Added extensive sample tests covering all language features.

**What's new:**
- Test samples for arithmetic, strings, lists, conditionals, loops, lambdas, pipes, pattern matching, error handling
- Tests moved to `testdata/` for CI

---

## Help Subcommand — PR #13, #14

```bash
meow help
meow help run
meow help build
```

**What's new:**
- `meow help [command]` — shows help text for each CLI command
- Updated CLI usage documentation

---

## Testing Framework — PR #12

Full-featured testing framework with fuzz support.

```meow
nab "testing"

meow test_basic() {
  expect(1 + 1, 2, "addition")
  judge(yarn)
  refuse(hairball)
}
```

**What's new:**
- `testing` standard library package
- `judge(condition)` — assert truthy
- `expect(actual, expected)` — assert equal
- `refuse(condition)` — assert falsy
- `run(name, fn)` — execute named test
- `report()` — print summary, exit on failure
- `test_` prefix for auto-discovered test functions
- `meow test` CLI subcommand
- Fuzz testing with `seed()` and random inputs

---

## Standard Library: HTTP Client — PR #11

```meow
nab "http"
http.pounce("https://example.com") |=| nya
```

**What's new:**
- `http` package (`nab "http"`)
- `pounce(url)` — HTTP GET
- `toss(url, body)` — HTTP POST
- `knead(url, body)` — HTTP PUT
- `swat(url)` — HTTP DELETE
- `prowl(url)` — HTTP OPTIONS
- Options map for headers and max body size
- Auto-JSON serialization for Map bodies
- 10-second timeout, 1 MiB body limit

---

## Standard Library: File I/O — PR #10

```meow
nab "file"
nyan content = file.snoop("data.txt")
nyan lines = file.stalk("data.txt")
```

**What's new:**
- `file` package (`nab "file"`)
- `snoop(path)` — read entire file as string
- `stalk(path)` — read file line by line, return list
- `nab` statement for importing standard library packages
- Member access syntax: `package.function()`

---

## Pipe Operator and Error Recovery — PR #3

```meow
[1, 2, 3] |=| lick(paw(x) { x * 2 }) |=| nya
nyan safe = divide(10, 0) ~> 0
```

**What's new:**
- `|=|` pipe operator — chains operations left-to-right
- `~>` error recovery operator — catch with fallback value or handler
- `gag(fn)` — explicit error catching
- `is_furball(v)` — check for error values
- `Furball` error value type
- `GagOr` function for catch-with-fallback

---

## CLI: GoReleaser and Homebrew — PR #4, #5

```bash
brew install 135yshr/homebrew-tap/meow
```

**What's new:**
- GoReleaser configuration for automated binary releases
- Homebrew tap for macOS installation
- `meow version` subcommand with ldflags injection
- Semantic release integration
- GitHub Actions CI workflow

---

## Initial Release — PR #1

The first release of the Meow programming language.

**Core features:**
- Cat-themed syntax with 19 keywords
- `.nyan` file extension
- Transpiles to Go source code
- Compiles to native binaries via `go build`
- Dynamic typing with boxed `meow.Value` runtime

**Language features:**
- Variables (`nyan`), functions (`meow`), return (`bring`)
- Conditionals (`sniff`/`scratch`)
- While loops (`purr`)
- Lambdas (`paw`)
- Lists with index access
- Pattern matching (`peek`) with literals, ranges, wildcards
- `lick` (map), `picky` (filter), `curl` (reduce)
- Error handling: `hiss` (raise), `Hiss! ...` error messages
- Comments: `#` line, `-~ ... ~-` block
- `nya` print function
- Built-in type conversions: `to_int`, `to_float`, `to_string`
- `len`, `head`, `tail`, `append` for lists

**Compiler pipeline:**
- Lexer with `iter.Seq[Token]`
- Pratt parser with `iter.Pull`
- AST with expression, statement, and pattern nodes
- Codegen to Go source
- CLI: `meow run`, `meow build`, `meow transpile`

**Infrastructure:**
- GitHub Actions CI
- Go 1.26 requirement
- MIT License
