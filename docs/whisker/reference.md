# Whisker Language Reference

A quick reference of Whisker's words, operators, types and syntax. The
specification is [spec.md](spec.md); the builtins, the tests and the Go
packages are in [stdlib.md](stdlib.md).

## Reserved Words

These eleven words cannot be used as names.

| Word | Meaning | Example |
|------|---------|---------|
| `let` | Bind a name | `let x = 42` |
| `fn` | Function, method or lambda | `fn add(a int, b int) int { a + b }` |
| `return` | Return a value | `return x + 1` |
| `if` | Conditional branch | `if x > 0 { ... }` |
| `else` | Else branch | `} else { ... }` |
| `for` | Loop (condition, range, list, dict, or forever) | `for i in 1..10 { ... }` |
| `break` | Leave the loop | `if found { break }` |
| `continue` | On to the next turn | `if empty { continue }` |
| `match` | Branch on a value (pattern match) | `match v { 0 => "zero", _ => "other" }` |
| `type` | Declare a type | `type Point struct { x int, y int }` |
| `import` | Import a Go package | `import go "net/http"` |

## Contextual Keywords

Ordinary names everywhere except where this table says.

| Word | Meaning there | Example |
|------|---------------|---------|
| `struct` | After `type Name`: a struct or sum type | `type User struct { name string }` |
| `interface` | After `type Name`: an interface | `type Showable interface { show() string }` |
| `pure` | Before `fn`: a pure function | `pure fn square(x int) int { x * x }` |
| `in` | In `for`: the loop's subject | `for x in xs { ... }` |
| `go` | After `import`: a Go package | `import go "strings"` |

## Predeclared Names

Bound before the program starts, and bindable again.

