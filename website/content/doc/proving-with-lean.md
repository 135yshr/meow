---
title: "Proving a Meow Function with Lean 4: From a Contract to a Finished Proof"
description: "Take a Meow function from a .nyan file to a Lean 4 proof: meow export lean writes the definition and a theorem for each vow, and bv_decide or omega closes it."
weight: 5
---

`meow verify` proves a contract with a solver, automatically, for the integers
and bools it understands. When a function is out of its reach, or the property
is more than a contract can say, write the function out as [Lean 4](https://lean-lang.org/)
and prove it there.

This guide takes one function from a Meow file to a finished proof. Whisker is
the same with `whisker` for `meow`, `effect fn` for `pounce meow`, and `requires` /
`ensures` / `result` for `beg` / `vow` / `prey`; the Lean file it writes says
`Whisker` where this one says `Meow`, in its first comment and its namespace.

## 1. Export

```meow
# abs.nyan
meow abs(x int) int
  beg x > 0 - 9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { 0 - x } scratch { x }
}
```

```bash
meow export lean abs.nyan -o Abs.lean
```

Without `-o` the Lean goes to standard output. What comes out:

```lean
namespace Meow

def abs (x : Int64) : Int64 :=
  if x < 0 then
    0 - x
  else
    x

theorem abs_ensures_1 (x : Int64) (h1 : x > 0 - 9223372036854775807) : abs x >= 0 := by sorry

end Meow
```

Every pure function (any function not marked `pounce`) becomes a `def`, each after the functions it calls. Every
`vow` becomes a theorem: the `beg` clauses are its hypotheses (`h1`, `h2`, ...) and
the `vow` is its conclusion. A litter is a Lean `List` and a tuple a product
(`Int64 × Bool`): a `peek` that takes them apart is a Lean `match` on the same
patterns (`[]`, `[a, b]`, `x :: rest`, `(a, b)`), and a tuple binding a
`let (a, b) := p`. A guard is tested in its arm, which falls back to a `match`
of the arms that could still be taken when it fails; an arm an earlier one
already covers is left out, as Lean refuses it. A `peek` on a parameter
matches the parameter itself, so recursion on the rest of a litter is
structural and Lean sees that it ends. A function that cannot be written (a
basket, a range inside a litter or tuple pattern, a parameter with no type) is
reported on standard error as
`skipped: f (reason)`, and so is any function that calls it. A function marked `pounce`
is left out too, and said so: it is reported as
`skipped: f (has side effects)`. The lines come in the order the
declarations appear in the file; the export fails only when there is nothing to
write at all, and then the lines are printed first.

## 2. Replace each `sorry` with a proof

A `sorry` is a promise to prove it later; Lean accepts the file with warnings
until you do. Put the proof in the same file. (A second file that imports this
one can state the theorem again under a name of its own, after `open Meow`
(`open Whisker` for a Whisker program), but the exported theorem keeps its
`sorry`.) For a fixed-width integer the tool to reach for is `bv_decide` (it turns
the statement into a bit-vector problem for a SAT solver) or `omega` for
arithmetic over unbounded `Int`. `bv_decide` lives in `Std`, so add its import
as the first line of the file (an import has to come before everything else,
`namespace Meow` included):

```lean
import Std.Tactic.BVDecide
```

```lean
theorem abs_ensures_1 (x : Int64) (h1 : x > 0 - 9223372036854775807) : abs x >= 0 := by
  unfold abs
  bv_decide
```

A theorem about a recursive function usually goes by induction, and Lean also
has to be shown that the recursion ends: the export writes an ordinary `def` and
leaves that to you, with a note at the top of the file. Use `termination_by` and
`decreasing_by`.

## 3. Where Lean and Meow differ

- **Overflow.** `Int64` and the other fixed-width types in Lean wrap around, as
  Meow's integers do, so a statement about them is a statement about Meow's.
  `meow verify` found the case that breaks `abs` without its `beg`; Lean needs
  the same `h1`.
- **Unsigned integers.** A `uint` is a Lean `Nat`, not `UInt64`: Lean's `UInt64`
  wraps around where a `uint` that overflows is a defect, and a `Nat` does not
  wrap at all. Each `uint` parameter `x` gets a hypothesis `x_lt : x < 2 ^ 64`
  in every theorem (a `uint` inside a tuple or `litter` parameter is bounded
  too: `p.1 < 2 ^ 64 ∧ p.2 < 2 ^ 64`, `∀ e ∈ xs, e < 2 ^ 64`), so the statement is about the values a `uint` can hold:

  ```lean
  def bucket (h : Nat) (n : Nat) : Nat := h % n

  theorem bucket_ensures_1 (h : Nat) (n : Nat) (h_lt : h < 2 ^ 64) (n_lt : n < 2 ^ 64) (h1 : n > 0) : bucket h n < n := by sorry
  ```

  The proof is over unbounded arithmetic, so `omega` and the `Nat` lemmas of Lean's
  library (`Nat.mod_lt` closes the theorem above) are the tools to reach for
  rather than `bv_decide`. A `Nat` agrees with the program wherever the program
  does not stop with a defect: `a - b` with `b > a` is `0` in Lean and a defect
  in Meow, and a sum past `2 ^ 64` is a larger number in Lean and a defect in
  Meow, so a theorem about them needs a hypothesis that rules those inputs out
  (`beg a >= b`).
- **Division by zero.** Dividing by zero is a defect in Meow: the program ends with a report. In Lean, `x / 0`
  is `0`. A proof about a function that divides does not cover a zero divisor,
  so add a hypothesis (`beg d != 0`) and prove that callers satisfy it. The
  exported file says so at the top whenever it contains a division.
- **Contracts at run time.** A contract is also checked every time the function
  runs. The theorem says it holds for every input; the check catches the day it
  does not. A clause that does not hold is a defect, not an error: nothing
  catches it, and the program ends with a `Yowl!` report and exit status 3.
- **What is not written.** Floats and strings are written as `Float` and `String`
  but the operators on them are the least tested part of the export: read the
  result before relying on it.

## Where to go next

- `meow verify` for a proof with no Lean at all.
- `meow test` tries each contract on generated inputs.
- The [contracts section of the spec](spec.md#contracts-beg-and-vow).
