---
title: "Meow Programming Language vs Go: Side-by-Side Reference"
description: "A side-by-side reference for Go developers learning the Meow Programming Language — syntax, types, control flow, and the transpile-to-Go pipeline."
weight: 3
---

A side-by-side reference for Go developers learning the Meow Programming Language. Meow transpiles to Go, so many concepts map directly.

## Syntax Comparison

| Concept | Go | Meow |
|---------|----|----|
| Variable | `var x int = 42` | `nyan x int = 42` |
| Short variable | `x := 42` | `nyan x = 42` |
| Function | `func add(a, b int) int` | `meow add(a, b int) int` |
| Return | `return x` | none: a function gives its last expression |
| If | `if x > 0 { }` | `sniff (x > 0) { }` |
| Else | `} else { }` | `} scratch { }` |
| Else if | `} else if x == 0 {` | `} scratch sniff (x == 0) {` |
| For (counting) | `for i := 0; i < n; i++` | `prowl(pace(0, n), paw(i) { ... })` |
| For (inclusive) | `for i := a; i <= b; i++` | `prowl(pace(a, b + 1), paw(i) { ... })` |
| Lambda | `func(x int) int { return x*2 }` | `paw(x int) { x * 2 }` |
| Print | `fmt.Println(x)` | `nya(x)` |
| True | `true` | `yarn` |
| False | `false` | `hairball` |
| Nil | `nil` | `missed` (a `hunt`), or `()` for no value |
| Struct | `type Cat struct { ... }` | `kitty Cat { ... }` |
| Type alias | `type Name = string` | `breed Name = string` |
| Newtype | `type UserId int` | `collar UserId = int` |
| Interface | `type Showable interface { ... }` | none: a sum `kitty`, or a function parameter `paw(T) R` |
| Method | `func (c Cat) Show() string` | none: `meow show(c Cat) string`, called `show(c)` or `c |=| show` |
| Import | `import "net/http"` | `nab go "net/http"` |
| Error | `errors.New("msg")` | `tumbled("msg")`, a string, or a `kitty` of your own |
| Return an error | `return 0, err` | `tumbled(e)` as the last expression, or `f()?` to pass one on |
| Handle an error | `if err != nil { ... }` | `settle(f(), 0)`, `peek(f()) { landed(v) => ..., tumbled(e) => ... }` |
| Panic | `panic("msg")` | a defect: a division by zero, a broken `beg`; nothing catches it |
| Assign again | `x = x + 1` | none: bindings are immutable; fold, recurse, or `{ u \| age: 4 }` for a record |
| Pair of values | `return a, b` | a tuple: `(a, b)`, taken apart by `nyan (x, y) = f()` or `peek` |
| Side effects | any function | only a `pounce meow`; every other function is pure |
| Generic | `func Map[T any](...)` | `meow first_of[A, B](p (A, B)) A` |

## Detailed Examples

### Variable Declaration

**Go:**
```go
var name string = "Nyantyu"
age := 3
pi := 3.14
isHappy := true
```

**Meow:**
```meow
nyan name string = "Nyantyu"
nyan age = 3
nyan pi = 3.14
nyan is_happy = yarn
```

### Functions

**Go:**
```go
func greet(name string) string {
    return "Hello, " + name + "!"
}
fmt.Println(greet("Nyantyu"))
```

**Meow:**
```meow
meow greet(name string) string {
  "Hello, " + name + "!"
}
nya(greet("Nyantyu"))
```

### Structs

**Go:**
```go
type Cat struct {
    Name string
    Age  int
}
c := Cat{Name: "Nyantyu", Age: 3}
fmt.Println(c.Name)
```

**Meow:**
```meow
kitty Cat {
  name: string
  age: int
}
nyan c = Cat("Nyantyu", 3)
nya(c.name)
```

Note: Meow uses positional constructor arguments instead of named fields.

### Type Aliases and Newtypes

**Go (type alias):**
```go
type Nickname = string
var name Nickname = "Nyantyu"
fmt.Println(name + " chan") // works — alias is transparent
```

**Meow (breed):**
```meow
breed Nickname = string
nyan name Nickname = "Nyantyu"
nya(name + " chan")   # works — breed is transparent
```

**Go (defined type / newtype):**
```go
type UserId int
id := UserId(42)
fmt.Println(int(id)) // must cast to access underlying value
```

**Meow (collar):**
```meow
collar UserId = int
nyan id = UserId(42)
nya(id.value)   # use .value to access underlying value
```

Go's defined types (`type X int`) and Meow's `collar` both create distinct types. The key difference: Go uses explicit casts (`int(id)`) while Meow uses `.value` (`id.value`). Both prevent accidental mixing of semantically different values.

### Interfaces and Methods

