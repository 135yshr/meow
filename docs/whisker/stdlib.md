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

#### `exit([status])`

End the program with the given status, 0 to 255; 0 when none is given. Nothing
after it runs. A status is how a program tells the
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
| `find(list, fn)` | The first element for which `fn` answers `true` as an `Option`: `Some(element)`, or `None`; `fn` answers a `Bool`, and any other answer is a defect |
| `get(dict, key)` | The value under `key` as an `Option`: `Some(value)`, or `None` when the key is not there; indexing a key that is not there is a defect |
| `unwrapOr(opt, default)` | The value of `Some(value)`, or `default` for `None`; a defect for anything that is not an `Option` |
| `tail(list)` | Everything after the first element; `[]` when there is nothing after it |
| `append(list, value)` | A new list with `value` added at the end |
| `map(list, fn)` | A new list of `fn` applied to each element |
| `filter(list, fn)` | The elements for which `fn` answers `true`; `fn` answers a `Bool`, and any other answer is a defect |
| `fold(list, init, fn)` | Fold the list into one value, from `init`; `fn` takes the accumulator and the element |
| `range(start, end)` | The integers from `start` up to, but not including, `end`; `[]` when `end` is not above `start`; a defect when either is not an `Int` |
| `each(list, fn)` | Call `fn` on every element, in order, for what it does; it has side effects, and gives back `()` |
| `flatMap(list, fn)` | Map, then join: `fn` answers a list for each element and the lists are concatenated; a defect for anything else |
| `keys(dict)` | The keys of a dict, sorted; a defect for anything else |
| `sort(list)` | A copy in ascending order; a defect when the elements are not all one comparable kind |
| `reverse(list)` | A copy in the opposite order |
| `partition(results)` | A `List[Result[T, E]]` split into a tuple `(List[T], List[E])`: every `Ok` value and every `Err` error, each in the order it came; a defect for an element that is not a `Result` |

None of them changes the list it is given.

```whisker
nums := [1, 2, 3, 4, 5]
print(len(nums), head(nums), tail(nums))           // 5 Some(1) [2, 3, 4, 5]
print(head([]), tail([]))                          // None []
print(unwrapOr(head(nums), 0), unwrapOr(head([]), 0))   // 1 0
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
| `indexOf(s, sub)` | Character offset of the first `sub` in `s`, or `-1` |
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
print(indexOf("hello,world", "world"))   // 6
print(indexOf("hello,world", "dog"))     // -1
print(split("a,b,c", ","))                // [a, b, c]
print(split("abc", ""))                   // [a, b, c]
print(join(["a", "b", "c"], "-"))         // a-b-c
print(slice("hello,world", 0, 5))         // hello
print(slice("hello,world", -5, 11))       // world
print(slice("こんにちは", 1, 3))           // んに
```

### Conversions

The core has exactly seven conversions:

| Function | Meaning |
|----------|---------|
| `parseInt(s)` | `Option[Int]` from text, ignoring space around it |
| `parseFloat(s)` | `Option[Float]` from text, ignoring space around it |
| `toString(v)` | The value as it prints |
| `toFloat(n)` | A `Float` from an `Int` or a `UInt` |
| `truncate(x)` | An `Int` from a `Float`, dropping the fraction toward zero |
| `toUInt(n)` | `Option[UInt]` from an `Int`: `None` when `n` is negative |
| `toInt(u)` | `Option[Int]` from a `UInt`: `None` when `u` is more than the largest `Int`, 9223372036854775807 |

`int(v)`, `float(v)`, `string(v)`, `int(true)`, `toBytes`, `toRunes` and `round`
are not in Whisker, and each is a compile error that names what to write. A
finer conversion goes through a Go package in effect code (`utf8`, `math`,
`strconv`). Text that is not a number is `None`: pass it on with `?` (`parseInt(s) ? fn() { reason }`
in a function that returns a `Result`, `parseInt(s)?` in one that returns an `Option`)
or turn it into a value with `unwrapOr` or `match`. Everything a program takes
from outside, the environment, a file, an HTTP body, arrives as text, so this
is how a number gets in.

