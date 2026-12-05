# Whisker Standard Library Reference

This document describes Whisker's built-in functions, how its tests are
written and run, and the Go packages a program reaches. Built-in functions
need no `import`; Whisker has no packages of its own, and a Go package is
imported by its path, as `import go "os"`.

`()` prints as `()`, and an error prints its message, such as
`error: division by zero`.

## Built-in Functions (no `import` required)

Built-in functions are [predeclared](spec.md#predeclared-identifiers): a
program may bind any of their names again, and the binding hides the builtin
for the rest of its scope. Named rather than called, a builtin is a function
value, and can be passed to `map` or piped into like any other.

### Output and errors

#### `print(args...)`

Print the values to standard output, separated by spaces, followed by a
newline. Answers with `()`.

```whisker
print("Hello", 42, true)   // Hello 42 true
print([1, 2, 3])           // [1, 2, 3]
```

#### `err(args...)`

Make an error whose message is the arguments joined with spaces. It makes the
error and gives it back as a value; it does not fail anything by itself, so
`return err(...)` is how a function fails. Calling `err` alone as a statement is
a compile error, since its result would be thrown away.

```whisker
fn divide(a int, b int) int | error {
  if b == 0 {
    return err("division by zero")
  }
  return a / b
}
print(divide(1, 0) catch -1)                          // -1
print(divide(1, 0) catch e { string(e) })             // error: division by zero
```

A typed function that makes an error still needs a `return` on its other paths.

With exactly one argument whose value is of a type the program defined (a
variant of a sum type, a struct, or a new type), `err(V)` makes an error that
carries `V`, and `match` takes it apart with constructor patterns. The error
prints `V` written out with its type's name and its fields, a string in quotes:
`BadDigit("x")` for a variant, `P{line: 3, col: 7}` for a struct, `Code(404)` for
a new type. With two or more arguments, or arguments that are only
strings, numbers and the like, it is a message as above, and `match` sends it
to the `_` arm.

```whisker
type ParseError struct {
  Empty
  BadDigit(ch string)
}

fn parse(s string) int | error {
  if s == "" { return err(Empty) }
  if s == "x" { return err(BadDigit(s)) }
  return len(s)
}

print(parse("x") catch e {
  match e { BadDigit(c) => len(c), _ => 0 }
})                                    // 1
print(parse("x") catch e { string(e) })   // error: BadDigit("x")
```

To pass an error on, write `?` after the call that made it; to turn it into a
value, write `catch` (see the [specification](spec.md#try)). `e.message()` gives
the text of an error, as `string(e)` does.

#### `exit([status])`

End the program with the given status, 0 to 255; 0 when none is given. Nothing
after it runs, and nothing can catch it. A status is how a program tells the
shell, cron job or CI step that started it what it found.

A status outside 0 to 255, or one that is not an int, is a defect, refused
rather than wrapped — a shell would see only the low eight bits, and `exit(256)`
would read as success. The program ends with exit status 3 and a report naming
the status.

```whisker
exit(1)
```

In the playground there is no process to end, so the run stops where `exit` was
called and keeps whatever it printed.

### Lists

| Function | Meaning |
|----------|---------|
| `len(v)` | Length of a list (elements), string (bytes) or dict (entries); a defect for anything else |
| `head(list)` | The first element as an `Option`: `Some(first)`, or `None` for an empty list |
| `find(list, fn)` | The first element for which `fn` answers `true` as an `Option`: `Some(element)`, or `None`; `fn` answers a `bool`, and any other answer is a defect |
| `get(dict, key)` | The value under `key` as an `Option`: `Some(value)`, or `None` when the key is not there; indexing a key that is not there is a defect |
| `unwrap_or(opt, default)` | The value of `Some(value)`, or `default` for `None`; a defect for anything that is not an `Option` |
| `tail(list)` | Everything after the first element; `[]` when there is nothing after it |
| `append(list, value)` | A new list with `value` added at the end |
| `map(list, fn)` | A new list of `fn` applied to each element |
| `filter(list, fn)` | The elements for which `fn` answers `true`; `fn` answers a `bool`, and any other answer is a defect |
| `fold(list, init, fn)` | Fold the list into one value, from `init`; `fn` takes the accumulator and the element |
| `range(start, end)` | The integers from `start` up to, but not including, `end`; `[]` when `end` is not above `start`; a defect when either is not an `int` |
| `each(list, fn)` | Call `fn` on every element, in order, for what it does; it has side effects, and gives back `()` |
| `flat_map(list, fn)` | Map, then join: `fn` answers a list for each element and the lists are concatenated; a defect for anything else |
| `keys(dict)` | The keys of a dict, sorted; a defect for anything else |
| `sort(list)` | A copy in ascending order; a defect when the elements are not all one comparable kind |
| `reverse(list)` | A copy in the opposite order |

None of them changes the list it is given.

```whisker
nums := [1, 2, 3, 4, 5]
print(len(nums), head(nums), tail(nums))           // 5 Some(1) [2, 3, 4, 5]
print(head([]), tail([]))                          // None []
print(unwrap_or(head(nums), 0), unwrap_or(head([]), 0))   // 1 0
print(find(nums, fn(x) { x > 3 }))                 // Some(4)
print(append(nums, 6))                             // [1, 2, 3, 4, 5, 6]
print(map(nums, fn(x) { x * 2 }))                  // [2, 4, 6, 8, 10]
print(filter(nums, fn(x) { x % 2 == 0 }))          // [2, 4]
print(fold(nums, 0, fn(acc, x) { acc + x }))     // 15
print(nums |> map(fn(x) { x * x }) |> reverse)     // [25, 16, 9, 4, 1]
print(sort(["pear", "apple"]))                     // [apple, pear]
print(len("hello"), len({"a": 1, "b": 2}))         // 5 2
```

A list holding more than one kind of value has no order: there is no answer to
whether `1` comes before `"a"`, so `sort` refuses it, as a defect, rather than invent one.

### Strings

| Function | Meaning |
|----------|---------|
| `upper(s)` / `lower(s)` | Change case |
| `trim(s)` | Strip leading and trailing whitespace |
| `replace(s, old, new)` | Replace every `old` with `new`; an empty `old` is a defect |
| `pad(s, width)` | Pad with spaces to `width` characters: on the right, or on the left when `width` is negative; a longer string is not cut |
| `contains(s, sub)` | Whether `s` contains `sub` |
| `index_of(s, sub)` | Character offset of the first `sub` in `s`, or `-1` |
| `split(s, sep)` | Split `s` around `sep`; `""` splits into characters |
| `join(list, sep)` | Join a list of strings with `sep` |
| `slice(s, start, end)` | Characters `start` up to, not including, `end` |

Positions count characters, not bytes, so text beyond ASCII behaves the way it
reads. In `slice`, a negative position counts back from the end, positions are
clamped to the string, and an inverted range gives `""`. Each of these is a
defect when handed something other than the strings (and ints) it takes.

```whisker
print(upper("cat"), lower("CAT"))         // CAT cat
print("[" + trim("  cat  ") + "]")        // [cat]
print(replace("a-b-c", "-", "+"))         // a+b+c
print("[" + pad("ab", 5) + "]")           // [ab   ]
print("[" + pad("ab", -5) + "]")          // [   ab]
print(contains("hello,world", "world"))   // true
print(index_of("hello,world", "world"))   // 6
print(index_of("hello,world", "dog"))     // -1
print(split("a,b,c", ","))                // [a, b, c]
print(split("abc", ""))                   // [a, b, c]
print(join(["a", "b", "c"], "-"))         // a-b-c
print(slice("hello,world", 0, 5))         // hello
print(slice("hello,world", -5, 11))       // world
print(slice("こんにちは", 1, 3))           // んに
```

### Conversions

| Function | Meaning |
|----------|---------|
| `int(v)` | An int from a number (a float is truncated), a bool (1 or 0) or a numeric string |
| `float(v)` | A float from a number or a numeric string |
| `string(v)` | The value as it prints; a non-empty list from `to_bytes` becomes its text again |
| `to_bytes(s)` | The UTF-8 bytes of a string, as a list of ints (0 to 255) |
| `to_runes(s)` | The characters of a string, as a list of one-character strings |
| `round(x, places)` | `x` rounded to `places` decimal places (0 to 15), half away from zero; an int comes back unchanged |

Every conversion is the target type's name, as
[the specification](spec.md#conversions) describes: `int(x)`, `float(x)`,
`string(x)`. A
numeric type reads a string as a number, ignoring space around it, and text
that is not one is an error, so a conversion of text is a result: pass it on
with `?` or turn it into a value with `catch`. A conversion of something known
to be a number, `int(3.7)`, cannot fail and is not a result. Everything a
program takes from outside — the environment, a file, an HTTP body — arrives as
text, so this is how a number gets in.

```whisker
print(int("42")? + 1)             // 43
print(int("forty") catch 0)   // 0
print(int(3.7), int(true))        // 3 1
print(float(42), float("3.5")?)   // 42 3.5
print(string(7) + " lives")       // 7 lives
print(round(3.14159, 2))          // 3.14
print(round(2.5, 0))              // 3
```

The elements of a list from `to_bytes` are plain ints from 0 to 255: there is no
byte type. The list remembers that it was made from bytes, which is how
`string` turns it back into its text, so `string(to_bytes("hi"))` is `"hi"` and
`string([104, 105])`, a list you wrote, is `"[104, 105]"`. A `[]byte` that a Go
function returns is read the same way. The mark does not outlive a new list
made from it (`tail`, `map`, ...), and an empty list is the exception, so
`string(to_bytes(""))` is `"[]"`.

```whisker
print(to_bytes("ABC"))              // [65, 66, 67]
print(string(to_bytes("hello")))    // hello
print(to_runes("ABC"))              // [A, B, C]
print(join(to_runes("abc"), ""))    // abc
```

### Tests

| Function | Meaning |
|----------|---------|
| `assert(cond [, msg])` | Fails unless `cond` holds |
| `assert_eq(got, want [, msg])` | Fails unless `got` and `want` print the same (it compares printed forms, so `assert_eq([1], "[1]")` holds) |
| `assert_not(cond [, msg])` | Fails if `cond` holds |
| `assert_violates(fn)` | Passes when calling `fn()` breaks a contract, and answers with the report of the violation (see below); fails when `fn` runs to the end or fails with an ordinary error |
| `seed(values...)` | One entry of a fuzz corpus, or one example of a `prop_` function |

The assertions work anywhere, not only under `whisker test`. One that holds
answers with `()`; one that fails is not an error a program handles: it fails the
enclosing test under `whisker test`, and ends any other program with its message
and exit status 1. Nothing catches it.

```whisker
print(assert(1 == 1, "one is one"))              // ()
assert(1 == 2, "nope")                          // ends the program here: nope, status 1
```

`assert_violates` is the one place a program looks at a defect: a broken
contract is not an error, so `catch` does not take it, and a test of a
contract needs to see it happen. It answers with a value of five fields: `kind`
(`"requires"` or `"ensures"`), `function`, `clause` and `position` as strings,
and `values`, a dict from each name in the clause to the whole value it held.
Like `assert` it works anywhere, not only under `whisker test`, but a test is
where it belongs.

```whisker
v := assert_violates(fn() { clamp(1, 5, 2) })
print(v.kind)     // requires
print(v.clause)   // lo <= hi
print(v.values)   // {hi: 2, lo: 5}
```

See [Testing](#testing) for how test files are run.

## Testing

`whisker test` runs the functions of a test file by their names, and the
assertions are built-in functions, so a test file needs no `import`.

### Test files

A file named `foo_test.wsk` is a test file. `whisker test` reads `foo.wsk`
alongside it, and runs every function named by one of these prefixes:

- `test_*` takes no parameters, and fails when an assertion fails, when a `?`
  meets a failure, or when it ends at a defect.
- `example_*` takes no parameters, and compares what it prints with the
  `// Output:` comment block written as the last lines of its body.
- `prop_*` is a property, run on generated inputs (see below).
- `fuzz_*` is run under `whisker test -fuzz` on inputs the Go fuzzer makes,
  starting from its `seed(...)` corpus.

An `example_*` function with no `// Output:` block is an error, and so is one
that takes parameters. A bare `//` line in the block is an empty line, and an
`// Output:` with nothing under it means the function prints nothing. Like Go's
`Example` functions, `example_*` is the only prefix that compares output.

Each pure function in `foo.wsk` with an `ensures` contract is also tried on
generated inputs, and reported as `contract of <name>`; see
[Contracts](spec.md#contracts).

A test that ends at a broken contract (a defect, which nothing catches) fails,
and is reported with the report of the violation; the tests after it still run,
and the run ends with status 1 like any run with a failed test.

```whisker
fn add(a int, b int) int { a + b }

fn test_add() {
  assert_eq(add(1, 2), 3, "one and two")
}

fn example_greeting() {
  print("Hello, Tama!")
  // Output:
  // Hello, Tama!
}

fn prop_order_is_symmetric(a int, b int) {
  seed(3, 4)
  assert((a < b) == (b > a))
}
```

`whisker test` prints a line per test and a summary, and exits with status 1
if any failed:

```text
  PASS: test_add
  PASS: prop_order_is_symmetric (100 cases)
  PASS: example_greeting

All 3 tests passed!
```

or, on failure, `5 passed, 2 failed`.

### Properties

A `prop_` function runs on 100 generated inputs, and an assertion that fails, an
unhandled `?` or a defect fails it. Every parameter needs a type annotation (`int`, `float`, `bool`, `string`
or `list`) and there must be at least one. A failing input is shrunk, and the
report shows the shrunk input, the original and the seed:

```text
$ whisker test -seed 42 -prop-count 500 math_test.wsk
  FAIL: prop_small - falsified after 5 cases
    x = 10
    assertion failed: expected truthy value
    original: x = 9223372036854775807
    seed: 42
```

`-seed <n>` replays a run, and `-prop-count <n>` changes the number of inputs.
A `seed(...)` example is worked out before the body runs, so it may not use a
parameter or a name the body binds at its top level. The specification's
[Property tests](spec.md#property-tests) gives the rules in full.

### `seed(values...)`

Written as a statement directly in the body of a `fuzz_` function, `seed(...)`
adds one input to the corpus `whisker test -fuzz` starts from; its arguments
must be literals (an int, float, string or bool, a number optionally negative),
passed to the parameters in order. In a `prop_` function it adds one example,
run first and not counted, and its arguments may be any expression. A `seed`
nested in a block or used inside an expression is not collected, and anywhere
else `seed` collects nothing and answers with `()`.

```whisker
fn fuzz_add_commutative(a int, b int) {
  seed(1, 2)
  seed(0, 0)
  assert_eq(a + b, b + a)
}
```

## Go packages

Whisker has no packages of its own. A program reaches Go's with
`import go "path"`, and what a package offers is called with Whisker's
spelling of its names; the specification's
[Importing a Go package](spec.md#importing-a-go-package) describes how values
cross between the two. Go's nil, and a Go function that returns nothing, arrive
as the unit value `()`.

```whisker
import go "strings"
import go "strconv"

print(strings.repeat("ab", 3))              // ababab
print(strconv.atoi("x") catch "not a number")   // not a number
```

A package is called by the last element of its path (`os` for `"os"`). A name
written before the path renames it, which a path such as `"math/rand/v2"` is
glad of:

```whisker
import go rand "math/rand/v2"
print(rand.int_n(1) == 0)           // true
```

Go's own spelling works too: `strings.ToUpper` and `strings.to_upper` are the
same function. A Go function that returns an `error` as its last result gives
an error when it fails, a result to handle with `?` or `catch` like any other.
A call into a Go package made wrongly, with the wrong kind of value or a method
it does not have, is a defect.

### The usual jobs

| To | Import | Write |
|----|--------|-------|
| Read a file | `os` | `string(os.read_file(path))` |
| Read a file's lines | `os`, `strings` | `strings.split(strings.trim_suffix(string(os.read_file(path)), "\n"), "\n")` |
| Write a file | `os` | `os.write_file(path, to_bytes(text), 420)` (420 is the mode 0644) |
| Read an environment variable | `os` | `os.getenv(name)`, or `os.lookup_env(name)` for `[value, is_set]` |
| Read the program's arguments | `os` | `tail(os.Args)`, since the first element is the program itself |
| Tell the time | `time` | `time.now().unix()`, or `time.now().format(time.RFC3339)` |
| Wait | `time` | `time.sleep(100 * time.Millisecond)` |
| Pick a random number | `math/rand/v2` | `rand.int_n(n)` below `n`, `rand.float64()` below 1 |
| Write JSON | `encoding/json` | `string(json.marshal(value))` |
| Fetch a URL | `net/http`, `io` | `http.get(url)`, then `io.read_all(resp.body)` |

```whisker
import go "os"
import go "strings"

os.write_file("cats.txt", to_bytes("Tama\nMike\nKuro\n"), 420)
names := strings.split(strings.trim_suffix(string(os.read_file("cats.txt")), "\n"), "\n")
print(names)                                  // [Tama, Mike, Kuro]
print(os.read_file("missing.txt") catch "no such file")   // no such file
```

An HTTP reply is a record: its fields are read with a dot, and its body is held
by Go and read with `io.read_all`.

```whisker
import go "net/http"
import go "io"

resp := http.get("https://example.com/")
print(resp.status_code)                       // 200
page := string(io.read_all(resp.body))
resp.body.close()
print(len(page) > 0)                          // true
```

### What a program cannot do

- **Read JSON into a value.** `json.marshal` and `json.valid` work, but
  `json.unmarshal` fills a Go value that a program has no way to make, so JSON
  text cannot be turned into a dict or list.
- **Use a Go type as a value.** `time.Second` is a constant and can be
  multiplied, but `time.Duration(90)` names a type, and is a build error.
- **Run in the playground.** It can load no Go package.

### Imports Whisker refuses

An `import` without `go` names no package: Whisker has none of its own. Such
an import is an error, and the error says what to write instead:

```text
error: "file" is not a Whisker package; use import go "os"
```

| A program might try | Write instead |
|---------------------|---------------|
| `import "file"`, `import "env"` | `import go "os"` |
| `import "http"` | `import go "net/http"` |
| `import "clock"` | `import go "time"` |
| `import "random"` | `import go "math/rand/v2"` |
| `import "json"` | `import go "encoding/json"` |
| `import "testing"` | nothing: `assert`, `assert_eq` and `assert_not` need no import |

### A library, without a wrapper

A library reached this way needs no wrapper. The AWS SDK, for example, resolves
credentials and region through its own default chain — environment variables,
shared config files, SSO, instance metadata — so a program authenticates as
the AWS CLI does on the same machine:

```whisker
import go cfg "github.com/aws/aws-sdk-go-v2/config"
import go "github.com/aws/aws-sdk-go-v2/service/sts"

conf := cfg.load_default_config()
client := sts.new_from_config(conf)

// A failure from the SDK is a result: `?` ends the program here, with the
// SDK's own words and exit status 1, when there are no credentials.
me := client.get_caller_identity({})?
print(me["account"])
print(me["arn"])
```

A Go function whose first parameter is a `context.Context` is given one that
expires thirty seconds after the call starts, and the function has to check it
to stop early. A Go function without a context parameter has no deadline, so a
call such as `http.get` can run for as long as Go lets it.
