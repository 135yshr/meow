# Meow vs Go Comparison

A side-by-side reference for Go developers learning Meow. Meow transpiles to Go, so many concepts map directly.

## Syntax Comparison

| Concept | Go | Meow |
|---------|----|----|
| Variable | `var x int = 42` | `nyan x int = 42` |
| Short variable | `x := 42` | `nyan x = 42` |
| Function | `func add(a, b int) int` | `meow add(a, b int) int` |
| Return | `return x` | `bring x` |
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
| Error | `errors.New("msg")` | `hiss("msg")` |
| Return an error | `return 0, err` | `bring hiss("msg")`, or `f()?` to pass one on |
| Handle an error | `if err != nil { ... }` | `f() ~> 0`, `f() ~> err { ... }` |
| Panic | `panic("msg")` | a defect: a division by zero, a broken `beg`; nothing catches it |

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

**Meow (concise):**
```meow
nyan val = divide(10, 0) ~> 0
nya(val)
```

**Meow (with a handler block):**
```meow
nyan result = divide(10, 0) ~> err {
  nya("Error:", err)
  0
}
nya("Result:", result)
```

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
  resp.body.close()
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

### Dynamic vs Static Typing

Go is statically typed. Meow uses gradual typing — type annotations are optional but recommended:

```meow
# Untyped — flexible but slower at runtime
meow add(a, b) { bring a + b }

# Typed — compile-time checks, generates native Go operations
meow add(a int, b int) int { a + b }
```

### No Goroutines

Meow does not support goroutines or channels. It's a single-threaded language focused on simplicity.

### A Failure Is a Value, and `?` Passes It On

Go uses `error` return values; so does Meow, in one value instead of two. A function that can fail says so in its signature, `int | furball`, much as Go writes `(int, error)`, and the checker holds it to that. A call of it is a value that holds the result or the failure, and the program handles it where it is used: `?` is `if err != nil { return err }` and `~>` is `if err != nil { use a default }`. Nothing travels out of band: a failure goes up only where a `?` sends it.

A broken `beg` or `vow`, a division by zero and an index out of range are not errors at all. They are defects, like a Go panic that nothing recovers: no `~>` catches them, and the program ends with a report and exit status 3.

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
package main

import meow "github.com/135yshr/meow/runtime/meowrt"

func add(a int64, b int64) int64 {
  return (a + b)
}

func main() {
  meow.Nya(meow.NewInt(add(int64(1), int64(2))))
}
```

Typed Meow functions generate native Go types (`int64`, `float64`, `string`, `bool`), while untyped functions use boxed `meow.Value`.
