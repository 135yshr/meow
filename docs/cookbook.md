# Meow Cookbook

Task-based recipes for common programming patterns in Meow. Each recipe is a complete, runnable `.nyan` program.

## 1. Read a File and Process Each Line

Files are Go's: `os.read_file` gives a `landing[string, string]`, and the text of
the file is a `string`.

```meow
nab go "os"

nyan text = os.read_file("input.txt")?
shred(trim(text), "\n") |=| lick(paw(line) {
  ">> " + line
}) |=| nya
```

With filtering (skip empty lines):

```meow
nab go "os"

shred(os.read_file("input.txt")?, "\n")
  |=| picky(paw(line) { len(line) > 0 })
  |=| lick(paw(line) { ">> " + line })
  |=| nya
```

## 2. HTTP GET Request with Error Handling

Go's `net/http` is reached with `nab go`. A request that could not be made is a
`tumbled`; a 404 is a response, so read the status.

```meow
nab go "net/http"
nab go "io"

pounce meow get(url string) landing[string, string] {
  nyan resp = http.get(url)?
  nyan body = io.read_all(resp.body)?
  nyan _ = resp.body.close()
  landed(body)
}

nya(settle(get("https://httpbin.org/get"), "{}"))
```

With custom headers, build the request and send it with a client:

```meow
nab go "net/http"

pounce meow get_with_token(url string) landing[int, string] {
  nyan req = http.new_request("GET", url, ())?
  req.header.set("Authorization", "Bearer token123")
  nyan resp = http.default_client.do(req)?
  landed(resp.status_code)
}
```

## 3. POST JSON Data

`encoding/json` writes a value as JSON text, and `http.post` sends it.

```meow
nab go "net/http"
nab go "strings"
nab go "encoding/json" tag j

pounce meow post(url string, data basket) landing[int, string] {
  nyan body = j.marshal(data)?
  nyan resp = http.post(url, "application/json", strings.new_reader(body))?
  nyan _ = resp.body.close()
  landed(resp.status_code)
}

nya(post("https://httpbin.org/post", {"name": "Nyantyu", "age": 3, "color": "orange"}))
```

## 4. Filter and Transform a List

Get the squares of even numbers:

```meow
nyan nums = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

nyan result = nums
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })

nya(result)   # => [4, 16, 36, 64, 100]
```

Sum of the transformed list:

```meow
nyan nums = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

nyan total = nums
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })
  |=| curl(0, paw(acc, x) { acc + x })

nya(total)   # => 220
```

## 5. Build Data Structures with Kitty

```meow
kitty Cat {
  name: string
  age: int
}

nyan cats = [
  Cat("Nyantyu", 3),
  Cat("Tyako", 5),
  Cat("Tyomusuke", 2)
]

# Print all cat names
prowl(cats, paw(c) { nya(c.name + " is " + voice(c.age) + " years old") })
```

Output:

```text
Nyantyu is 3 years old
Tyako is 5 years old
Tyomusuke is 2 years old
```

## 6. Recursive Fibonacci

```meow
meow fib(n int) int {
  sniff (n <= 1) {
    n
  } scratch {
    fib(n - 1) + fib(n - 2)
  }
}

prowl(pace(0, 10), paw(i) { nya(fib(i)) })
```

Output:

```text
0
1
1
2
3
5
8
13
21
34
```

## 7. Classify Values with Pattern Matching

```meow
meow classify_temp(celsius int) string {
  peek(celsius) {
    -50..0 => "freezing",
    1..15 => "cold",
    16..25 => "pleasant",
    26..35 => "warm",
    36..50 => "hot",
    _ => "extreme"
  }
}

nyan temps = [-10, 5, 20, 30, 42, 100]
prowl(temps, paw(t) { nya(voice(t) + " C => " + classify_temp(t)) })
```

Output:

```text
-10 C => freezing
5 C => cold
20 C => pleasant
30 C => warm
42 C => hot
100 C => extreme
```

## 8. Chain Operations with Pipes

Process data through a pipeline:

```meow
meow double(x int) int { x * 2 }
meow add_one(x int) int { x + 1 }

# Build a pipeline
[1, 2, 3]
  |=| lick(double)
  |=| lick(add_one)
  |=| nya
# => [3, 5, 7]
```

Read a file, process it, and display:

```meow
nab go "os"

shred(os.read_file("names.txt")?, "\n")
  |=| picky(paw(name) { len(name) > 0 })
  |=| lick(paw(name) { "Hello, " + name + "!" })
  |=| nya
```

## 9. Write Tests

### Basic test file (`math_test.nyan`)

