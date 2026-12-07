# Whisker Language Reference

A quick reference of Whisker's words, operators, types and syntax. The
specification is [spec.md](spec.md); the builtins, the tests and the Go
packages are in [stdlib.md](stdlib.md).

## Reserved Words

These eleven words cannot be used as names.

| Word | Meaning | Example |
|------|---------|---------|
| `let` | Reserved, but binds nothing: write `x := 42` | `x := 42` |
| `fn` | Function or lambda | `fn add(a Int, b Int) Int { a + b }` |
| `if` | Conditional branch | `if x > 0 { ... }` |
| `else` | Else branch | `} else { ... }` |
| `match` | Branch on a value (pattern match) | `match v { 0 => "zero", _ => "other" }` |
| `type` | Declare a type | `type Point struct { x Int, y Int }` |
| `import` | Import a Go package | `import go "net/http"` |

`for`, `break`, `continue` and `return` are reserved too, but only so that the compiler can refuse them: a loop is a compile error that names `map`, `filter`, `fold`, `each` and recursion instead, and `return` (removed) is one that says a function gives the value of its last expression and names `if`/`else`, `match` and `whisker fmt`.

## Contextual Keywords

Ordinary names everywhere except where this table says.

| Word | Meaning there | Example |
|------|---------------|---------|
| `struct` | After `type Name`: a struct or sum type | `type User struct { name String }` |
| `interface` | After `type Name`: retired, an error that says what to write instead | --- |
| `effect` | Before `fn`: a function that has side effects | `effect fn show(x Int) { print(x) }` |
| `go` | After `import`: a Go package | `import go "strings"` |
| `comparable`, `ordered` | After a type parameter's name: its constraint | `fn maxOf[T ordered](a T, b T) T { ... }` |

## Predeclared Names

Bound before the program starts, and bindable again.