Go has methods and interfaces; Meow has neither. Behaviour is a function that
takes the value as its first argument, and what an interface would abstract over
is a sum `kitty` (for a closed set of cases) or a function passed as a
parameter.

**Go:**
```go
type Cat struct {
    Name string
    Age  int
}

func (c Cat) Show() string {
    return c.Name
}

func (c Cat) IsKitten() bool {
    return c.Age < 1
}
```

**Meow:**
```meow
kitty Cat {
  name: string,
  age: int
}

meow show(c Cat) string {
  c.name
}
meow is_kitten(c Cat) bool {
  c.age < 1
}
```

Key differences:
- Go declares methods with a receiver (`func (c Cat) Show()`); Meow writes a plain function and calls it as `show(c)` or `c |=| show`
- Go's interface is satisfied implicitly by methods; Meow has no interfaces: use a sum `kitty` for a closed set of cases, or pass the function itself (`paw(Cat) string`)
- Writing `groom` or `pose` is a compile error that says so

### Error Handling

**Go:**
```go
result, err := divide(10, 0)
if err != nil {
    fmt.Println("Error:", err)
} else {
    fmt.Println("Result:", result)
}
```

**Meow (a default):**
```meow
nyan val = settle(divide(10, 0), 0)
nya(val)
```

**Meow (taking it apart):**
```meow
nyan result = peek(divide(10, 0)) {
  landed(n) => "Result: " + voice(n),
  tumbled(why) => "Error: " + why
}
nya(result)
```

`divide` is a function that says how it fails, as a Go function says `(int, error)`:

**Go:**
```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

**Meow:**
```meow
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) {
    tumbled("division by zero")
  } scratch {
    landed(a / b)
  }
}
```

`landing[T, E]` is `(T, error)` as one value, and the `E` is yours: a `string`, or a `kitty` with a variant for each way the call can fail, which a `peek` has to cover.

### Iteration

**Go:**
```go
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

for i := 1; i <= 20; i++ {
    fmt.Println(i)
}
```

**Meow:**
```meow
prowl(pace(0, 10), paw(i) { nya(i) })

prowl(pace(1, 21), paw(i) { nya(i) })
```

A loop that carries a counter has no assignment to carry it. Pass it as an argument: a function whose last act is to call itself runs as a loop, in constant stack space.

**Go:**
```go
sum := 0
for i := 1; i <= n; i++ {
    sum += i
}
```

**Meow:**
```meow
meow sum_to(n int, acc int) int {
  sniff (n == 0) { acc } scratch { sum_to(n - 1, acc + n) }
}
```

Or fold it: `curl(pace(1, n + 1), 0, paw(acc, i) { acc + i })`.

### List/Slice Operations

**Go (imperative):**
```go
nums := []int{1, 2, 3, 4, 5}
var doubled []int
for _, n := range nums {
    doubled = append(doubled, n*2)
}
```

**Meow (functional):**
```meow
nyan nums = [1, 2, 3, 4, 5]
nyan doubled = lick(nums, paw(x) { x * 2 })
```

**Go (filter):**
```go
var evens []int
for _, n := range nums {
    if n%2 == 0 {
        evens = append(evens, n)
    }
}
```

**Meow (filter):**
```meow
nyan evens = picky(nums, paw(x) { x % 2 == 0 })
```

### Pattern Matching

Go has no built-in pattern matching. The equivalent uses switch:

**Go:**
```go
func describe(n int) string {
    switch {
    case n == 0:
        return "zero"
    case n >= 1 && n <= 10:
        return "low"
    default:
        return "other"
    }
}
```

**Meow:**
```meow
meow describe(n int) string {
  peek(n) {
    0 => "zero",
    1..10 => "low",
    _ => "other"
  }
}
```

### HTTP Client

**Go:**
```go
resp, err := http.Get("https://example.com")
if err != nil {
    log.Fatal(err)
}
defer resp.Body.Close()
body, _ := io.ReadAll(resp.Body)
fmt.Println(string(body))
```

**Meow:**
```meow
nab go "net/http"
nab go "io"

pounce meow show(url string) landing[unit, string] {
  nyan resp = http.get(url)?
  nya(io.read_all(resp.body)?)
  nyan _ = resp.body.close()
  landed(())
}
```

### Testing

**Go:**
```go
func TestAdd(t *testing.T) {
    got := add(1, 2)
    if got != 3 {
        t.Errorf("add(1, 2) = %d, want 3", got)
    }
}
```

**Meow:**
```meow
meow test_add() {
  expect(add(1, 2), 3, "add(1, 2)")
}
```

## Key Differences

### Gradual Typing

Go is statically typed. Meow uses gradual typing: a `meow` function states its parameter types, and everything else (variables, `paw` parameters, results) may leave the type to be inferred:

```meow
# Typed — compile-time checks, generates native Go operations
meow add(a int, b int) int { a + b }

