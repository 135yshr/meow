---
title: "Guardrails for AI-Written Code: Reviewing Declarations with Whisker and Meow"
description: "How to have a person review only the declarations of AI-written code, while whisker check and meow check refuse what they cannot show: purity, contracts and Go imports."
weight: 6
---

An AI can write more code than a person can read. This guide shows how to have
a person review only the parts of a change that matter, and have the machine
refuse everything else. `whisker` and `meow` have the same commands. The
examples are in Whisker, and the last section gives the Meow spellings.

## The idea

A person reviews only the declarations:

- which functions are pure, meaning they have no `effect`. A pure function
  computes a value and does nothing else;
- each function's contract: the `requires` clauses it asks of its callers and
  the `ensures` clauses it promises about its result;
- the Go packages the program imports with `import go`, which is how it reaches
  anything outside itself.

The machine checks the rest, the bodies included. It is fail-closed: it accepts
a change only when it can show the change is sound, and it refuses what it
cannot show. A check that cannot reach a decision is a failure, not a pass.

## The commands

| Command | What it checks | Refuses |
|---|---|---|
| `whisker verify -strict [files]` | Each pure function is proved with the z3 solver. A function with a contract: no input that meets its `requires` breaks its `ensures`. A function with no contract: its divisions hold, and the `requires` of the functions it calls hold. `-strict` also checks purity strictly. | a counterexample; a function z3 could not decide; a function with a contract that cannot be translated, so it is not proved; a pure function that calls a value of unknown type or a method of a Go value; a value of unknown type, or an effect builtin, passed, bound, returned or stored where a pure function type, or a type holding one, is wanted |
| `whisker guard -since <rev> [files]` | Each file's declarations are compared with the ones it had at a git revision. | a `requires` or `ensures` clause removed or rewritten; a pure function made `effect`; a function with a contract removed or renamed; a Go import added |
| `whisker check [-since <rev>] [-timeout d] [files]` | Runs `verify -strict`, then `guard -since` when `-since` is given, on the same files. Both always run, so every problem is shown. | whatever either of the two refuses; the exit status is 1 |

`verify` needs `z3` on the `PATH`. Without it, `verify` and `check` fail and
say how to install it.

## An example

Save this as `abs.wsk` and commit it:

```whisker
fn abs(x Int) Int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { -x } else { x }
}
```

```text
$ whisker check abs.wsk
proved: abs
All checks passed
```

The proof says the body meets the `ensures` for every input the `requires`
allows. It does not say the contract is the right one. Whether `result >= 0` is
the promise you want is for the reviewer to decide.

Now suppose a change removes the `ensures` line:

```text
$ whisker check -since HEAD abs.wsk
proved: abs
abs.wsk: abs: ensures removed or changed: result >= 0
error: guard found declarations that were loosened since HEAD, a person should review them
error: check refused this change
```

`verify` passes, because a function with no `ensures` has nothing left to
break. `guard` is what catches the removal. The same check refuses a pure
function made `effect` (`abs.wsk: abs: was pure, now effect`) and a Go import
added (`abs.wsk: go import added: "os"`).

## What a review reads

For a change, a person reads:

1. the `guard` lines. Each one is a loosening and needs a reason;
2. the `fn` lines of new or changed functions, to see whether they are `effect`;
3. the `requires` and `ensures` clauses of new or changed functions, to see
   whether they are the promises wanted;
4. the `import go` lines.

## What it does not catch yet

- **A function without a contract has no result proved.** Under `-strict` its
  divisions and the `requires` of the functions it calls are proved, but nothing
  is shown about its result, since there is no `ensures`. If it is outside what
  can be translated, it is reported as skipped and does not fail the check.
  A function that calls it is not proved, though: it rests on code that was not
  checked, so it is reported as unknown and fails.
- **`guard` compares clauses as text.** A rewritten clause is reported whether
  it is stronger or weaker, because the tool cannot tell them apart. A person
  decides on each line, so some reports are harmless.
- **`verify` skips what it cannot translate:** recursion other than on the rest
  of a list, floats, strings, lists of tuples and dicts. Without `-strict`, a
  skip leaves the exit status alone. With `-strict`, which `check` uses, a skipped
  function with a contract is a failure, so a file with one does not pass; a
  skipped function with no contract is only reported. For those functions,
  `whisker export lean` writes the function out for a proof in Lean (see
  [Proving with Lean](proving-with-lean.md) for Meow).
- **Integer overflow is not yet a side condition.** Integers wrap around in the
  solver, so a proof holds for the inputs where nothing overflows.
- **With no arguments, only the current directory is read.** `verify` and
  `check` look at the `.wsk` files in the directory they run in. Pass `./...` to
  include subdirectories.

## Setting it up

### In CI

Run `check` on each pull request, comparing with the base branch. The job needs
the history, so `fetch-depth` must be `0`:

```yaml
name: guardrails
on: pull_request

jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v6
        with:
          go-version: "1.27"
      - name: Install z3
        run: sudo apt-get update && sudo apt-get install -y z3
      - name: Install whisker
        run: go install github.com/135yshr/meow/cmd/whisker@latest
      - name: Check
        run: whisker check -since origin/main ./...
```

`check` and `guard` are in v0.61.0 and later, and the strict checks this guide
describes are complete in v0.62.0. To pin a version, write it in place of
`latest` (`@v0.62.1`).

### As an agent hook

In `.claude/settings.json`, run `check` when the agent stops. It compares the
working tree with `HEAD`, so changes not yet committed are checked too:

```json
{
  "hooks": {
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "whisker check -since HEAD ./... || exit 2"
          }
        ]
      }
    ]
  }
}
```

`|| exit 2` turns a refusal into status 2, which Claude Code passes back to the
agent as the reason to continue. Without it, the refusal only shows the person.

`whisker` must be on the `PATH` where the hook runs. Add the hook only to a
project that has `.wsk` files: with none under the directory, `check` refuses,
and the agent cannot finish.

## Meow

`meow check`, `meow verify` and `meow guard` take the same arguments. The
spellings differ:

| Whisker | Meow |
|---|---|
| `fn` | `meow` |
| `effect fn` | `pounce meow` |
| `requires` | `beg` |
| `ensures` | `vow` |
| `result` | `prey` |
| `import go "os"` | `nab go "os"` |
| `Int` | `int` |

The same function in Meow:

```meow
meow abs(x int) int
  beg x > -9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { 0 - x } scratch { x }
}
```