```meow
nab "testing"

meow add(a int, b int) int {
  a + b
}

meow test_add() {
  expect(add(1, 2), 3, "1 + 2 = 3")
  expect(add(-1, 1), 0, "-1 + 1 = 0")
  expect(add(0, 0), 0, "0 + 0 = 0")
}

meow test_negative() {
  judge(add(-5, -3) == -8, "negative addition")
}
```

Run:

```bash
meow test math_test.nyan
```

### Output verification test

```meow
meow catwalk_greeting() {
  nya("Hello, Nyantyu!")
  nya("Welcome to Meow!")
  # Output:
  # Hello, Nyantyu!
  # Welcome to Meow!
}
```

### Testing error conditions

A failure is a value, so a test looks at it with `peek` or `settle`:

```meow
nab "testing"

meow safe_divide(a int, b int) landing[int, string] {
  sniff (b == 0) {
    tumbled("division by zero")
  } scratch {
    landed(a / b)
  }
}

meow test_division_error() {
  nyan why = peek(safe_divide(10, 0)) { landed(n) => "no error", tumbled(e) => e }
  expect(why, "division by zero", "division by zero is a failure")
}

meow test_division_success() {
  expect(settle(safe_divide(10, 2), -1), 5, "10 / 2 = 5")
}
```

A broken contract is not a value, so it is looked at with `betray`:

```meow
nab "testing"

meow half(n int) int
  beg n >= 0
{
  n / 2
}

meow test_half_refuses_a_negative() {
  expect(betray(paw() { half(0 - 1) }).clause, "n >= 0")
}
```

## 10. Type-Safe IDs with Collar

Prevent accidentally mixing different kinds of IDs:

```meow
collar UserId = int
collar ProductId = int

nyan user = UserId(1001)
nyan product = ProductId(2042)

nya(user)             # => UserId{value: 1001}
nya(product)          # => ProductId{value: 2042}
nya(user != product)  # => true — different collar types are never equal

# Extract the raw value when needed
nya("User #" + voice(user.value))   # => User #1001
```

Combine with kitty for rich domain models:

```meow
collar Email = string
collar Age = int

kitty User {
  name: string
  age: int
  email: string
}

nyan email = Email("nyantyu@meow.cat")
nyan age = Age(3)
nyan nyantyu = User("Nyantyu", age.value, email.value)
nya(nyantyu)
```

## 11. Readable Units with Breed

Use `breed` to add meaning without runtime cost:

```meow
breed Celsius = float
breed Fahrenheit = float

meow to_fahrenheit(c Celsius) Fahrenheit {
  c * 9.0 / 5.0 + 32.0
}

nyan boiling Celsius = 100.0
nya(voice(boiling) + " C = " + voice(to_fahrenheit(boiling)) + " F")
# => 100 C = 212 F
```

## 12. Find Maximum in a List (curl pattern)

```meow
meow find_max(nums litter) int {
  curl(tail(nums), settle(head(nums), 0), paw(max, x) {
    peek(x > max) {
      yarn => x,
      _ => max
    }
  })
}

nyan numbers = [3, 7, 1, 9, 4, 6, 2, 8, 5]
nya("Max:", find_max(numbers)) # => Max: 9
```

Find minimum using the same pattern:

```meow
meow find_min(nums litter) int {
  curl(tail(nums), settle(head(nums), 0), paw(min, x) {
    peek(x < min) {
      yarn => x,
      _ => min
    }
  })
}

nyan numbers = [3, 7, 1, 9, 4, 6, 2, 8, 5]
nya("Min:", find_min(numbers)) # => Min: 1
```

## 13. Error Recovery

A function that can fail returns a `landing[T, E]`, so the caller decides what to do with the failure. Handle it where you use it, with `peek`:

```meow
nab go "net/http"
nab go "io"

pounce meow fetch_data(url string) string {
  peek(http.get(url)) {
    landed(resp) => settle(io.read_all(resp.body), "[]"),
    tumbled(err) => {
      nya("Failed to fetch " + url + ":", err)
      "[]"
    }
  }
}

nyan data = fetch_data("https://api.example.com/cats")
nya(data)
```

Fall back to a default with `settle`:

```meow
meow risky_parse(input string) landing[string, string] {
  sniff (len(input) == 0) {
    tumbled("empty input")
  } scratch {
    landed(input)
  }
}

nya(settle(risky_parse(""), "default")) # => default
nya(settle(risky_parse("hi"), "default")) # => hi
```

Chained recovery:

```meow
nab go "os"

pounce meow get_config() string {
  peek(os.read_file("config.json")) {
    landed(text) => text,
    tumbled(err) => settle(os.read_file("config.default.json"), "{}")
  }
}
```

This tries `config.json` first, falls back to `config.default.json`, and finally returns `"{}"` if both fail.

## 14. Your Own Error Type