# A lambda may leave its parameters untyped
nyan doubled = lick([1, 2, 3], paw(x) { x * 2 })
```

A `meow` function whose parameter has no type is a compile error. A signature that uses only types Go has (`int`, `float`, `string`, `bool`) is written as native Go; one that uses a `litter` or `basket` goes through boxed `meow.Value`s.

### No Goroutines

Meow does not support goroutines or channels. It's a single-threaded language focused on simplicity.

### A Failure Is a Value, and `?` Passes It On

Go uses `error` return values; so does Meow, in one value instead of two. A function that can fail says so in its signature, `landing[int, string]`, much as Go writes `(int, error)`, and the checker holds it to that. There is no built-in error type: the failure is a type of your own, a `string`, or nothing at all (`hunt[int]`, for a value that may be missing). A call of it is a value that holds the result or the failure, and the program handles it where it is used: `?` is `if err != nil { return err }`, `r ? f` is the same after wrapping the error in your own type, and `settle(r, 0)` is `if err != nil { use a default }`. Nothing travels out of band: a failure goes up only where a `?` sends it.

A Go function that returns an `error` is called the same way: `nab go "os"` and `os.read_file(path)?` gives the text, or passes Go's own message on as the `string` in a `landing[string, string]`.

Go values keep their Go types. A `time.Duration` stays a `time.Duration` in arithmetic (`90 * time.second`), and a number becomes one the way Go does it, by a conversion written as a call: `time.Duration(n)`. A pointer to a number or text, such as the one `flag.int` gives, is a value of its own, not the number: read it with `.deref()` after `flag.parse()`, and compare it only with `()` (nil).

```meow
nab go "time"
nab go "flag"

pounce meow main_flags() {
  nyan port = flag.int("port", 8080, "port to listen on")
  flag.parse()
  nya(port.deref() + 1)
  nya(time.Duration(90) * time.second)
}
```

A broken `beg` or `vow`, a division by zero and an index out of range are not errors at all. They are defects, like a Go panic that nothing recovers: nothing catches them, and the program ends with a report and exit status 3.

### Everything Is an Expression, and Pure by Default

A Go function is statements that `return`; a Meow function is an expression whose value is its last expression. `sniff`/`scratch` and `peek` give values, so there is no early `return` to write. (`bring`, meow's return statement, was removed: it is a compile error, and `meow fmt` rewrites old sources.)

A Go function may do anything. A Meow function can only compute, unless it is marked `pounce`: printing, the clock and Go calls with effects need it, and only another `pounce` function can call one. A value that is computed and never used is a compile error; to discard one on purpose, bind it to `_` (`nyan _ = f()`).

### Records Are Updated by Copying

**Go:**
```go
older := u
older.Age = u.Age + 1
```

**Meow:**
```meow
nyan older = { u | age: u.age + 1 }
```

### Tuples

**Go:**
```go
func divmod(a, b int) (int, int) { return a / b, a % b }
q, r := divmod(17, 5)
```

**Meow:**
```meow
meow divmod(a int, b int) (int, int) {
  (a / b, a % b)
}
nyan (q, r) = divmod(17, 5)
```

### Generics

**Go:**
```go
func First[A, B any](p Pair[A, B]) A { return p.a }
```

**Meow:**
```meow
meow first_of[A, B](p (A, B)) A {
  peek(p) {
    (a, _) => a
  }
}
```

### Functional Operations Built-in

Go requires manual loops for map/filter/reduce. Meow has built-in `lick`, `picky`, `curl`, and the `|=|` pipe operator.

### Single-file Programs

Meow programs are single `.nyan` files. There's no module system — standard library packages are imported with `nab`, and Go packages with `nab go`, but user code lives in one file.

## Transpiled Output

Use `meow transpile` to see the generated Go code:

```bash
meow transpile hello.nyan
```

Example input:

```meow
meow add(a int, b int) int {
  a + b
}
nya(add(1, 2))
```

Generated Go:

```go
// Code generated by meow compiler. DO NOT EDIT.
package main

import meow "github.com/135yshr/meow/runtime/meowrt"

func add(a int64, b int64) int64 {
	__caller := meow.Where()
	_ = __caller
	meow.Here("add.nyan:2:5")
	return meow.Returning(__caller, meow.AddInt(a, b))
}

func __meow_main() meow.Value {
	meow.Here("add.nyan:4:1")
	_ = meow.Nya(meow.NewInt(add(int64(1), int64(2))))
	return meow.NewUnit()
}

func main() {
	meow.RunMain(__meow_main)
}
```

`meow.Here`, `meow.Where` and `meow.Returning` keep track of positions for error reports and contracts.

A function whose signature uses only native types generates native Go types (`int64`, `float64`, `string`, `bool`); one that takes or gives a `litter` or `basket` uses boxed `meow.Value`.