| Name | Meaning |
|------|---------|
| `true`, `false` | Booleans |
| `nil` | No value |
| `print`, `fail`, `map`, `filter`, `reduce`, ... | [Built-in functions](stdlib.md) |
| `int`, `uint8`, `string`, `list`, ... | [Types](#types) |

## Types

| Type | Meaning | Example |
|------|---------|---------|
| `int` | 64-bit signed integer, the default | `let x int = 42` |
| `int8` `int16` `int32` `int64` | Signed integers | `let t int8 = -5` |
| `uint` `uint8` `uint16` `uint32` `uint64` | Unsigned integers (`uint` is 64-bit) | `let b uint8 = 255` |
| `byte` | Same type as `uint8` | `let c byte = 65` |
| `rune` | Same type as `int32` | `let r rune = 97` |
| `float`, `float64` | 64-bit floating point | `let pi float = 3.14` |
| `float32` | 32-bit floating point | `let f float32 = 1.5` |
| `string` | UTF-8 string | `let name string = "Hoge"` |
| `bool` | Boolean | `let ok bool = true` |
| `error` | Error value | `fn(err error) { ... }` |
| `list` | List of values | `let nums list = [1, 2, 3]` |
| `dict` | Map from string keys to values | `let ages dict = {"hoge": 3}` |
| `fn(T, ...) R` | Function | `let f fn(int) int = fn(x) { x * 2 }` |

Annotations are optional on bindings and lambda parameters. A named function's
parameters need a type, and so does its result when it returns a value.
`fn add(a, b int)` gives both parameters `int`. A function with a result type
whose body is one expression returns it without `return`.

### Integers

```whisker
let x uint8 = 255
print(x + 1)            // 0 — overflow wraps around
let big = 300
print(uint8(big))       // 44 — a conversion keeps the low bits
let z uint = 0
print(recover(1 / z, 0)) // 0 — division by zero can be caught
```

Two different integer types never meet in one operation: convert one of them.
A literal that does not fit its type is a compile error.

### Conversions

A conversion is the target type's name, called with the value:

```whisker
print(string(42) + "!")   // 42!
print(int("42") + 1)      // 43
print(float(2))           // 2
print(int(3.9))           // 3
print(recover(int("cat"), 0)) // 0 — text that is not a number is an error
```

## Operators

| Operator | Meaning |
|----------|---------|
| `+` `-` `*` `/` `%` | Arithmetic (`+` also joins strings) |
| `==` `!=` `<` `>` `<=` `>=` | Comparison |
| `&&` `\|\|` `!` | Logic |
| `\|>` | Pipe: `x \|> f(y)` is `f(x, y)` |
| `..` | Inclusive range in `for` and in patterns |
| `=>` | Match arm |
| `.` | Member access |

Precedence, loosest first: `||`, `&&`, `==` `!=`, `<` `>` `<=` `>=`,
`|>`, `+` `-`, `*` `/` `%`, unary `!` `-`, then calls, indexes and members.

## Comments

```whisker
// A line comment
/* A block comment,
   which may span lines */
```

## Syntax Examples

### Bindings

```whisker
let x = 42
let name string = "Hoge"
y = 3                   // without let: the same as let y = 3
```

A binding cannot be rebound.

### Functions and Lambdas

```whisker
fn greet(name string) string {
  return "Hello, " + name + "!"
}
fn square(x int) int { x * x }            // one expression: return may be left out

let double = fn(x) { x * 2 }
let add = fn(a int, b int) { a + b }
let add5 = add(5)                         // partial application
print(add5(3), double(4))                 // 8 8
```

### Conditionals

```whisker
let n = 9
if n % 15 == 0 {
  print("FizzBuzz")
} else if n % 3 == 0 {
  print("Fizz")           // printed: 9 is a multiple of 3
} else {
  print(n)
}
```

### Loops

```whisker
for i in 5 { print(i) }                  // 0, 1, 2, 3, 4
for i in 1..5 { print(i) }               // 1 to 5
for w in ["a", "b"] { print(w) }         // each element
for i, w in ["a", "b"] { print(i, w) }   // index and element
for k, v in {"a": 1} { print(k, v) }     // key and value
let ready = true
for ready { break }                      // while ready holds
for { break }                            // until break
```

### Pattern Matching

```whisker
let size = fn(n) {
  match n {
    0 => "zero",
    1..9 => "small",
    _ if n < 0 => "negative",
    _ => "large"
  }
}
print(size(5), size(-3), size(42))   // small negative large
```

### Error Handling

`recover(x, fallback)` is `x`, or `fallback` when `x` fails. A function as
the fallback receives the error. It reads well at the end of a pipe too:
`x |> recover(fallback)`.

```whisker
fn divide(a int, b int) int {
  if b == 0 {
    fail("division by zero")
  }
  return a / b
}

let safe = recover(divide(10, 0), 0)                        // 0
let handled = recover(divide(10, 0), fn(err error) { 42 })  // 42
let piped = divide(10, 0) |> recover(-1)                    // -1
let result = try(fn() { divide(10, 0) })
if is_error(result) { print("caught:", result) }
```

### Lists and the Pipe

```whisker
let nums = [1, 2, 3, 4]
let total = nums
  |> filter(fn(x) { x % 2 == 0 })
  |> map(fn(x) { x * x })
  |> reduce(0, fn(acc, x) { acc + x })
print(total)   // 20
```

### Types

```whisker
type Nickname = string            // alias: the same type as string
type UserId int                   // new type: distinct from int
let id = UserId(42)
print(id.value)                   // 42

type Point struct {
  x int
  y int
}
let p = Point(3, 4)
print(p.x)                        // 3

type Shape struct {               // a sum type: one of the variants
  Circle(radius float)
  Rect(w float, h float)
  Dot
}

type Showable interface {
  show() string
}
```

### Methods

```whisker
type User struct { name string, age int }

fn (u User) show() string { u.name + " (age " + string(u.age) + ")" }

print(User("Hoge", 3).show())
```

### Imports

```whisker
import go "strings"               // a Go package
import go "net/http"              // reached as http
import go yml "gopkg.in/yaml.v3"  // renamed
```

### Contracts

A named function or method may say what it needs (`requires`) and what it
promises (`ensures`) between its signature and its body. Inside an `ensures`,
`result` is the value returned. Every clause is checked each time the function
runs, and a violation is an error that `recover` catches:

```whisker
pure fn abs(x int) int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { return -x }
  return x
}
```

`whisker test` tries the contract of each `pure fn` in the file under test on
generated inputs, and `whisker verify` proves it with z3. `whisker export lean`
writes the pure functions as Lean definitions and each `ensures` as a theorem
with `sorry` for its proof, to be proved there (see the
[specification](spec.md#contracts)).
A function that is not pure is reported on standard error as
`skipped: f (not pure)`, and a method as `skipped: T.m (a method)`, along with
any `pure fn` that cannot be written, in the order they appear in the file; none
of them changes the exit status.

### Tests

A file named `foo_test.wsk` is run by `whisker test`, with `foo.wsk` read
alongside it. Functions named `test_*` are tests; `catwalk_*` functions
compare what they print with the `// Output:` comment at their end.
Functions named `prop_*` are properties: `whisker test` runs each on 100
generated inputs (`-prop-count <n>`; `-seed <n>` fixes the inputs) and shrinks
a failing input. Their parameters need type annotations: `int`, `float`,
`bool`, `string` or `list`.

```whisker
fn test_add() {
  assert_eq(add(1, 2), 3)
}

fn catwalk_hello() {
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
| `whisker verify [-timeout d] [files/patterns...]` | Prove the contracts of `pure fn`s with z3 |
| `whisker export lean <file> [-o out.lean]` | Write `pure fn`s and their contracts as Lean 4 |
| `whisker version` | Version |
| `whisker <file.wsk>` | Same as `whisker run` |
