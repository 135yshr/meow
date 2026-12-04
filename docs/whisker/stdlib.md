# Whisker Standard Library Reference

This document describes Whisker's built-in functions and its standard library
packages. Built-in functions need no `import`; a package is imported by name,
as `import "file"`.

`nil` prints as `nil`, and an error prints its message, such as
`error: Division by zero`.

## Built-in Functions (no `import` required)

Built-in functions are [predeclared](spec.md#predeclared-identifiers): a
program may bind any of their names again, and the binding hides the builtin
for the rest of its scope. Named rather than called, a builtin is a function
value, and can be passed to `map` or piped into like any other.

### Output and errors

#### `print(args...)`

Print the values to standard output, separated by spaces, followed by a
newline. Answers with `nil`.

```whisker
print("Hello", 42, true)   // Hello 42 true
print([1, 2, 3])           // [1, 2, 3]
```

#### `fail(args...)`

Raise an error whose message is the arguments joined with spaces. It fails the
expression it is in, which `recover` can catch.

```whisker
fn divide(a int, b int) int {
  if b == 0 {
    fail("division by zero")
  }
  return a / b
}
print(recover(divide(1, 0), -1))   // -1
print(try(fn() { fail("bad value:", 42) }))   // error: bad value: 42
```

A typed function that ends in `fail` still needs a `return` on its other paths.

#### `try(fn)`

Call a function of no arguments. If it succeeds, answer with its result; if it
fails, answer with the error instead of failing. The error is then a handled
value, which can be printed, stored and passed along.

```whisker
fn divide(a int, b int) int {
  if b == 0 {
    fail("division by zero")
  }
  return a / b
}
let result = try(fn() { divide(10, 0) })
print(is_error(result))     // true
print(result)               // error: division by zero
print(try(fn() { divide(10, 2) }))   // 5
```

#### `is_error(v)`

Report whether a value is an error.

```whisker
print(is_error(try(fn() { fail("oops") })))   // true
print(is_error(42))                            // false
```

#### `exit([status])`

End the program with the given status, 0 to 255; 0 when none is given. Nothing
after it runs, and nothing can catch it. A status is how a program tells the
shell, cron job or CI step that started it what it found.

A status outside 0 to 255, or one that is not an int, is refused rather than
wrapped — a shell would see only the low eight bits, and `exit(256)` would read
as success. The program then carries on, and `exit` answers with an error that
`recover` can catch.

```whisker
print(recover(exit(300), "refused"))   // refused
exit(1)
```

In the playground there is no process to end, so the run stops where `exit` was
called and keeps whatever it printed.

### Lists

| Function | Meaning |
|----------|---------|
| `len(v)` | Length of a list (elements), string (bytes) or dict (entries); an error for anything else |
| `head(list)` | First element, or `nil` for an empty list |
| `tail(list)` | Everything after the first element; `[]` when there is nothing after it |
| `append(list, value)` | A new list with `value` added at the end |
| `map(list, fn)` | A new list of `fn` applied to each element |
| `filter(list, fn)` | The elements for which `fn` answers true |
| `reduce(list, init, fn)` | Fold the list into one value, from `init`; `fn` takes the accumulator and the element |
| `sort(list)` | A copy in ascending order; an error when the elements are not all one comparable kind |
| `reverse(list)` | A copy in the opposite order |

None of them changes the list it is given.

```whisker
let nums = [1, 2, 3, 4, 5]
print(len(nums), head(nums), tail(nums))           // 5 1 [2, 3, 4, 5]
print(head([]), tail([]))                          // nil []
print(append(nums, 6))                             // [1, 2, 3, 4, 5, 6]
print(map(nums, fn(x) { x * 2 }))                  // [2, 4, 6, 8, 10]
print(filter(nums, fn(x) { x % 2 == 0 }))          // [2, 4]
print(reduce(nums, 0, fn(acc, x) { acc + x }))     // 15
print(nums |> map(fn(x) { x * x }) |> reverse)     // [25, 16, 9, 4, 1]
print(sort(["pear", "apple"]))                     // [apple, pear]
print(recover(sort([1, "a"]), "mixed"))            // mixed
print(len("hello"), len({"a": 1, "b": 2}))         // 5 2
```

A list holding more than one kind of value has no order: there is no answer to
whether `1` comes before `"a"`, so `sort` fails rather than invent one.

### Strings

| Function | Meaning |
|----------|---------|
| `upper(s)` / `lower(s)` | Change case |
| `trim(s)` | Strip leading and trailing whitespace |
| `replace(s, old, new)` | Replace every `old` with `new`; an empty `old` is an error |
| `pad(s, width)` | Pad with spaces to `width` characters: on the right, or on the left when `width` is negative; a longer string is not cut |
| `contains(s, sub)` | Whether `s` contains `sub` |
| `index_of(s, sub)` | Character offset of the first `sub` in `s`, or `-1` |
| `split(s, sep)` | Split `s` around `sep`; `""` splits into characters |
| `join(list, sep)` | Join a list of strings with `sep` |
| `slice(s, start, end)` | Characters `start` up to, not including, `end` |

Positions count characters, not bytes, so text beyond ASCII behaves the way it
reads. In `slice`, a negative position counts back from the end, positions are
clamped to the string, and an inverted range gives `""`. Each of these is an
error when handed something other than the strings (and ints) it takes.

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
| `string(v)` | The value as it prints; a non-empty list of bytes becomes its text again |
| `to_bytes(s)` | The UTF-8 bytes of a string, as a list |
| `to_runes(s)` | The characters of a string, as a list of one-character strings |
| `round(x, places)` | `x` rounded to `places` decimal places (0 to 15), half away from zero; an int comes back unchanged |

Every conversion is the target type's name, as
[the specification](spec.md#conversions) describes: `int(x)`, `float(x)`,
`string(x)`, and the sized types `uint8(x)`, `int64(x)`, `float32(x)`. A
numeric type reads a string as a number, ignoring space around it, and text
that is not one is an error, which `recover` catches. Everything a program takes
from outside — the environment, a file, an HTTP body — arrives as text, so this
is how a number gets in.

```whisker
print(int("42") + 1)              // 43
print(recover(int("forty"), 0))   // 0
print(int(3.7), int(true))        // 3 1
print(float(42), float("3.5"))    // 42 3.5
print(string(7) + " lives")       // 7 lives
let big = 300
print(uint8(big))                 // 44
print(round(3.14159, 2))          // 3.14
print(round(2.5, 0))              // 3
```

The elements of a list from `to_bytes` are byte values, which nothing else
makes: a list written out as `[65]` holds an int. That is how `string` tells a
list of bytes from any other list and turns it back into its text. An empty
list is the exception, so `string(to_bytes(""))` is `"[]"`.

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
| `seed(values...)` | One entry of a fuzz corpus, or one example of a `prop_` function |

The assertions work anywhere, not only under `whisker test`. One that holds
answers with `nil`; one that fails answers with an error carrying its message,
which fails the enclosing test under `whisker test` and can be caught with
`recover` anywhere else.

```whisker
print(assert(1 == 1, "one is one"))              // nil
print(recover(assert(1 == 2, "nope"), "caught")) // caught
```

See [Test files](#test-files) under the `testing` package for how test files are run.

## Packages

A package is imported by name, and its members are reached through that name.
A name before the path renames it.

```whisker
import "file"
let lines = file.stalk("data.txt")
```

| Package | Members |
|---------|---------|
| [`file`](#file) | `file.snoop(path)` reads a whole file; `file.stalk(path)` reads its lines |
| [`http`](#http) | `http.pounce(url)` GET, `http.toss(url, body)` POST, `http.knead(url, body)` PUT, `http.swat(url)` DELETE, `http.prowl(url)` OPTIONS, `http.chase(method, url, ...)` any method with the whole response |
| [`env`](#env) | `env.hunt(name [, fallback])` reads a variable, `env.sniffed(name)` whether one is set, `env.haul()` the program's arguments, `env.prowl()` every variable's name |
| [`clock`](#clock) | `clock.now()` seconds, `clock.nanos()` nanoseconds, `clock.stamp()` RFC 3339 UTC, `clock.nap(ms)` pause |
| [`random`](#random) | `random.roll(n)` an int in `[0, n)`, `random.drift()` a float in `[0, 1)`, `random.pick(list)` an element, `random.tuft(n)` `n` random bytes as hex |
| [`json`](#json) | `json.unravel(text)` reads JSON, `json.wind(value)` writes it |
| [`testing`](#testing) | `testing.judge`, `testing.expect`, `testing.refuse`, `testing.run`, `testing.catwalk`, `testing.report` |

Package members are not available in the playground, which can load none of
them, and a `pure fn` cannot call one.

### file

`import "file"` reads files.

#### `file.snoop(path)`

Read the whole file as a string, with a trailing line break stripped. A file
that cannot be read is an error.

```whisker
import "file"

let content = file.snoop("data.txt")
print(content)
```

#### `file.stalk(path)`

Read the file as a list of strings, one per line. A line may be up to 1 MiB
long. A file that cannot be read is an error.

```whisker
import "file"

file.stalk("data.txt") |> map(fn(line) { "> " + line }) |> print
```

### http

`import "http"` makes HTTP requests.

The functions named after a verb — `pounce`, `toss`, `knead`, `swat`, `prowl` —
answer with the response body as a string, and with an error naming the status
when the response is 4xx or 5xx, so a failed request is recovered from like any
other error rather than mistaken for a successful one. To read a status code
instead of failing on it, use [`http.chase`](#httpchasemethod-url--body--options).

Requests time out after 10 seconds, and a response body may be up to 1 MiB.

#### Options

Every function takes an optional options dict as its last argument.

| Key | Type | Default | Meaning |
|-----|------|---------|---------|
| `"maxBodyBytes"` | int | 1048576 (1 MiB) | Largest response body accepted |
| `"headers"` | dict | (none) | Request headers, which replace the defaults of the same name |

```whisker
let opts = {
  "maxBodyBytes": 2097152,
  "headers": {
    "Authorization": "Bearer my_token",
    "Accept": "application/json"
  }
}
```

#### `http.pounce(url [, options])`

GET. Answers with the response body.

```whisker
import "http"

let body = http.pounce("https://httpbin.org/get")
let data = http.pounce("https://api.example.com/data", {
  "headers": {"Authorization": "Bearer token123"}
})
```

#### `http.toss(url, body [, options])`

POST. A dict body is sent as JSON with `Content-Type: application/json`; a
string body is sent as it is.

```whisker
import "http"

http.toss("https://httpbin.org/post", {"name": "Tama", "age": 3})
http.toss("https://httpbin.org/post", "raw data")
```

#### `http.knead(url, body [, options])`

PUT, with the same arguments as `toss`.

#### `http.swat(url [, options])`

DELETE.

#### `http.prowl(url [, options])`

OPTIONS.

#### `http.chase(method, url [, body [, options]])`

A request with any method (case does not matter), answering with the whole
response rather than its body: the verb functions say "give me the body, and
fail if it did not work", while `chase` says "tell me what happened", which is
what a health check needs. The body is a dict (sent as JSON), a string, or
`nil` for none; it comes before the options so the two cannot be confused.

| Key | Type | Meaning |
|-----|------|---------|
| `"status"` | int | HTTP status code |
| `"ok"` | bool | `true` when the status is 2xx |
| `"body"` | string | Response body |
| `"headers"` | dict | Response headers |

A status that is not 2xx is reported in the dict, not as an error; an error is
still the answer when the request could not be made at all.

```whisker
import "http"

let resp = http.chase("GET", "https://httpbin.org/status/401")
print(resp["status"])   // 401
print(resp["ok"])       // false

http.chase("POST", "https://httpbin.org/post", {"name": "Tama"})
http.chase("GET", "https://httpbin.org/get", nil, {
  "headers": {"Authorization": "Bearer my_token"}
})
```

### env

`import "env"` reads the process environment, so values that should not be
written down — tokens, endpoints that differ per deployment — reach a program
without a file.

#### `env.hunt(name [, fallback])`

Read a variable, as a string. An unset variable gives `fallback`, or `nil` when
there is none, so it can be told apart from one set to `""`. A `name` that is
not a non-empty string is an error.

```whisker
import "env"

let token = env.hunt("API_TOKEN")
if token == nil {
  fail("API_TOKEN is not set")
}
let level = env.hunt("LOG_LEVEL", "info")
```

#### `env.sniffed(name)`

Whether a variable is set, including when it is set to `""`.

```whisker
import "env"
print(env.sniffed("HOME"))   // true
```

#### `env.haul()`

The arguments the program was started with, as a list of strings, without the
program's own name. Everything after the `.wsk` file belongs to the program, so
`whisker run check.wsk -v` hands it `["-v"]`, as running the built binary with
`-v` does.

```whisker
import "env"

let given = env.haul()
if len(given) == 0 {
  print("usage: check <targets file>")
  exit(2)
}
let targets = head(given)
```

#### `env.prowl()`

The names of every variable, sorted. Only names: listing values would make it
too easy to print a secret by accident.

```whisker
import "env"
print(len(env.prowl()) > 0)   // true
```

### clock

`import "clock"` reads the wall clock and pauses. Times are plain ints and
strings, so they print, compare and serialize with what the language already
has.

| Member | Answers with |
|--------|--------------|
| `clock.now()` | whole seconds since the Unix epoch, as an int |
| `clock.nanos()` | nanoseconds since the Unix epoch, as an int |
| `clock.stamp()` | the current UTC time as an RFC 3339 string, such as `2025-08-15T14:00:00Z` |
| `clock.nap(ms)` | `nil`, after pausing for `ms` milliseconds |

`clock.nap` takes a non-negative int; a negative delay is an error rather than
zero, since it almost always means it was worked out wrongly.

```whisker
import "clock"

let start = clock.nanos()
clock.nap(250)
print(clock.nanos() - start >= 250000000)   // true
```

### random

`import "random"` makes random values. `roll`, `drift` and `pick` suit sampling
and jitter. `tuft` draws from a cryptographic source, because it exists to
label things, and a label that collides or can be predicted defeats its
purpose.

| Member | Answers with | An error when |
|--------|--------------|---------------|
| `random.roll(n)` | an int in `[0, n)` | `n` is not a positive int |
| `random.drift()` | a float in `[0, 1)` | — |
| `random.pick(list)` | an element of the list | it is not a list, or is empty |
| `random.tuft(n)` | `n` random bytes as `2n` lowercase hex characters | `n` is not 1 to 1024 |

```whisker
import "random"

print(random.roll(6) < 6)                  // true
print(random.pick(["Tama", "Mike"]) != "") // true
print(len(random.tuft(8)))                 // 16
```

### json

`import "json"` reads JSON text into values and writes it back, so a program
talking to an HTTP API can look inside a reply rather than search it as text.

#### `json.unravel(text)`

Read JSON. An object becomes a dict, an array a list, `null` is `nil`, and
strings, numbers and booleans are themselves. A whole number is an `int` and
any other number a `float`, so an id does not arrive as `42.0`; whole numbers
past the range of `int` are read as floats. Text that is not JSON is an error.

```whisker
import "json"

let doc = json.unravel("{\"hits\": [{\"marker\": \"m1\"}], \"count\": 1}")
print(doc["count"])            // 1
print(len(doc["hits"]))        // 1
for hit in doc["hits"] {
  print(hit["marker"])         // m1
}
print(recover(json.unravel("<html>"), "not json"))   // not json
```

#### `json.wind(value)`

Write a dict, list, string, number, bool or `nil` as JSON text. A value JSON
has no shape for — an error, a struct, a function — is an error.

```whisker
import "json"

print(json.wind({"a": 1, "b": [1, 2, 3]}))   // {"a":1,"b":[1,2,3]}
print(json.wind(nil))                        // null
print(json.wind(1.0))                        // 1
```

A round trip keeps what JSON has a shape for, with two exceptions: a dict's
keys come back sorted, and a whole `float` comes back an `int`, since JSON
writes `1.0` as `1`.

### testing

`import "testing"` gives the assertions under the package's name —
`testing.judge`, `testing.expect` and `testing.refuse` are `assert`,
`assert_eq` and `assert_not` — and three functions for running tests by hand.
A test file does not need it: `whisker test` runs a test file's functions by
their names.

#### Test files

A file named `foo_test.wsk` is a test file. `whisker test` reads `foo.wsk`
alongside it, and runs every function named by one of these prefixes:

- `test_*` takes no parameters, and fails when an error escapes it, such as a
  failed assertion.
- `catwalk_*` takes no parameters, and compares what it prints with the
  `// Output:` comment block written as the last lines of its body.
- `prop_*` is a property, run on generated inputs (see below).
- `fuzz_*` is run under `whisker test -fuzz` on inputs the Go fuzzer makes,
  starting from its `seed(...)` corpus.

Each `pure fn` in `foo.wsk` with an `ensures` contract is also tried on
generated inputs, and reported as `contract of <name>`; see
[Contracts](spec.md#contracts).

```whisker
fn add(a int, b int) int { a + b }

fn test_add() {
  assert_eq(add(1, 2), 3, "one and two")
}

fn catwalk_greeting() {
  print("Hello, Tama!")
  // Output:
  // Hello, Tama!
}

fn prop_add_commutative(a int, b int) {
  seed(3, 4)
  assert(a + b == b + a)
}
```

`whisker test` prints a line per test and a summary, and exits with status 1
if any failed:

```text
  PASS: test_add
  PASS: prop_add_commutative (100 cases)
  PASS: catwalk_greeting

All 3 tests passed!
```

or, on failure, `5 passed, 2 failed`.

#### Properties

A `prop_` function runs on 100 generated inputs, and an unhandled error fails
it. Every parameter needs a type annotation (`int`, `float`, `bool`, `string`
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

#### `seed(values...)`

Written as a statement directly in the body of a `fuzz_` function, `seed(...)`
adds one input to the corpus `whisker test -fuzz` starts from; its arguments
must be literals (an int, float, string or bool, a number optionally negative),
passed to the parameters in order. In a `prop_` function it adds one example,
run first and not counted, and its arguments may be any expression. A `seed`
nested in a block or used inside an expression is not collected, and anywhere
else `seed` collects nothing and answers with `nil`.

```whisker
fn fuzz_add_commutative(a int, b int) {
  seed(1, 2)
  seed(0, 0)
  assert_eq(a + b, b + a)
}
```

#### `testing.run(name, fn)`

Run a function of no arguments as a test called `name`, record whether it
passed, and answer with `true` or `false`. A `test_` function is run this way
for you.

#### `testing.catwalk(name, fn, expected)`

Run a function of no arguments, capture what it prints, and compare it with
`expected`; record the result and answer with `true` or `false`. A `catwalk_`
function is run this way for you.

#### `testing.report()`

Print the summary of the tests run so far, and exit with status 1 if any
failed.

```whisker
import "testing"

testing.run("addition", fn() {
  assert(1 + 1 == 2)
})
testing.catwalk("hello output", fn() {
  print("Hello, World!")
}, "Hello, World!\n")
testing.report()
```

prints

```text
  PASS: addition
  PASS: hello output

All 2 tests passed!
```

## Go packages

Any Go package can be imported with `import go "path"`, and its functions and
methods called with Whisker's spelling of their names; the specification's
[Importing a Go package](spec.md#importing-a-go-package) describes how values
cross between the two.

```whisker
import go "strings"
import go "strconv"

print(strings.repeat("ab", 3))              // ababab
print(recover(strconv.atoi("x"), "not a number"))   // not a number
```

A library reached this way needs no wrapper. The AWS SDK, for example, resolves
credentials and region through its own default chain — environment variables,
shared config files, SSO, instance metadata — so a program authenticates as
the AWS CLI does on the same machine:

```whisker
import go cfg "github.com/aws/aws-sdk-go-v2/config"
import go "github.com/aws/aws-sdk-go-v2/service/sts"

let conf = cfg.load_default_config()
let client = sts.new_from_config(conf)

let me = try(fn() { client.get_caller_identity({}) })
if is_error(me) {
  fail("not authenticated:", me)
}
print(me["account"])
print(me["arn"])
```

Each call into Go is given thirty seconds.