```whisker
print(unwrapOr(parseInt("42"), 0) + 1)   // 43
print(unwrapOr(parseInt("forty"), 0))    // 0
print(truncate(3.7), toFloat(2))         // 3 2
print(unwrapOr(parseFloat("3.5"), 0.0))  // 3.5
print(toString(7) + " lives")            // 7 lives
print(toUInt(5), toUInt(-5))             // Some(5) None
print(toInt(7u), toInt(18446744073709551615u))   // Some(7) None
```

### Tests

| Function | Meaning |
|----------|---------|
| `assert(cond [, msg])` | Fails unless `cond` holds |
| `assertEq(got, want [, msg])` | Fails unless `got` and `want` print the same (it compares printed forms, so `assertEq([1], "[1]")` holds) |
| `assertNot(cond [, msg])` | Fails if `cond` holds |
| `assertViolates(fn)` | Passes when calling `fn()` breaks a contract, and answers with the report of the violation (see below); fails when `fn` runs to the end or fails with an ordinary error |
| `seed(values...)` | One entry of a fuzz corpus, or one example of a `prop` function |

The assertions work anywhere, not only under `whisker test`. One that holds
answers with `()`; one that fails is not an error a program handles: it fails the
enclosing test under `whisker test`, and ends any other program with its message
and exit status 1. Nothing catches it.

```whisker
print(assert(1 == 1, "one is one"))              // ()
assert(1 == 2, "nope")                          // ends the program here: nope, status 1
```

`assertViolates` is the one place a program looks at a defect: a broken
contract is not an error, so nothing takes it, and a test of a
contract needs to see it happen. It answers with a value of five fields: `kind`
(`"requires"` or `"ensures"`), `function`, `clause` and `position` as strings,
and `values`, a dict from each name in the clause to the whole value it held.
Like `assert` it works anywhere, not only under `whisker test`, but a test is
where it belongs.

```whisker
v := assertViolates(fn() { clamp(1, 5, 2) })
print(v.kind)     // requires
print(v.clause)   // lo <= hi
print(v.values)   // {hi: 2, lo: 5}
```

