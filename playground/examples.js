"use strict";

const MEOW_EXAMPLES = [
    {
        name: "Hello World",
        code: `nya("Hello, World!")`
    },
    {
        name: "Fibonacci",
        code: `meow fib(n int) int {
    sniff (n <= 1) {
        n
    } scratch {
        fib(n - 1) + fib(n - 2)
    }
}

prowl(pace(0, 11), paw(i) {
    nya(fib(i))
})`
    },
    {
        name: "FizzBuzz",
        code: `prowl(pace(1, 21), paw(i) {
    sniff (i % 15 == 0) {
        nya("FizzBuzz")
    } scratch {
        sniff (i % 3 == 0) {
            nya("Fizz")
        } scratch {
            sniff (i % 5 == 0) {
                nya("Buzz")
            } scratch {
                nya(i)
            }
        }
    }
})`
    },
    {
        name: "List Operations",
        code: `nyan xs = [1, 2, 3, 4, 5]
nya("Original:", xs)

nyan doubled = lick(xs, paw(x int) { x * 2 })
nya("Doubled:", doubled)

nyan evens = picky(xs, paw(x int) { x % 2 == 0 })
nya("Evens:", evens)

nyan sum = curl(xs, 0, paw(acc int, x int) { acc + x })
nya("Sum:", sum)

# Pipe operator
nyan result = xs |=| picky(paw(x int) { x > 2 }) |=| lick(paw(x int) { x * 10 })
nya("Piped:", result)`
    },
    {
        name: "Kitty & Functions",
        code: `kitty Nyantyu {
    name: string
    age: int
}

meow greet(c Nyantyu) string {
    "Meow! I am " + c.name
}

meow is_kitten(c Nyantyu) bool {
    c.age < 2
}

nyan tama = Nyantyu("Tama", 3)
nyan chibi = Nyantyu("Chibi", 1)

nya(greet(tama))
nya(tama |=| greet)
nya("Tama is kitten:", is_kitten(tama))
nya("Chibi is kitten:", chibi |=| is_kitten)`
    },
    {
        name: "Pattern Matching",
        code: `meow classify(n int) string {
    peek(n) {
        0 => "zero"
        1..9 => "single digit"
        10..99 => "double digit"
        _ => "big number"
    }
}

prowl(pace(0, 6), paw(i) {
    nyan n = i * 25
    nya(n, "is", classify(n))
})`
    },
    {
        name: "Sum Kitty (Variants)",
        code: `kitty Shape {
    Circle(radius: float)
    Rect(w: float, h: float)
    Dot
}

meow area(s Shape) float {
    peek(s) {
        Circle(r) => 3.14 * r * r
        Rect(w, h) => w * h
        Dot => 0.0
    }
}

kitty Option {
    Some(value)
    None
}

meow describe(o Option) string {
    peek(o) {
        Some(n) sniff (n > 10) => "big " + voice(n)
        Some(n) => "small " + voice(n)
        None => "nothing"
    }
}

nya(area(Rect(2.0, 4.0)))
nya(describe(Some(42)))
nya(describe(None))`
    },
    {
        name: "Error Handling",
        code: `# A function that may fail says so with landing[T, E]: landed holds the
# value, tumbled the reason.
meow divide(a int, b int) landing[int, string] {
    sniff (b == 0) {
        tumbled("division by zero")
    } scratch {
        landed(a / b)
    }
}

# peek takes the two apart
nyan result = peek(divide(10, 0)) {
    landed(v) => "value " + voice(v),
    tumbled(e) => "caught: " + e
}
nya("Result:", result)

# settle provides a fallback
nyan safe = settle(divide(10, 0), 42)
nya("Safe value:", safe)

# ? hands a tumbled on to the caller, and carries on with a landed
meow half_of_ratio(a int, b int) landing[int, string] {
    nyan q = divide(a, b)?
    landed(q / 2)
}
nya("landed:", settle(half_of_ratio(20, 2), 0))`
    },
    {
        name: "Collar (Newtype)",
        code: `collar UserId = int
collar Email = string

nyan id = UserId(42)
nyan email = Email("tama@meow.cat")

nya("User ID:", id.value)
nya("Email:", email.value)`
    },
    {
        name: "Pure Functions",
        code: `# Functions are pure by default: a function may only call other pure
# functions and side-effect-free builtins (len, lick, voice, ...).
# A function that has side effects is marked with pounce.

meow inc(a int) int {
    a + 1
}

# Pure functions may call other pure functions and pure builtins.
meow bump_all(xs litter) litter {
    lick(xs, paw(x int) { inc(x) })
}

meow area(width int, height int) int {
    width * height
}

# pounce marks a function that has side effects, such as printing.
pounce meow show(label string, value int) {
    nya(label, value)
}

nya("Bumped:", bump_all([1, 2, 3]))
show("Area:", area(4, 5))

# Uncomment to see the checker reject a call with side effects:
# meow noisy(a int) int {
#     nya(a)
#     a
# }`
    },
    {
        name: "Go Strings",
        code: `# nab go reaches a Go package. The playground can call these:
# strings, strconv, math, unicode, unicode/utf8, regexp,
# encoding/json and time. Anything else needs the meow command line.
nab go "strings"

# Go's ToUpper is written to_upper, the way Meow writes names.
nya(strings.to_upper("nyan"))
nya(strings.repeat("nya", 3))
nya(strings.split("a,b,c", ","))
nya(strings.contains("hairball", "air"))`
    },
    {
        name: "Go JSON",
        code: `# \`_\` in a call to Go marks the out-parameter: json.unmarshal(text, _)
# answers what Go wrote, as a landing: landed(value) or tumbled(error).
nab go "encoding/json"

pounce meow show_cat(text string) string {
    peek(json.unmarshal(text, _)) {
        landed(cat) => cat["name"] + " is " + voice(cat["age"]),
        tumbled(e) => "not JSON: " + e
    }
}

nya(show_cat("{\\"name\\": \\"Tama\\", \\"age\\": 3}"))
nya(show_cat("{\\"name\\": "))`
    }
];