| Name | Meaning |
|------|---------|
| `true`, `false` | Booleans |
| `()` | The unit value: no value to give |
| `print`, `map`, `filter`, `fold`, ... | [Built-in functions](stdlib.md) |
| `Int`, `Float`, `String`, `list`, ... | [Types](#types) |
| `Option`, `Result` and their variants `Some`, `None`, `Ok`, `Err` | The [prelude](#prelude) types, declared for every program |

## Types

| Type | Meaning | Example |
|------|---------|---------|
| `Int` | 64-bit signed integer | `x Int := 42` |
| `UInt` | 64-bit unsigned integer, written with a `u` after the digits; never mixed with `Int` or `Float` | `mask UInt := 1024u` |
| `Float` | 64-bit floating point, the only floating-point type | `pi Float := 3.14` |
| `String` | UTF-8 string | `name String := "Hoge"` |
| `Bool` | Boolean | `ok Bool := true` |
| `Unit` | What has no value: the type of `print(...)`, of an `if` with no `else`, and of a function declared `Unit` | `effect fn log(s String) Unit { print(s) }` |
| `list`, `List[T]` | List of values, optionally of one type | `nums List[Int] := [1, 2, 3]` |
| `dict`, `Dict[V]` | Map from string keys to values | `ages Dict[Int] := {"hoge": 3}` |
| `Dynamic` | A value whose type is not known until the program runs, such as what Go gives back for an `any`; takes no type arguments | `fn nameOf(v Dynamic) Dynamic { v["name"] }` |
| `Decoder[T]` | A decoder that reads a `Dynamic` as a `T` (see [Decoders](#decoders)) | `d Decoder[Int] := asInt` |
| `Name[T, ...]` | A generic type with its type arguments | `o Option[Int] := Some(1)` |
| `Option[T]` | A value that may be missing: `Some(value)` or `None`; predeclared | `o Option[Int] := head(xs)` |
| `Result[T, E]` | `Ok(value)` or `Err(error)`; predeclared | `r Result[Int, String] := Ok(1)` |
| `fn(T, ...) R` | Function | `f fn(Int) Int := fn(x) { x * 2 }` |

Annotations are optional on bindings and lambda parameters. A named function's
parameters need a type, and so does its result when it returns a value.
`fn add(a, b Int)` gives both parameters `Int`. A function with a result type
whose body is one expression returns it.

A function that can fail says so in its result type: `Result[T, E]` is a `T` or an `E`, and `Option[T]` is a `T` or `None`. There is no built-in error type: `E` is a `String` for a message, or a type of your own with a variant for each way the call can fail (`Int | Error` and `Error` are compile errors that say so).

```whisker
fn divide(a Int, b Int) Result[Int, String] {
  if b == 0 { Err("division by zero") } else {
    Ok(a / b)
  }
}

fn show(r Result[Int, String]) String {
  match r {
    Ok(v) => toString(v),
    Err(why) => "failed: " + why,
  }
}
```

A failure is handled where it is used: `match` takes it apart, `unwrapOr(r, 0)` takes the value or gives the fallback, and `?` passes it on to the caller. See the [spec](spec.md#result-types).

### Integers

```whisker
x := 9223372036854775807
print(x - 1)            // 9223372036854775806
print(x + 1)            // ends here: Integer overflow, status 3
```

An integer is 64 bits and does not wrap around: a result that does not fit in
an `Int` is a defect, like division by zero, and ends the program with status
3. A literal that does not fit an `Int` is a compile error. There are no
`int8`, `uint8`, `byte`, `rune`, `float32` or the like: writing one says to
write `Int` (or `Float`).

### Unsigned integers

```whisker
h := 1000003u
print(h % 1024u)         // 579
print(0u - 1u)           // ends here: Integer overflow, status 3
```

A `UInt` is 64 bits and unsigned, 0 up to 18446744073709551615, written with the
suffix `u`. It is not an `Int` and is not a `Float`, and the three are never mixed:
`h % 1024` is a compile error, and `h % 1024u` is what to write. `-1u` is a
compile error too, since there is no negative `UInt`; use an `Int`. `+` `-` `*`
`/` `%` and the comparisons work on `UInt`; a result outside the range is a
defect, as an `Int` that overflows is, and division by zero is one as well.
The `u` is written the same in meow.

### Conversions

The core has exactly seven conversions: `parseInt` and `parseFloat` read text
and give an `Option`, `toString` writes any value as text, `toFloat` widens an
`Int` or a `UInt`, `truncate` drops the fraction of a `Float`, and `toUInt` and
`toInt` move between `Int` and `UInt`, giving `None` when the number does not fit
(a negative `Int`; a `UInt` above 9223372036854775807). `int(v)`, `float(v)` and
`string(v)` are compile errors that name the one to write.

```whisker
print(toString(42) + "!")                // 42!
print(unwrapOr(parseInt("42"), 0) + 1)   // 43
print(toFloat(2))                        // 2
print(truncate(3.9))                     // 3
print(toUInt(5), toUInt(-5))             // Some(5) None
print(toInt(7u), toInt(18446744073709551615u))   // Some(7) None
print(unwrapOr(parseInt("cat"), 0))      // 0, text that is not a number is a None
```

## Operators

| Operator | Meaning |
|----------|---------|
| `+` `-` `*` `/` `%` | Arithmetic (`+` also joins strings) |
| `==` `!=` `<` `>` `<=` `>=` | Comparison |
| `&&` `\|\|` `!` | Logic |
| `\|>` | Pipe: `x \|> f(y)` is `f(x, y)` |
| `>>` `<<` | Compose functions: `f >> g` is `fn(x) { g(f(x)) }`, `f << g` is `fn(x) { f(g(x)) }` |
| `{ v \| f: x }` | Record update: a copy of the struct `v` with field `f` replaced: `{ u \| age: 21 }` |
| `..` | Inclusive range in patterns |
| `=>` | Match arm |
| `.` | Member access |
| `?` | Pass a failure on to the caller (postfix): `divide(a, b)?`; or turn it into the error the function gives: `parseInt(s) ? fn() { Bad(s) }` |

Precedence, loosest first: `||`, `&&`, `==` `!=`, `<` `>` `<=` `>=`,
`>>` `<<`, `|>`, `+` `-`, `*` `/` `%`, unary `!` `-`, then calls, indexes, members and `?`.

A record update in a `match` arm is written in parentheses, `=> ({ u | age: 2 })`,
since a `{` after `=>` opens a block.

## Comments

```whisker
// A line comment
/* A block comment,
   which may span lines */
```

## Syntax Examples

### Bindings

```whisker
x := 42
name String := "Hoge"
```

A binding cannot be rebound; `:=` in an inner scope makes a new one. `let` is
reserved, but it no longer binds anything.

### Functions and Lambdas

```whisker
fn greet(name String) String {
  "Hello, " + name + "!"
}
fn square(x Int) Int { x * x } // one expression

double := fn(x) { x * 2 }
add := fn(a Int, b Int) { a + b }
add5 := add(5) // partial application
print(add5(3), double(4)) // 8 8
```

### Conditionals

```whisker
n := 9
if n % 15 == 0 {
  print("FizzBuzz")
} else if n % 3 == 0 {
  print("Fizz")           // printed: 9 is a multiple of 3
} else {
  print(n)
}
```

`if` is also an expression: it is the value of the branch it takes, and a block is worth its last expression. Both branches are needed when a value is wanted; an `if` with no `else` has no value (its type is `Unit`).

```whisker
size := if n > 10 { "big" } else { "small" }

fn classify(n Int) String {
  if n % 15 == 0 { "FizzBuzz" }
  else if n % 3 == 0 { "Fizz" }
  else { toString(n) }
}
```

A function that declares a result type returns the last expression of its body. An early exit is written as `if c { a } else { rest }`, or with `match` or `?`.

```whisker
effect fn shout(name String) String {
  print("shouting at", name)
  upper(name) + "!"
}
```

### Iteration

Whisker has no loops. `each` calls a function on each element of a list, and `range` makes the list of integers from a start up to, but not including, an end:

```whisker
each(range(0, 5), fn(i) { print(i) })     // 0, 1, 2, 3, 4
each(range(1, 6), fn(i) { print(i) })     // 1 to 5
each(["a", "b"], fn(w) { print(w) })      // each element
ws := ["a", "b"]
each(range(0, len(ws)), fn(i) { print(i, ws[i]) })   // index and element
d := {"a": 1}
each(keys(d), fn(k) { print(k, d[k]) })   // key and value
```

Repeating while a condition holds is a function that calls itself:

```whisker
effect fn countdown(n Int) {
  if n > 0 {
    print(n)
    countdown(n - 1)
  }
}

countdown(3)   // 3, 2, 1
```

### Pattern Matching

```whisker
size := fn(n) {
  match n {
    0 => "zero",
    1..9 => "small",
    _ if n < 0 => "negative",
    _ => "large"
  }
}
print(size(5), size(-3), size(42))   // small negative large
```

Every `match` must cover what it is given, or it does not compile: a sum type
needs an arm for every variant, a `Bool` needs `true` and `false`, and anything
else (an `Int`, a `String`, a value of no known type) needs a `_` arm. A list
needs list patterns that take every length between them, such as `[]` and
`[_, .._]`. A guarded arm covers nothing for certain. `whisker lint` reports an arm written
after the arms that already cover everything (`unreachable-arm`).

A tuple is written `(1, "a")` and has the type `(Int, String)`; it is taken apart in a binding, `(q, r) := divmod(17, 5)`, which takes only names, `_` and tuples of them, or by a pattern in `match`: `(Ok(x), Err(e)) => ...`. A `match` of a tuple has to cover every combination of its elements, and the error names the one that is missing, such as `(Err(_), Err(_))`. `partition(results)` splits a list of `Result`s into `(values, errors)`.

A list is taken apart by its length and elements. `[]` is the empty list,
`[a, b]` a list of exactly two, and `[a, ..rest]` a list of at least one whose
other elements `rest` is bound to; `.._` ignores them. The rest goes last, and
elements are any pattern:

```whisker
fn sum(xs List[Int], acc Int) Int {
  match xs {
    [] => acc,
    [x, ..rest] => sum(rest, acc + x)
  }
}
print(sum([1, 2, 3], 0))   // 6
```

An arm's body is an expression, or a block worth its last expression. A `{`
after `=>` opens a block, unless it starts a dict literal (`{}` or
`{ "key": ... }`):

```whisker
v := match found {
  Some(x) => {
    y := x + 1
    y * 2
  },
  None => 0
}
```

A `match` that ends a function is in tail position: a call an arm ends in to
the function itself is a loop, however many turns it takes.

A condition is a `Bool`: there is no truthiness, so `if n { ... }` for an `Int`
is an error, and the same goes for a guard and the operands of `!`, `&&` and
`||`. Write the comparison (`n != 0`).

### Error Handling

A function that can fail returns a `Result[T, E]`: `Ok(v)` when it succeeds and `Err(e)` when it does not. `e` is a `String`, or a type of your own. A function with nothing to give returns an `Option[T]`: `Some(v)` or `None`.

```whisker
fn divide(a Int, b Int) Result[Int, String] {
  if b == 0 {
    Err("division by zero")
  } else {
    Ok(a / b)
  }
}
```

`?` stops at the first failure; a `match` of a tuple, `match (a, b) { ... }`, looks at a fixed number of results; `partition(results)` looks at a list of results and gives `(values, errors)`, so no error is lost.

A call of a function that may fail is a value, and nothing happens until it is handled. `match` takes it apart and has to cover both variants, and `unwrapOr(r, fallback)` takes the value out or gives the fallback:

```whisker
print(unwrapOr(divide(10, 0), 0)) // 0
print(match divide(10, 0) { Ok(n) => toString(n), Err(why) => "no: " + why })
// no: division by zero
```

`x?` passes the failure on: the enclosing function gives it back to its caller, and at the top of a program it ends the program with exit status 1:

```whisker
fn twice(a Int, b Int) Result[Int, String] {
  h := divide(a, b)?
  Ok(h * 2)
}

print(unwrapOr(twice(8, 2), -1)) // 8
print(twice(8, 0)?) // nothing handles it, so the program ends with
// main.wsk:3:7: error: division by zero
```

`x ? f` turns the failure into the error the function gives: `f` is a function literal, a function name or a constructor. For an `Option`, which holds no error, `f` takes no arguments. The forms, by what the enclosing function returns:

| The function returns | Form | A failure gives |
|----------------------|------|-----------------|
| `Result[T, E]` | `r?` | `Err(e)`, as it is |
| `Result[T, E]` | `r ? f` | `Err(f(e))` |
| `Result[T, E]` | `o ? f` for an `Option` | `Err(f())` |
| `Option[T]` | `o?` | `None` |

```whisker
type ParseError struct {
  Empty
  BadDigit(ch String)
}

fn parse(s String) Result[Int, ParseError] {
  n := parseInt(s) ? fn() { BadDigit(s) }
  if s == "" { Err(Empty) } else { Ok(n) }
}

kind := match parse("x") {
  Ok(n) => 0,
  Err(BadDigit(c)) => 1,
  Err(Empty) => 2
}
print(kind) // 1
```

An error of a type of your own is taken apart by kind with `match`, which checks that every kind is handled. Reading text as a number (`parseInt`, `parseFloat`) gives an `Option`, and a Go function that returns an `error` gives a `Result[T, String]` that holds its text.

A mistake in the program itself is not an error: a division by zero, an index out of range, a builtin used wrongly. It is a defect, which nothing takes; the program ends with exit status 3 (see the [spec](spec.md#defects)).

### Lists and the Pipe

```whisker
nums := [1, 2, 3, 4]
total := nums
  |> filter(fn(x) { x % 2 == 0 })
  |> map(fn(x) { x * x })
  |> fold(0, fn(acc, x) { acc + x })
print(total)   // 20
```

### Decoders

A `Decoder[T]` reads a `Dynamic`, such as what `json.unmarshal(text, _)` gives
back, as a `T`. `asInt`, `asFloat`, `asString` and `asBool` are decoders (written
without parentheses); `asList`, `asDict`, `field` and `optionalField` build
decoders for lists, dicts and fields; `decodeMap` to `decodeMap8` combine them,
and `decode` applies one:

```whisker
type User struct { name String, age Int, email Option[String] }

user := decodeMap3(fn(n, a, e) { User(n, a, e) }, field("name", asString), field("age", asInt), optionalField("email", asString))

print(decode(user, {"name": "Tama", "age": 3}))     // Ok(User{name: Tama, age: 3, email: None})
print(decode(user, {"name": "Tama", "age": "x"}))   // Err(at .age: expected Int, found String)
```

`decodeAndThen`, `decodeSucceed`, `decodeFail` and `decodeOneOf` are the other
combinators. See [Decoders](stdlib.md#decoders) for all of them.

### Composition and Record Update

```whisker
incThenDouble := inc >> double      // fn(x) { double(inc(x)) }
doubleThenInc := inc << double      // fn(x) { inc(double(x)) }

u2 := { u | age: 21 }               // a copy of u with age replaced; u is unchanged
u3 := { u | age: u.age + 1, name: "mike" }
```

### Types

```whisker
type Nickname = String            // alias: the same type as string
type UserId Int                   // new type: distinct from int
id := UserId(42)
print(id.value)                   // 42

type Point struct {
  x Int
  y Int
}
p := Point(3, 4)
print(p.x)                        // 3

type Shape struct {               // a sum type: one of the variants
  Circle(radius Float)
  Rect(w Float, h Float)
  Dot
}
```

### Generics

```whisker
fn id[T](x T) T { x }                           // T is inferred at each call
fn maxOf[T ordered](a T, b T) T { if a > b { a } else { b } }
fn same[T comparable](a T, b T) Bool { a == b }

type Option[T] struct {                         // a generic sum type
  Some(value T)
  None
}
type Pair[A, B] struct { first A, second B }
type Pred[T] = fn(T) Bool                       // a generic alias

fn mapOption[A, B](o Option[A], f fn(A) B) Option[B] {
  match o {
    Some(x) => Some(f(x)),
    None => None,
  }
}

print(mapOption(Some(1), fn(x) { x + 1 }))     // Some(2)
```

Type arguments are always inferred (`f[Int](x)` is not syntax). A type parameter
has no operators unless it is `comparable` (`==`, `!=`) or `ordered` (also `<`,
`>`, `<=`, `>=`; `Int` and `Float`). See the [spec](spec.md#generics).

### Prelude

`Option[T]` and `Result[T, E]` are declared for every program, as if it began
with these two types. A program that declares a type of the same name (or a
variant of one of the names `Some` `None` `Ok` `Err`) uses its own: the built-in
ones are held under names a program cannot write, so the two never meet.

```whisker
type Option[T] struct { Some(value T), None }
type Result[T, E] struct { Ok(value T), Err(error E) }

print(head([4, 5]))                       // Some(4)
print(unwrapOr(find([1, 3], fn(x) { x % 2 == 0 }), 0))   // 0
```

`head(list)` and `find(list, fn)` give an `Option`, and `unwrapOr(opt, default)`
takes the value out of one. `Result` is an ordinary sum that `match` takes apart,
and `?` passes an `Err` on. See the [spec](spec.md#prelude).

### No methods or interfaces

There are no methods and no interfaces: everything is a function that takes the
value as its first argument. `x.field` reads a field, and a field that holds a
function is called with a dot. A method declaration or an `interface` is a
compile error that says what to write:

```text
methods are gone: write a function that takes the value as its first argument, e.g. fn area(s Shape) Float, and call it as area(s) or s |> area
interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type fn(T) R)
```

```whisker
type User struct { name String, age Int }

fn show(u User) String { u.name + " (age " + toString(u.age) + ")" }

print(show(User("Hoge", 3)))
print(User("Hoge", 3) |> show)

// A sum type for a closed set of cases.
type Shape struct { Circle(r Float), Rect(w Float, h Float) }
fn area(s Shape) Float { match s { Circle(r) => 3.14 * r * r, Rect(w, h) => w * h } }

// The function itself, when the behaviour is the caller's to choose.
fn describe(label fn(User) String, u User) String { label(u) }
print(describe(show, User("Hoge", 3)))
```

### Imports

```whisker
import go "strings"               // a Go package
import go "net/http"              // reached as http
import go yml "gopkg.in/yaml.v3"  // renamed
```

The compiler reads the types of the Go packages a program imports, and checks a
call against them: how many arguments, of which types, and what comes back has the
type Go gives it. A Go `uint`, `uint64` or `uintptr` is a `UInt` (a parameter takes a `UInt` and nothing else:
`strconv.formatUint(5u, 10)`). A field of a Go struct is read with a dot,
`parsed.host`; `parsed["host"]` is a compile error, and `whisker fmt` rewrites
it. See [Go packages](spec.md#importing-a-go-package).

In a file with `import go`, `whisker fmt` calls the Go toolchain to read those
types. It does not go out to the network: it fetches no module and downloads no
toolchain, so the types of a module that is not in the Go module cache are not
read, and `parsed["host"]` is then left as written instead of becoming
`parsed.host` (build the program once and the module is in the cache). The
toolchain's own messages are not shown. `whisker fmt -w` writes the result to a
temporary file and renames it over the original, and leaves a file alone when
the formatted text is the same.

### Contracts

A named function may say what it needs (`requires`) and what it
promises (`ensures`) between its signature and its body. Inside an `ensures`,
`result` is the value returned. Every clause is checked each time the function
runs. A clause that does not hold is a *defect*, not an error: nothing
takes it, and the program stops with a report and exit status 3:

```whisker
fn abs(x Int) Int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { -x } else { x }
}
```

```text
main.wsk:20:7: contract violated: clamp requires lo <= hi
  lo = 5
  hi = 2
```

The report names the `kind` (`requires` or `ensures`), the `function`, the
`clause`, the `values` of the names in it, and the `position` of whoever is
answerable: the call for a `requires`, the function for an `ensures`. A
condition that depends on input from outside is not a contract: check it and give an `Err`
where it comes in, and guard what is inside with the contract. A test
looks at a violation with `assertViolates(fn() { ... })`, which passes when the
call breaks a contract and returns the report.

`whisker test` tries the contract of each pure function in the file under test on
generated inputs, and `whisker verify` proves it with z3. `whisker export lean`
writes the pure functions as Lean definitions and each `ensures` as a theorem
with `sorry` for its proof, to be proved there (see the
[specification](spec.md#contracts)).
A function marked `effect` is reported on standard error as
`skipped: f (has side effects)`, along with
any pure function that cannot be written, in the order they appear in the file; none
of them changes the exit status.

### Tests

A file named `foo_test.wsk` is run by `whisker test`, with `foo.wsk` read
alongside it. Functions named `testXxx` are tests; `exampleXxx` functions
compare what they print with the `// Output:` comment at their end.
Functions named `propXxx` are properties: `whisker test` runs each on 100
generated inputs (`-prop-count <n>`; `-seed <n>` fixes the inputs) and shrinks
a failing input. Their parameters need type annotations: `Int`, `Float`,
`Bool`, `String` or `list`.

```whisker
fn testAdd() {
  assertEq(add(1, 2), 3)
}

fn exampleHello() {
  print("Hello!")
  // Output:
  // Hello!
}
```

## Command Line

| Command | Meaning |
|---------|---------|
| `whisker run <file.wsk> [args...]` | Run a program |
| `whisker build <file.wsk> [-o name]` | Build a binary |
| `whisker transpile <file.wsk>` | Show the generated Go |
| `whisker test [files...]` | Run `_test.wsk` files |
| `whisker fmt [-w] <files...>` | Format source |
| `whisker lint [files/patterns...]` | Static analysis |
| `whisker verify [-strict] [-timeout d] [files/patterns...]` | Prove the contracts of pure functions with z3 |
| `whisker guard -since <rev> [files/patterns...]` | Report declarations loosened since a git revision |
| `whisker check [-since <rev>] [-timeout d] [files/patterns...]` | Run `verify -strict`, and `guard` with `-since`: the CI gate |
| `whisker export lean <file> [-o out.lean]` | Write pure functions and their contracts as Lean 4 |
| `whisker version` | Version |
| `whisker <file.wsk>` | Same as `whisker run` |
