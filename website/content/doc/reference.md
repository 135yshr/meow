---
title: "Meow Programming Language Quick Reference"
description: "A compact reference card for the Meow Programming Language — all keywords, operators, and .nyan syntax at a glance."
weight: 3
---

A complete reference of all keywords, operators, and syntax in the Meow Programming Language.

## Keywords

| Meow | Meaning | Example |
|------|---------|---------|
| `nyan` | Variable declaration | `nyan x = 42` |
| `meow` | Function definition (gives its last expression) | `meow add(a int, b int) int { a + b }` |
| `sniff` | Conditional branch (if) | `sniff (x > 0) { ... }` |
| `scratch` | Else branch | `} scratch { ... }` |
| `paw` | Lambda (anonymous function) | `paw(x int) { x * 2 }` |
| `nya` | Print values | `nya("Hello!")` |
| `lick` | Transform each element in a list (map) | `lick(nums, paw(x) { x * 2 })` |
| `picky` | Select elements matching a condition (filter) | `picky(nums, paw(x) { x > 0 })` |
| `curl` | Combine a list into a single value (reduce) | `curl(nums, 0, paw(a, x) { a + x })` |
| `peek` | Branch based on a value (pattern match) | `peek(v) { 0 => "zero", _ => "other" }` |
| `nab` | Import a standard library package, or with `go` a Go package | `nab "clock"`, `nab go "os"` |
| `flaunt` | Export *(reserved)* | --- |
| `yarn` | True (boolean literal) | `nyan ok = yarn` |
| `hairball` | False (boolean literal) | `nyan ng = hairball` |
| `()` | The unit value (represents no value) | `nyan nothing = ()` |
| `kitty` | Struct (composite type) definition, or a sum type of variants | `kitty Cat { name: string }` |
| `breed` | Type alias (transparent) | `breed Nickname = string` |
| `collar` | Newtype (nominal wrapper) | `collar UserId = int` |
| `pose`, `groom` | Retired: interfaces and methods are gone (see [No methods or interfaces](#no-methods-or-interfaces)) | --- |
| `pounce` | Effect marker: the function (or lambda, or function type) has side effects | `pounce meow show(x int) { nya(x) }` |
| `beg` | Precondition of a function (requires) | `beg x > 0` |
| `vow` | Postcondition of a function (ensures) | `vow prey >= 0` |
| `prey` | The returned value, inside a `vow` | `vow prey >= x` |

`bring` was the return statement and has been removed; it is reserved too, and writing it is a compile error that says a function gives the value of its last expression and names `sniff`/`scratch`, `peek` and `meow fmt` instead.

`purr`, `bolt`, `slink` and `trill` are reserved too, but only so that the parser can refuse them: a loop is a syntax error that names the functions to iterate with instead, and `trill` (which marked a pure function) says that functions are pure by default now.

## Type Keywords

Meow supports gradual static typing. Type keywords annotate variables, function
parameters, and return values.

Annotations are **optional on variables**, where the type is inferred from the
initializer, but **required on function signatures**: every parameter of a
`meow` function must have a type, and a function that gives a value must
declare its result type (one with none gives nothing). Omitting a parameter type is a compile error:

```text
Hiss! Parameter "a" of function add must have a type annotation, nya~
```

Grouped parameters satisfy the requirement without repeating the type: in
`meow add(a, b int) int`, `a` takes the type of the next parameter that has one.

Lambdas are the exception — `paw` parameters may be left unannotated, and their
result type is inferred.

| Type | Meaning | Example |
|------|---------|---------|
| `int` | 64-bit signed integer | `nyan x int = 42` |
| `uint` | 64-bit unsigned integer; never mixed with `int` or `float` (see [Unsigned integers](spec.md#unsigned-integer-literals)) | `nyan mask uint = 1024u` |
| `float` | 64-bit floating-point | `nyan pi float = 3.14` |
| `string` | UTF-8 string | `nyan name string = "Nyantyu"` |
| `bool` | Boolean | `nyan ok bool = yarn` |
| `unit` | What has no value: the type of `nya(...)`, of a `sniff` with no `scratch`, and of a function declared `unit` | `pounce meow log(s string) unit { nya(s) }` |
| `mystery` | A value whose type is not known until the program runs, such as what Go gives back for an `any`; takes no type arguments | `meow name_of(v mystery) mystery { v["name"] }` |
| `palate[T]` | A decoder that reads a `mystery` as a `T` (see [Decoders](#decoders-palate)) | `nyan d palate[int] = taste_int` |
| `litter` | List of values | `nyan nums litter = [1, 2, 3]` |
| `basket` | Map from string keys to values | `nyan ages basket = {"nyantyu": 3}` |

### Type Annotation Syntax

Variables:

```meow
nyan x int = 42
nyan name string = "Nyantyu"
```

Function parameters and return type:

```meow
meow add(a int, b int) int {
  a + b
}
```

A function that can fail says so in its return type: `landing[T, E]` is a `T` or an `E`, and `hunt[T]` is a `T` or `missed`. There is no built-in error type: `E` is a `string` for a message, or a `kitty` of your own with a variant for each way the call can fail (`int | furball` and `furball` are compile errors that say so).

```meow
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) { tumbled("division by zero") } scratch {
    landed(a / b)
  }
}

meow show(r landing[int, string]) string {
  peek(r) {
    landed(v) => voice(v),
    tumbled(why) => "failed: " + why
  }
}
```

A failure is handled where it is used: `peek` takes it apart, `settle(r, 0)` takes the value or gives the fallback, and `?` passes it on to the caller. See the [spec](spec.md#result-types).

Function types — `paw(param types) return type`, the way a lambda's head is written:

```meow
meow twice(f paw(int) int, x int) int {
  f(f(x))
}

meow adder(n int) paw(int) int {
  paw(x int) { x + n }
}

nya(twice(adder(3), 1)) # => 7
breed Pred = paw(int) bool
```

Type arguments go in brackets: `litter[int]`, `basket[string]`, `hunt[int]`,
`litter[hunt[int]]`. Written bare, `litter` and `basket` hold values of no known type:

```meow
nyan xs litter[int] = [1, 2, 3]
meow total(xs litter[int]) int {
  curl(xs, 0, paw(acc, x) { acc + x })
}
```

Go-style grouped parameter types — parameters without a type receive the type of the next parameter with a type:

```meow
meow add(a, b int) int {
  a + b
}
# a and b are both int
```

## Operators

### Arithmetic

| Operator | Meaning | Example |
|----------|---------|---------|
| `+` | Addition / string concatenation | `1 + 2`, `"a" + "b"` |
| `-` | Subtraction / unary negation | `5 - 3`, `-x` |
| `*` | Multiplication | `2 * 3` |
| `/` | Division | `10 / 2` |
| `%` | Modulo | `10 % 3` |

Both operands have the same type: `int` with `int`, `uint` with `uint`
(`h % 1024u`, not `h % 1024`), `float` with `float`. `int`, `uint` and `float` are
never mixed; `sheathe`, `unsheathe` and `fluff` move between them.

### Comparison

| Operator | Meaning | Example |
|----------|---------|---------|
| `==` | Equal | `x == 0` |
| `!=` | Not equal | `x != 0` |
| `<` | Less than | `x < 10` |
| `>` | Greater than | `x > 0` |
| `<=` | Less than or equal | `x <= 100` |
| `>=` | Greater than or equal | `x >= 1` |

### Logical

| Operator | Meaning | Example |
|----------|---------|---------|
| `&&` | Logical AND (short-circuit) | `x > 0 && x < 10` |
| `\|\|` | Logical OR (short-circuit) | `x == 0 \|\| x == 1` |
| `!` | Logical NOT | `!ok` |

### Special

| Operator | Meaning | Example |
|----------|---------|---------|
| `\|=\|` | Pipe (chain operations) | `nums \|=\| lick(double)` |
| `>>` `<<` | Compose functions: `f >> g` is `paw(x) { g(f(x)) }`, `f << g` is `paw(x) { f(g(x)) }` | `inc >> double` |
| `{ v \| f: x }` | Record update: a copy of the kitty `v` with field `f` replaced | `{ u \| age: 21 }` |
| `?` | Pass a failure on to the caller (postfix), or `x ? f` to turn it into the error the function gives (see [Try Expression](spec.md#try-expression)) | `divide(a, b)?`, `chew_int(s) ? paw() { Bad(s) }` |
| `.` | Member access | `cat.name`, `clock.now()` |
| `..` | Range (inclusive) | `1..10` |
| `=>` | Match arm separator | `0 => "zero"` |
| `=` | Bind a name (bindings are immutable) | `nyan x = 1` |

### Operator Precedence

From lowest to highest:

| Precedence | Operators | Description |
|-----------|-----------|-------------|
| 1 (lowest) | `\|\|` | Logical OR |
| 2 | `&&` | Logical AND |
| 3 | `==` `!=` | Equality |
| 4 | `<` `>` `<=` `>=` | Comparison |
| 5 | `>>` `<<` | Function composition |
| 6 | `\|=\|` | Pipe |
| 7 | `+` `-` | Addition, subtraction |
| 8 | `*` `/` `%` | Multiplication, division, modulo |
| 9 | `!` `-` (unary) | Unary operators |
| 10 (highest) | `()` `[]` `.` `?` | Call, index, member access, pass a failure on (`x?` and `x ? f` alike) |

## Literals

| Type | Example | Description |
|------|---------|-------------|
| Integer | `42` | Decimal integer, 64-bit signed; an operation that overflows is a defect |
| Unsigned integer | `1024u` | Decimal integer with the suffix `u`, 64-bit unsigned (0 up to 18446744073709551615); an operation that overflows or goes below 0 is a defect. There is no `-1u`: a number that can be negative is an `int` |
| Float | `3.14` | Floating-point number |
| String | `"Hello, world!"` | Double-quoted. Escapes: `\"` `\\` `\n` `\t` `\r` |
| List | `[1, 2, 3]` | Ordered collection |
| Map | `{"key": "value"}` | String-keyed dictionary |

## Delimiters

| Symbol | Meaning | Example |
|--------|---------|---------|
| `(` `)` | Function call / grouping | `add(1, 2)` |
| `{` `}` | Block / map literal | `meow f() { ... }` |
| `[` `]` | List / index access | `[1, 2, 3]`, `nums[0]` |
| `,` | Separator | `add(a, b)` |
| `:` | Type annotation / map key-value | `name: string`, `{"k": v}` |

## Comments

```meow
# Line comment

-~ Block comment
   can span multiple lines ~-
```

## Syntax Examples

### Variable Declaration

```meow
nyan x = 42
nyan greeting = "Hello!"
nyan pi float = 3.14
nyan cats_are_great = yarn
nyan nothing = ()
```

The `nyan` keyword may be omitted, in which case `x = 42` declares `x` just as
`nyan x = 42` does.

**Bindings are immutable.** There is no assignment: a name is bound once, and
`x = ...` against a name already bound in an enclosing scope is a compile error
rather than a reassignment.

```meow
nyan total = 0
total = total + 1   # Hiss! Variable total is already bound and cannot be
                    # reassigned — bindings are immutable, nya~
```

Accumulate with `curl` instead of updating a variable step by step:

```meow
nyan total = curl([1, 2, 3, 4, 5], 0, paw(acc, x) { acc + x })
nya(total)   # => 15
```

An explicit `nyan` inside an inner scope still shadows deliberately, since that
declares a new, separate binding.

### Function Definition

```meow
meow add(a int, b int) int {
  a + b
}

nya(add(1, 2)) # => 3
```

### Pure Functions and Effects (Pounce)

A function is pure by default. Its body may only call other pure functions and
builtins with no side effects, and a call of anything else is a compile error.
A function that has side effects is marked with `pounce`:

```meow
meow add(a int, b int) int {
  a + b
}

pounce meow show(label string, n int) {
  nya(label, n)
}
```

What counts as an effect:

- `nya`, `scram`, `prowl`, `seed`, and the assertions `judge`, `expect`,
  `refuse` and `betray`. Every other builtin is pure; a failure is a value and
  is pure too, so a pure function may be declared to fail.
- Every member of a Go package (`nab go "..."`), and of Meow's own `clock`,
  `random`, `env` and testing packages.
- A call of a function or lambda whose type has the marker.

The top level of a program and the test functions (`test_`, `prop_`, `fuzz_`,
`catwalk_`) are effect contexts: they may call whatever they like. A contract
clause (`beg`, `vow`) is a pure place: it may call any function without effects
and nothing else.

```text
Hiss! function noisy is pure, so it cannot call nya, which has side effects; declare it as pounce meow to let it have side effects, nya~
```

A lambda is not marked; what it does decides. A `paw` that prints has effects,
and the error is raised where it flows into something pure. The marker is part
of a function type (`pounce paw(int) int`): a pure function fits a type that has
the marker, but a function with effects does not fit one that does not.

`lick`, `picky`, `curl` and `knead` take the effect of the function they are
given: with a pure one the call is pure, and with one that has effects the call
has effects too, so it is an error in a pure body and fine in an effect
context. Calling a value of unknown type is not checked.

### Contracts (Beg and Vow)

A named function may say what it needs (`beg`) and what it promises (`vow`) between its signature and its body. Inside a `vow`, `prey` is the value returned.

```meow
meow abs(x int) int
  beg x > -9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { -x } scratch { x }
}
```

Every clause is checked each time the function runs. A clause that does not hold is a *defect*, not an error: nothing catches it, and the program stops with a report and exit status 3. The report names the `kind` (`beg` or `vow`), the `function`, the `clause`, the `values` of the names in it, and the `position` of whoever is answerable: the call for a `beg`, the function for a `vow`.

```text
main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~
  lo = 5
  hi = 2
math.nyan:3:1: Yowl! abs broke its vow: prey >= 0, nya~
  prey = -3
```

`Yowl!` is the cry of a defect where `Hiss!` is the cry of an error. A condition that depends on input from outside is not a contract: check it and give a `tumbled` where it comes in, and guard what is inside with the contract. A test looks at a violation with `betray(paw() { ... })`, which passes when the call breaks a contract and returns the report.

`meow test` also tries each pure function's `vow` in the file under test on generated inputs, and `meow verify` proves it with z3. See the [spec](spec.md#contracts-beg-and-vow).

### Struct (Kitty) Definition

```meow
kitty Cat {
  name: string
  age: int
}

nyan nyantyu = Cat("Nyantyu", 3)
nya(nyantyu)            # => Cat{name: Nyantyu, age: 3}
nya(nyantyu.name)       # => Nyantyu
nya(nyantyu.age)        # => 3
```

Fields are defined with `name: type` syntax. Instances are created by calling the type name as a constructor. Fields are accessed with `.` notation.

### Sum Kitty (Variants)

```meow
kitty Option {
  Some(value)
  None
}

meow safe_div(a int, b int) Option {
  sniff (b == 0) { None } scratch {
    Some(a / b)
  }
}

nya(safe_div(10, 2)) # => Some(5)
nya(safe_div(1, 0)) # => None
```

A kitty that lists variants instead of `name: type` fields is a sum type: a
value is exactly one of the variants. Each variant is its own constructor
(`Some(5)`); one without fields is a value (`None`). The kitty's name
(`Option`) is the type. Take a variant apart with a constructor pattern in
`peek`, which must cover every variant.

### hunt and landing (predeclared)

`hunt[T]` and `landing[T, E]` are declared for every program, as if it began with

```meow
kitty hunt[T] { caught(value: T), missed }
kitty landing[T, E] { landed(value: T), tumbled(error: E) }
```

`head(list)` and `stalk(list, fn)` give a `hunt`, and `settle(option, default)`
takes the value out of one:

```meow
nya(head([4, 5]))                                          # => caught(4)
nya(settle(stalk([1, 3], paw(x) { x % 2 == 0 }), 0))     # => 0
```

A program that declares a type of the same name (`Option`, `Result`), or a variant named `Some`,
`None`, `Ok` or `Err` in a type of its own, uses its own: the built-in `hunt` and `landing` are held under
names a program cannot write, so the two never meet. `landing[T, E]` is an ordinary sum kitty for any `E`:
`landed(v)` and `tumbled(e)` build it, `peek` takes it apart, and `?` passes a `tumbled` on. See the [spec](spec.md#prelude).

### Type Alias (Breed)

```meow
breed Nickname = string
breed Score = int

nyan name Nickname = "Nyantyu"
nya(name + " chan")   # => Nyantyu chan — fully compatible with string
```

`breed` creates a transparent alias. The alias and the original type are interchangeable in all contexts including arithmetic, comparisons, and function calls. `breed` is erased at compile time — no runtime cost.

### Generics

Type parameters go in brackets after the name of a `meow`, a `kitty` or a `breed`.
They are inferred at each call (`f[int](x)` is not syntax) and erased at run time.

```meow
meow id[T](x T) T { x }
meow max_of[T ordered](a T, b T) T { sniff (a > b) { a } scratch { b } }
meow same[T comparable](a T, b T) bool { a == b }

kitty Option[T] {
  Some(value: T)
  None
}
kitty Pair[A, B] { first: A, second: B }
breed Pred[T] = paw(T) bool

meow map_option[A, B](o Option[A], f paw(A) B) Option[B] {
  peek(o) {
    Some(x) => Some(f(x)),
    None => None
  }
}

nya(map_option(Some(1), paw(x) { x + 1 }))   # => Some(2)
```

A type parameter has no operators unless it is `comparable` (`==`, `!=`) or
`ordered` (also `<`, `>`, `<=`, `>=`; `int` and `float`). `comparable` and
`ordered` mean this only after a type parameter's name. See the [spec](spec.md#generics).

### Newtype (Collar)

```meow
collar UserId = int
collar Email = string

nyan id = UserId(42)
nyan email = Email("nyantyu@meow.cat")

nya(id)           # => UserId{value: 42}
nya(id.value)     # => 42
nya(email.value)  # => nyantyu@meow.cat
```

`collar` creates a distinct wrapper type. Values are constructed with `TypeName(value)` and unwrapped with `.value`. Different collar types with the same underlying type are **not** interchangeable:

```meow
collar Celsius = int
collar Fahrenheit = int

nyan c = Celsius(100)
nyan f = Fahrenheit(212)
# c != f — different collar types are never equal
```

### Conditionals

```meow
sniff (x > 0) {
  nya("positive")
} scratch sniff (x == 0) {
  nya("zero")
} scratch {
  nya("negative")
}
```

A condition is a `bool`: there is no truthiness, so `sniff (n)` for an `int` is an error, and the same goes for the guard of a `peek` arm and the operands of `!`, `&&` and `||`. Write the comparison (`n != 0`).

`sniff` is also an expression: it is the value of the branch it takes, and a block is worth its last expression. Both branches are needed when a value is wanted; a `sniff` with no `scratch` has no value (its type is `unit`).

```meow
nyan size = sniff (n > 10) { "big" } scratch { "small" }

meow classify(n int) string {
  sniff (n % 15 == 0) { "FizzBuzz" }
  scratch sniff (n % 3 == 0) { "Fizz" }
  scratch { voice(n) }
}
```

A function that declares a result type returns the last expression of its body. An early exit is written as `sniff (c) { a } scratch { rest }`, or with `peek` or `?`.

```meow
pounce meow shout(name string) string {
  nya("shouting at", name)
  upper(name) + "!"
}
```

### Iteration

There are no loops. A function is called on each element of a list with `prowl`, and `pace` makes the list of integers from a start up to, but not including, an end:

```meow
prowl(pace(0, 10), paw(i) { nya(i) })
# prints 0, 1, 2, ..., 9
```

```meow
prowl(pace(1, 21), paw(i) { nya(i) })
# prints 1, 2, 3, ..., 20
```

Element form: call a function on each element of a list:

```meow
prowl(["a", "b"], paw(w) { nya(w) })   # a, b
```

Index form: `pace` over the length of the list gives the index:

```meow
nyan ws = ["a", "b"]
prowl(pace(0, len(ws)), paw(i) { nya(i) })   # 0, 1
```

Basket form: `scent` gives the keys of a `basket`, sorted, and the value is read by its key:

```meow
nyan m = {"a": 1}
prowl(scent(m), paw(k) { nya(k + voice(m[k])) })   # a1
```

Repeating while a condition holds is a function that calls itself:

```meow
pounce meow countdown(n int) {
  sniff (n > 0) {
    nya(n)
    countdown(n - 1)
  }
}

countdown(3)   # 3, 2, 1
```

### Error Handling

A function that can fail returns a `landing[T, E]`: `landed(v)` when it succeeds and `tumbled(e)` when it does not. `e` is a `string`, or a type of your own. A function with nothing to give returns a `hunt[T]`: `caught(v)` or `missed`.

```meow
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) {
    tumbled("division by zero")
  } scratch {
    landed(a / b)
  }
}
```

`?` stops at the first failure; a `peek` of a tuple, `peek((a, b)) { ... }`, looks at a fixed number of results; `sift(results)` looks at a litter of results and gives `(values, errors)`, so no error is lost.

A call of a function that may fail is a value, and nothing happens until it is handled. `peek` takes it apart and has to cover both variants, and `settle(r, fallback)` takes the value out or gives the fallback:

```meow
nya(settle(divide(10, 0), 0)) # => 0
nya(peek(divide(10, 0)) { landed(n) => voice(n), tumbled(why) => "no: " + why })
# => no: division by zero
```

`?` passes the failure on: the enclosing function gives it back to its caller. At the top of a program, a failure that `?` meets ends the program with exit status 1:

```meow
meow twice(a int, b int) landing[int, string] {
  nyan h = divide(a, b)?
  landed(h * 2)
}

nya(settle(twice(8, 2), 0)) # => 8
nya(twice(8, 0)?) # nothing handles it, so the program ends with
# main.nyan:3:5: Hiss! division by zero
```

`x ? f` turns the failure into the error the function gives: `f` is a lambda, a function name or a constructor. For a `hunt`, which holds no error, `f` takes no arguments. The forms, by what the enclosing function returns:

| The function returns | Form | A failure gives |
|----------------------|------|-----------------|
| `landing[T, E]` | `r?` | `tumbled(e)`, as it is |
| `landing[T, E]` | `r ? f` | `tumbled(f(e))` |
| `landing[T, E]` | `o ? f` for a `hunt` | `tumbled(f())` |
| `hunt[T]` | `o?` | `missed` |

```meow
kitty ParseError {
  Empty
  BadDigit(ch: string)
}

meow parse(s string) landing[int, ParseError] {
  nyan n = chew_int(s) ? paw() { BadDigit(s) }
  sniff (s == "") { tumbled(Empty) } scratch { landed(n) }
}

nyan kind = peek(parse("x")) {
  landed(n) => 0,
  tumbled(BadDigit(c)) => 1,
  tumbled(Empty) => 2
}
nya(kind) # => 1
```

An error of a type of your own is taken apart by kind with `peek`, which checks that every kind is handled. Reading text as a number (`chew_int`, `chew_float`) gives a `hunt`, and a Go function that can fail gives a `landing[T, string]` holding Go's error text (see [Files, HTTP and JSON](spec.md#files-http-and-json)).

A mistake in the program itself is not an error: a division by zero, an integer overflow, an index out of range, a builtin used wrongly. It is a defect, which nothing takes; the program ends with exit status 3 (see the [spec](spec.md#defects)).

### Lambdas

```meow
nyan double = paw(x int) { x * 2 }
nya(double(5))   # => 10
```

A lambda body may also be a block of statements, so control flow is available
inside `paw`. A trailing expression is the result, just as in the
single-expression form:

```meow
nyan classify = paw(n) {
  sniff (n > 10) { "big" } scratch { "small" }
}
nya(classify(50))   # => big

nyan area = paw(w, h) {
  nyan a = w * h
  a + 1
}
nya(area(3, 4))     # => 13
```

### List Operations

```meow
nyan nums = [1, 2, 3, 4, 5]

nya(lick(nums, paw(x) { x * 2 }))           # => [2, 4, 6, 8, 10]
nya(picky(nums, paw(x) { x % 2 == 0 }))     # => [2, 4]
nya(curl(nums, 0, paw(acc, x) { acc + x }))  # => 15
```

### Map Literals

```meow
nyan headers = {
  "Content-Type": "application/json",
  "Authorization": "Bearer token123"
}
```

### Decoders (palate)

A `palate[T]` reads a `mystery`, such as what `json.unmarshal(text, _)` gives
back, as a `T`. `taste_int`, `taste_float`, `taste_string` and `taste_bool` are
decoders (written without parentheses); `taste_litter`, `taste_basket`,
`sniff_out` and `sniff_maybe` build decoders for lists, baskets and fields;
`taste_map` to `taste_map8` combine them, and `taste` applies one:

```meow
kitty User { name: string, age: int, email: hunt[string] }

nyan user = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))

nya(taste(user, {"name": "Tama", "age": 3}))     # => landed(User{name: Tama, age: 3, email: missed})
nya(taste(user, {"name": "Tama", "age": "x"}))   # => tumbled(at .age: expected int, found string)
```

`taste_then`, `taste_serve`, `taste_spit` and `taste_any` are the other
combinators. See [Decoders](stdlib.md#decoders) for all of them.

### Pipe

```meow
nyan double = paw(x) { x * 2 }
nyan doubled = nums |=| lick(double)
```

The pipe operator passes the left value as the first argument of the right expression:

```meow
[1, 2, 3] |=| lick(paw(x) { x * 2 }) |=| nya
# => [2, 4, 6]
```

A chain can be written down the page: a line that begins with `|=|` continues
the expression on the line above rather than starting a statement of its own.

```meow
[1, 2, 3, 4, 5, 6]
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })
  |=| nya
# => [4, 16, 36]
```

The break has to come immediately before the `|=|`. A blank line or a comment
between two stages ends the statement, and the `|=|` after it has nothing on
its left.

### Composition and Record Update

```meow
nyan incThenDouble = inc >> double      # paw(x) { double(inc(x)) }
nyan doubleThenInc = inc << double      # paw(x) { inc(double(x)) }

nyan u2 = { u | age: 21 }               # a copy of u with age replaced; u is unchanged
nyan u3 = { u | age: u.age + 1, name: "mike" }
```

### Pattern Matching

```meow
nyan result = peek(score) {
  0 => "zero",
  1..10 => "low",
  11..100 => "high",
  _ => "off the charts"
}
```

Patterns can be:
- **Literal** — match a specific value (`0`, `"hello"`, `yarn`, `missed`)
- **Range** — match an inclusive range (`1..10`)
- **Wildcard** — match anything (`_`)
- **Constructor** — take a variant, kitty or collar apart (`caught(x)`, `Rect(w, _)`); a lower-case name inside binds the field
- **Tuple** — take a tuple apart, element by element: `(a, b)`, `(landed(x), _)`. Two or more elements, each any pattern
- **List** — take a litter apart by length and elements: `[]`, `[a, b]`, `[a, ..rest]` (at least one element; `rest` is the litter of the others), `[a, .._]` (the rest ignored). The rest goes last; the elements are any patterns

A tuple is written `(1, "a")` and has the type `(int, string)`; it is taken apart in a binding, `nyan (q, r) = divmod(17, 5)`, which takes only names, `_` and tuples of them, or by a pattern in `peek`. A `peek` of a tuple has to cover every combination of its elements, and the error names the one that is missing, such as `(tumbled(_), tumbled(_))`. `sift(list)` splits a litter of `landing`s into `(litter of values, litter of errors)`.

A guard written with `sniff` after a pattern is tested once it matches:

```meow
nyan label = peek(found) {
  caught(n) sniff (n > 10) => "big",
  caught(n) => "small",
  missed => "nothing"
}
```

Every `peek` must cover what it is given, or it does not compile: a sum kitty
needs an arm for every variant, a `bool` needs `yarn` and `hairball`, and anything
else (an `int`, a `string`, a value of no known type) needs a `_` arm. A litter
needs list patterns that take every length between them, such as `[]` and
`[_, .._]`. A guarded arm covers nothing for certain. `meow lint` reports an arm written
after the arms that already cover everything (`unreachable-arm`).

```meow
nyan _ = peek(n) { 0 => "zero", 1 => "one" }   # Hiss! peek does not cover every int; add a _ arm
```

An arm's body is an expression, or a block worth its last expression. A `{`
after `=>` opens a block, unless it starts a basket literal (`{}` or `{ "key": ... }`):

```meow
nyan v = peek(found) {
  caught(x) => {
    nyan y = x + 1
    y * 2
  },
  missed => 0
}
```

A `peek` that ends a function is in tail position: a call an arm ends in to the
function itself is a loop, however many turns it takes.

```meow
meow count(n int, acc int) int {
  peek(n) {
    0 => acc,
    _ => count(n - 1, acc + 1)
  }
}
```

### Import (Nab)

Use `nab` to import a standard library package:

```meow
nab "env"
nab "clock"
nab "random"
nab "testing"
```

After importing, call package functions with `package.function()` syntax:

```meow
nab "clock"
nya(clock.now() > 0)
```

Available packages: `clock`, `env`, `random`, `testing`. See [stdlib.md](stdlib.md) for details. Files, HTTP and JSON are Go's, reached with `nab go` (see [Files, HTTP and JSON](stdlib.md#files-http-and-json)).

With `go`, the string is a Go import path rather than one of Meow's own
packages, and any Go package can be reached without a wrapper written for it:

```meow
nab go "strings"
nab go "net/url" tag u                              # name it yourself
nab go "github.com/Masterminds/semver/v3@v3.3.1"    # pin a version

nya(strings.to_upper("nyan"))
nyan parsed = u.parse("https://example.com/a/b")?
nya(parsed.host)
```

The package is called by the last element of its path, or by `tag` when that
is not a name a program can write. A major-version element is not that name: it
belongs to the module, so `github.com/Masterminds/semver/v3` is `semver`. Only
`v2` and up are version elements — a module at v0 or v1 carries no suffix, which
is why `k8s.io/api/core/v1` really is called `v1`. Go names are spelled the way Meow writes
names — `strings.to_upper` is `strings.ToUpper` — and a name holding an
initialism is written as Go writes it, `strings.ToValidUTF8`. Without `@` the
version is the toolchain's choice. See [spec.md](spec.md#importing-a-go-package)
for what comes back and how it is read.

The compiler reads the types of the Go packages a program imports, so a call is
checked before it runs: how many arguments, of which types (a Go `uint64`
parameter takes a `uint` and nothing else, `strconv.format_uint(5u, 10)`), and
what comes back has the type Go gives it. A field of a Go struct is read with a
dot, `parsed.host`; indexing one, `parsed["host"]`, is a compile error, and
`meow fmt` rewrites it. See [Types from Go](spec.md#types-from-go).

In a file with `nab go`, `meow fmt` calls the Go toolchain to read those types.
It does not go out to the network: it fetches no module and downloads no
toolchain, so the types of a module that is not in the Go module cache are not
read, and `parsed["host"]` is then left as written instead of becoming
`parsed.host` (build the program once and the module is in the cache). The
toolchain's own messages are not shown. `meow fmt -w` writes the result to a
temporary file and renames it over the original, and leaves a file alone when
the formatted text is the same.

### Member Access

The `.` operator accesses fields on `kitty` instances, reads fields that hold functions, and calls functions on imported packages and methods of values from Go (the language has no methods of its own):

```meow
# Kitty field access
nyan nyantyu = Cat("Nyantyu", 3)
nya(nyantyu.name)   # => Nyantyu

# Package function call
nab "clock"
nya(clock.now())
```

A member may be named after a keyword, since nothing but a member can follow a
dot — a Go method named `String` is written `.string()`.

A member read rather than called is a value of its own. A field is what it
holds; a method of a value from Go is that method bound to what it was reached
through, which is a function like any other.

A named function can be kept, piped into, or mapped over a list:

```meow
meow double(n int) int { n * 2 }

nyan twice = double
nya(twice(21)) # => 42
nya(3 |=| double) # => 6
nya(lick([1, 2, 3], double)) # => [2, 4, 6]
```

A binding takes a name over for as long as it is in scope, whether the name is
read or called, so a local of the same name is the one that is reached.

### No methods or interfaces

The language has no methods and no interfaces: everything is a plain function
that takes the value as its first argument. `x.field` reads a field, and a field
that holds a function is called with a dot, `h.run(x)`. Writing a method
(`groom`) or an interface (`pose`) is a compile error:

```text
methods are gone: write a function that takes the value as its first argument, e.g. meow area(s Shape) float, and call it as area(s) or s |=| area
interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type paw(T) R)
```

```meow
kitty Cat { name: string, age: int }

# A function over the value; call it plainly or with the pipe.
meow show(c Cat) string { c.name + " (age " + voice(c.age) + ")" }
nyan c = Cat("Nyantyu", 3)
nya(show(c))     # => Nyantyu (age 3)
nya(c |=| show)  # => Nyantyu (age 3)

# A sum kitty, for a closed set of cases.
kitty Shape { Circle(r: float), Rect(w: float, h: float) }
meow area(s Shape) float {
  peek(s) { Circle(r) => 3.14 * r * r, Rect(w, h) => w * h }
}

# The function itself, when the behaviour is the caller's to choose.
meow describe(c Cat, label paw(Cat) string) string { label(c) }
nya(describe(c, show))
```

### Testing

Test functions use the `test_` prefix and `catwalk_` prefix:

```meow
nab "testing"

meow test_addition() {
  expect(1 + 1, 2, "basic addition")
}

meow test_string() {
  judge("hello" == "hello")
}
```

Run tests with `meow test`:

```bash
meow test my_test.nyan
```

Functions with the `prop_` prefix are properties, run on generated inputs; `meow test -seed <n> -prop-count <n>` fixes the inputs and their number:

```meow
meow prop_order_is_symmetric(a int, b int) {
  judge((a < b) == (b > a))
}
```

The contracts of pure functions in the source under test are tried on generated inputs as well, with no property to write.

```bash
meow test -seed 42 -prop-count 500 my_test.nyan
meow verify abs.nyan                # prove contracts with z3
meow verify -timeout 30s ./...
meow guard -since main ./...        # report declarations loosened since main
meow check -since main ./...        # verify -strict and guard: the CI gate
meow export lean abs.nyan           # write pure functions and contracts as Lean 4
meow export lean abs.nyan -o Abs.lean
```

`meow export lean` writes each pure function as a Lean `def`, ordered after the functions it calls, and each `vow` as a `theorem` with the `beg` clauses as hypotheses and the proof left as `sorry`. A function that cannot be written is reported on standard error as `skipped: f (reason)`, and a function marked `pounce` as `skipped: f (has side effects)`, in the order they appear in the file. None of them changes the exit status; the command fails when nothing can be written. See [Proving with Lean](proving-with-lean.md).

See [stdlib.md](stdlib.md) for `judge`, `expect`, `refuse`, `betray`, and other testing functions.