See [Testing](#testing) for how test files are run.

## Decoders

A value of no known type, such as what `json.unmarshal(text, _)` gives back (a
`Dynamic`), is read by a **decoder**: a value of type `Decoder[T]` that says
which parts to read, and as what. Nothing is read until `decode` applies one,
and the answer is a `Result[T, String]`: `Ok` of what was read, or `Err` with
where the value was not what the decoder wanted. Every decoder is pure.

```whisker
import go "encoding/json"

type User struct { name String, age Int, email Option[String] }

user := decodeMap3(fn(n, a, e) { User(n, a, e) }, field("name", asString), field("age", asInt), optionalField("email", asString))

effect fn load(text String) Result[User, String] {
  v := json.unmarshal(text, _)?
  decode(user, v)
}

print(load("{\"name\": \"Tama\", \"age\": 3}"))       // Ok(User{name: Tama, age: 3, email: None})
print(load("{\"name\": \"Tama\", \"age\": \"3\"}"))     // Err(at .age: expected Int, found String)
```

A failure names where it happened, from the value that was decoded: `.name` for
a field, `[i]` for a list element counted from 0, and `the top` for the value
itself, as in `at .users[2].age: expected Int, found String`. A value that is
missing is `at .name: missing field`, a JSON `null` is written `null`, and a
value of the wrong kind to be read as a field or a list is `expected Dict,
found List`.

### The decoders for a type

`asInt`, `asFloat`, `asString` and `asBool` are decoders, not functions: they are
written without parentheses, and calling one is a compile error.

| Decoder | Type | Reads |
|---------|------|-------|
| `asInt` | `Decoder[Int]` | an `Int`; a `Float` too, when it is a whole number an `Int` can hold (JSON numbers are floats). `NaN`, infinity and out-of-range numbers fail |
| `asFloat` | `Decoder[Float]` | a `Float`, or an `Int` as a `Float` |
| `asString` | `Decoder[String]` | a `String` |
| `asBool` | `Decoder[Bool]` | a `Bool` |

### Reading a list, a dict and a field

| Function | Type | Reads |
|----------|------|-------|
| `asList(d)` | `Decoder[T] -> Decoder[List[T]]` | a list, each element with `d` |
| `asDict(d)` | `Decoder[T] -> Decoder[Dict[T]]` | a dict, each value with `d`; keys are visited in sorted order, so the failure reported is always the same |
| `field(name, d)` | `String, Decoder[T] -> Decoder[T]` | the field `name` of a dict, with `d`; a missing field fails |
| `optionalField(name, d)` | `String, Decoder[T] -> Decoder[Option[T]]` | the field `name`, as `Some(x)`, or `None` when it is missing or `null`; a field that is there and of the wrong type fails |

### Applying and combining

`map` and `flatMap` stay the list's; a decoder has names of its own.

| Function | Type | Meaning |
|----------|------|---------|
| `decode(d, v)` | `Decoder[T], Dynamic -> Result[T, String]` | apply `d` to `v` |
| `decodeMap(f, d)` | `(A -> T), Decoder[A] -> Decoder[T]` | read with `d`, then make a `T` with `f` |
| `decodeMap2(f, a, b)` .. `decodeMap8(f, a, ..., h)` | `(A, B, ... -> T), Decoder[A], Decoder[B], ... -> Decoder[T]` | read the same value with each decoder, and call `f` on what was read, in order. The leftmost failure is the one reported. The function comes first so a pipe can end in the decoders |
| `decodeAndThen(f, d)` | `(A -> Decoder[T]), Decoder[A] -> Decoder[T]` | read with `d`, then read the same value, at the same place, with the decoder `f` makes |
| `decodeSucceed(x)` | `T -> Decoder[T]` | read nothing and give `x` |
| `decodeFail(msg)` | `String -> Decoder[T]` | always fail, with `msg` and the place |
| `decodeOneOf(ds)` | `List[Decoder[T]] -> Decoder[T]` | the first decoder that reads; when none does, every failure, in order |

When `decodeOneOf` finds no decoder to read a value, its message lists each
failure: `none of 2 decoders matched: (1) at .id: expected Int, found String;
(2) at .id: expected String, found Float`. An empty list gives `none of 0
decoders matched`.

Handing a builtin the wrong kind of value, such as `decode(1, v)` or a function
for `decodeAndThen` that does not make a decoder, is a defect, as it is for any
builtin.

## Testing

`whisker test` runs the functions of a test file by their names, and the
assertions are built-in functions, so a test file needs no `import`.

### Test files

A file named `foo_test.wsk` is a test file. `whisker test` reads `foo.wsk`
alongside it, and runs every function named by one of these prefixes:

- `testXxx` takes no parameters, and fails when an assertion fails, when a `?`
  meets a failure, or when it ends at a defect.
- `exampleXxx` takes no parameters, and compares what it prints with the
  `// Output:` comment block written as the last lines of its body.
- `propXxx` is a property, run on generated inputs (see below).
- `fuzzXxx` is run under `whisker test -fuzz` on inputs the Go fuzzer makes,
  starting from its `seed(...)` corpus.

An `exampleXxx` function with no `// Output:` block is an error, and so is one
that takes parameters. A bare `//` line in the block is an empty line, and an
`// Output:` with nothing under it means the function prints nothing. Like Go's
`Example` functions, `exampleXxx` is the only prefix that compares output.

Each pure function in `foo.wsk` with an `ensures` contract is also tried on
generated inputs, and reported as `contract of <name>`; see
[Contracts](spec.md#contracts).

A test that ends at a broken contract (a defect, which nothing catches) fails,
and is reported with the report of the violation; the tests after it still run,
and the run ends with status 1 like any run with a failed test.

```whisker
fn add(a Int, b Int) Int { a + b }

fn testAdd() {
  assertEq(add(1, 2), 3, "one and two")
}

fn exampleGreeting() {
  print("Hello, Tama!")
  // Output:
  // Hello, Tama!
}

fn propOrderIsSymmetric(a Int, b Int) {
  seed(3, 4)
  assert((a < b) == (b > a))
}
```

`whisker test` prints a line per test and a summary, and exits with status 1
if any failed:

```text
  PASS: testAdd
  PASS: propOrderIsSymmetric (100 cases)
  PASS: exampleGreeting

All 3 tests passed!
```

or, on failure, `5 passed, 2 failed`.

### Properties

A `prop` function runs on 100 generated inputs, and an assertion that fails, an
unhandled `?` or a defect fails it. Every parameter needs a type annotation (`Int`, `UInt`, `Float`, `Bool`, `String`
or `list`) and there must be at least one. A failing input is shrunk, and the
report shows the shrunk input, the original and the seed:

```text
$ whisker test -seed 42 -prop-count 500 math_test.wsk
  FAIL: propSmall - falsified after 5 cases
    x = 10
    assertion failed: expected true
    original: x = 9223372036854775807
    seed: 42
```

`-seed <n>` replays a run, and `-prop-count <n>` changes the number of inputs.
A `seed(...)` example is worked out before the body runs, so it may not use a
parameter or a name the body binds at its top level. The specification's
[Property tests](spec.md#property-tests) gives the rules in full.

### `seed(values...)`

Written as a statement directly in the body of a `fuzz` function, `seed(...)`
adds one input to the corpus `whisker test -fuzz` starts from; its arguments
must be literals (an int, a `UInt` such as `7u`, a float, string or bool, an `Int` or a float optionally negative, never a `UInt`),
passed to the parameters in order. In a `prop` function it adds one example,
run first and not counted, and its arguments may be any expression. A `seed`
nested in a block or used inside an expression is not collected, and anywhere
else `seed` collects nothing and answers with `()`.

```whisker
fn fuzzAddCommutative(a Int, b Int) {
  seed(1, 2)
  seed(0, 0)
  assertEq(a + b, b + a)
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
print(match strconv.atoi("x") { Ok(n) => "a number", Err(why) => "not a number" })   // not a number
```

A package is called by the last element of its path (`os` for `"os"`). A name
written before the path renames it, which a path such as `"math/rand/v2"` is
glad of:

```whisker
import go rand "math/rand/v2"
print(rand.intN(1) == 0)           // true
```

Go's own capitalised spelling, `strings.ToUpper`, is a compile error that names
`strings.toUpper`. A Go function whose last result is an `error` gives a
`Result[T, String]` that holds `err.Error()`, to handle with `?` or `match` like any other;
a function that returns only an `error` gives a `Result[Unit, String]`.
The compiler reads the types of the packages a program imports, so a call made
wrongly, with the wrong number or kind of arguments, or a method the value does
not have, is a compile error rather than a defect (see
[Types](spec.md#importing-a-go-package) in the specification). A Go `uint`,
`uint64` or `uintptr` is a `UInt`: `strconv.formatUint(255u, 16)`, and a parameter of
that type takes a `UInt` and nothing else. Where a package's types cannot be read,
the call is checked when the program runs.

### Files, HTTP and JSON

Files, HTTP and JSON are Go's, here and in meow: `os`, `net/http` and
`encoding/json`, called in `effect` code. A `String` goes where Go wants a
`[]byte`, as its bytes, and a `[]byte` that Go hands back is the `String` it
spells.

```whisker
import go "os"

effect fn save(path String, text String) Result[Unit, String] {
  os.writeFile(path, text, 420)    // 420 is 0644, the permission bits
}
```

### The usual jobs

| To | Import | Write |
|----|--------|-------|
| Read a file | `os` | `os.readFile(path)`, which is the text of the file |
| Read a file's lines | `os`, `strings` | `strings.split(strings.trimSuffix(os.readFile(path), "\n"), "\n")` |
| Read an environment variable | `os` | `os.getenv(name)`, or `os.lookupEnv(name)` for the tuple `(value, isSet)` |
| Read the program's arguments | `os` | `tail(os.args)`, since the first element is the program itself |
| Tell the time | `time` | `time.now().unix()`, or `time.now().format(time.rfc3339)` |
| Wait | `time` | `time.sleep(100 * time.millisecond)` |
| Pick a random number | `math/rand/v2` | `rand.intN(n)` below `n`, `rand.float64()` below 1 |
| Write JSON | `encoding/json` | `json.marshal(value)`, which is the JSON text |
| Read JSON | `encoding/json` | `json.unmarshal(text, _)`, which is the dict or list the text spells (see [Reading JSON](#reading-json)) |
| Fetch a URL | `net/http`, `io` | `http.get(url)`, then `io.readAll(resp.body)`, which is the text of the body |

```whisker
import go "os"
import go "strings"

// cats.txt holds the lines Tama, Mike and Kuro.
names := strings.split(strings.trimSuffix(os.readFile("cats.txt")?, "\n"), "\n")
print(names)                                  // [Tama, Mike, Kuro]
print(match os.readFile("missing.txt") { Ok(b) => "read it", Err(why) => "no such file" })   // no such file
```

An HTTP reply is a record: its fields are read with a dot, and its body is held
by Go and read with `io.readAll`.

```whisker
import go "net/http"
import go "io"

resp := http.get("https://example.com/")?
print(resp.statusCode)                       // 200
page := io.readAll(resp.body)?
resp.body.close()
print(len(page) > 0)                          // true
```

### Reading JSON

Go's `json.unmarshal` writes what it reads into a place the caller made. A `_`
in that place's argument has the bridge make it and hand back what was written
(see [Out-parameters](spec.md#out-parameters-_)). An object is a `Dict`, an array a
`List`, and every number is a `Float`, as Go reads them. A text that is not JSON
is an `Err` holding Go's message. What it reads is a `Dynamic`, the type of a
value that is not known until the program runs; to read it into a struct and be
told where it does not fit, use a [decoder](#decoders).

```whisker
import go "encoding/json"

effect fn show(text String) String {
  match json.unmarshal(text, _) {
    Ok(cat) => cat["name"] + " has " + toString(len(cat["tags"])) + " tags",
    Err(why) => why
  }
}

print(show("{\"name\": \"Tama\", \"tags\": [\"calico\", \"loaf\"]}"))   // Tama has 2 tags
print(show("{\"name\": "))                                              // unexpected end of JSON input
```

### What a program cannot do

- **Use a Go type as a value.** `time.second` is a constant and can be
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
| `import "testing"` | nothing: `assert`, `assertEq` and `assertNot` need no import |

### A library, without a wrapper

A library reached this way needs no wrapper. The AWS SDK, for example, resolves
credentials and region through its own default chain — environment variables,
shared config files, SSO, instance metadata — so a program authenticates as
the AWS CLI does on the same machine:

```whisker
import go cfg "github.com/aws/aws-sdk-go-v2/config"
import go "github.com/aws/aws-sdk-go-v2/service/sts"

conf := cfg.loadDefaultConfig()?
client := sts.newFromConfig(conf)

// A failure from the SDK is a result: `?` ends the program here, with the
// SDK's own words and exit status 1, when there are no credentials.
me := client.getCallerIdentity({})?
print(me.account)
print(me.arn)
```

A Go function whose first parameter is a `context.Context` is given one that
expires thirty seconds after the call starts, and the function has to check it
to stop early. A Go function without a context parameter has no deadline, so a
call such as `http.get` can run for as long as Go lets it.