Say how a call can fail with a `kitty` of your own, and let `?` turn a failure of another kind into one of yours. Text that is read as a number gives a `hunt` (a number, or nothing), so `? f` supplies the reason:

```meow
kitty AgeError {
  NotNumber(text: string)
  OutOfRange(age: int)
}

meow parse_age(s string) landing[int, AgeError] {
  nyan n = chew_int(s) ? paw() { NotNumber(s) }
  sniff (n < 0 || n > 150) { tumbled(OutOfRange(n)) } scratch { landed(n) }
}

meow describe(r landing[int, AgeError]) string {
  peek(r) {
    landed(n) => "age " + voice(n),
    tumbled(NotNumber(t)) => "not a number: " + t,
    tumbled(OutOfRange(n)) => "out of range: " + voice(n)
  }
}

nya(describe(parse_age("12")))   # => age 12
nya(describe(parse_age("cat")))  # => not a number: cat
nya(describe(parse_age("200")))  # => out of range: 200
```

`peek` has to cover every variant, so adding a variant to `AgeError` makes the compiler point at each `peek` that has to learn about it.

## 15. Report Every Error, Not Just the First

`?` stops at the first failure. To validate several inputs and report all that are wrong, look at the results together. A `peek` over a tuple has an arm for each combination:

```meow
meow check_name(s string) landing[string, string] {
  sniff (s == "") { tumbled("name is empty") } scratch { landed(s) }
}

meow check_age(n int) landing[int, string] {
  sniff (n < 0) { tumbled("age is negative") } scratch { landed(n) }
}

meow register(name string, age int) string {
  peek((check_name(name), check_age(age))) {
    (landed(n), landed(a)) => n + " is " + voice(a),
    (tumbled(e), landed(_)) => e,
    (landed(_), tumbled(e)) => e,
    (tumbled(e1), tumbled(e2)) => e1 + " and " + e2
  }
}

nya(register("Tama", 3))   # => Tama is 3
nya(register("", -1))      # => name is empty and age is negative

# For a list of any length, sift splits the results into values and errors
nyan (ok, bad) = sift(lick(["a", "", "c", ""], check_name))
nya(len(ok), len(bad))   # => 2 2
```

## 16. Change One Field of a Record

A `kitty` is immutable. `{ u | f: v }` is a copy with some fields replaced:

```meow
kitty User {
  name: string
  age: int
}

meow birthday(u User) User {
  { u | age: u.age + 1 }
}

nyan tama = User("Tama", 20)
nyan older = birthday(birthday(tama))
nya(tama.age, older.age)   # => 20 22
```

## 17. Loop Without a Loop

Nothing can be reassigned, so a counter is an argument. A function whose last act is to call itself runs as a loop, in constant stack space:

```meow
meow sum_to(n int, acc int) int {
  sniff (n == 0) { acc } scratch { sum_to(n - 1, acc + n) }
}

nya(sum_to(1000000, 0))   # => 500000500000
```

A list is walked the same way, with a list pattern:

```meow
meow total(xs litter[int], acc int) int {
  peek(xs) {
    [] => acc,
    [x, ..rest] => total(rest, acc + x)
  }
}

nya(total([1, 2, 3, 4], 0))   # => 10
```

## 18. Build a Function from Functions

`>>` runs the left function first, then the right one:

```meow
meow double(x int) int { x * 2 }
meow add_one(x int) int { x + 1 }

nyan double_then_add = double >> add_one
nya(lick([1, 2, 3], double_then_add))   # => [3, 5, 7]
```

## 19. Read JSON into a Record

`json.unmarshal(text, _)` gives back a `mystery`: a basket, a litter or a scalar,
whatever the text held. A decoder reads it as a record, and when the text is not
what was expected, says where:

```meow
nab go "encoding/json"

kitty User { name: string, age: int, email: hunt[string] }

nyan user = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))

pounce meow load_user(text string) landing[User, string] {
  nyan v = json.unmarshal(text, _)?
  taste(user, v)
}

nya(load_user("{\"name\": \"Tama\", \"age\": 3}"))
# => landed(User{name: Tama, age: 3, email: missed})
nya(load_user("{\"name\": \"Tama\", \"age\": 3, \"email\": \"tama@example.com\"}"))
# => landed(User{name: Tama, age: 3, email: caught(tama@example.com)})
nya(load_user("{\"name\": \"Tama\", \"age\": \"three\"}"))
# => tumbled(at .age: expected int, found string)
nya(load_user("{\"age\": 3}"))
# => tumbled(at .name: missing field)
```

A list of users is `sniff_out("users", taste_litter(user))`, and a failure in
the third one says `at .users[2].age`. See [Decoders](stdlib.md#decoders).
