# Whisker 関数型リデザイン — Step 1（現状分析）/ Step 2（新仕様案）

> 注記: Whisker はその後 meow から分かれ、[135yshr/whisker-site](https://github.com/135yshr/whisker-site) で別に管理されている。この文書は meow と Whisker が 1 つのコンパイラを共有していた時期の設計記録として残しており、文中の `pkg/whisker` や `docs/whisker/` はこのリポジトリにはもうない。
>
> ステータス: **実装済み**（v0.59.2 で確認）。Phase P1〜P8 と、その後の決定事項はすべて実装されている。
> この文書は設計と実装の記録であり、仕様の正は `docs/spec.md`（meow）と `docs/whisker/spec.md`（Whisker）である。
> §0〜§2 は v0.42.0（`baaffab`）時点の提案をそのまま残している。現行と食い違う箇所は、末尾の「最初の実装後の決定事項」が優先する。
> 現在も残っている制限は、末尾の「先送りしたもの」にある。「既知の制限と先送り項目」は P1〜P8 実装時点の記録で、現行仕様と合わない項目を含む。

---

## 0. 前提の整理

- リポジトリは **meow**（`.nyan`、猫語キーワード）と **Whisker**（`.wsk`、`fn` / `|>` / `match`）の **2 方言** を持つ。
  方言ごとに異なるのは字句解析とパーサ（`pkg/whisker/parser.go`、`pkg/parser/parser.go`）だけで、
  **AST・checker・codegen・interpreter・runtime は共有**（`docs/dialects.md`）。
- 依頼文の `fn`・`|>`・`import go`・`.wsk` は Whisker の構文なので、本案は **Whisker 方言** を対象にする。
  meow 方言にも同じ規則を適用する（§2.10 の決定事項 1）。
- 依頼にある「`for` を Go 由来」「ビット幅整数」は Whisker にのみ存在する（sized 整数は Whisker 専用）。

---

# Step 1 — 現状分析

## 1.1 構成（関係するパッケージ）

| 層 | パッケージ | 規模 | 備考 |
|---|---|---|---|
| トークン | `pkg/token` | — | 中立名（`FOR`, `BREAK`, `CONTINUE` …）。stringer 生成 |
| 方言表 | `pkg/dialect/whisker.go` | — | 予約語 11 語、builtin 名の対応、terms |
| パーサ | `pkg/whisker/parser.go` | 1,427 行 | Whisker 専用パーサ |
| AST | `pkg/ast` | 853 行 | 両方言共有 |
| 型 | `pkg/types` (+`sized.go`) | 421 行 | `AnyType` による漸進的型付け |
| checker | `pkg/checker` | 3,306 行 + `match.go` 451 行 | 純粋性・網羅性・末尾呼び出し検出 |
| codegen | `pkg/codegen` | 2,912 行 | typed（ネイティブ Go）と boxed（`meow.Value`）の 2 系統 |
| interpreter | `pkg/interpreter` | 1,520 行 | WASM playground 用。semantics 変更は両方に反映が必要 |
| builtins | `pkg/builtins` | — | `Purity` 付きの単一テーブル |
| 周辺 | formatter / linter / mutation / verify / leanexport | — | `RangeStmt` / `WhileStmt` を参照 |

ソース資産: `.wsk` 30 ファイル（`examples/whisker`, `testdata/whisker`）、`.nyan` 126 ファイル。

## 1.2 Whisker の現行予約語・型

- 予約語（11）: `let`（拒否専用）`fn` `return` `if` `else` **`for` `break` `continue`** `match` `type` `import`
- 文脈語: `struct` `interface` **`pure`** `catch` `requires` `ensures` `result` **`in`** `go`
- 事前宣言型: `int` **`int8 int16 int32 int64 uint uint8 uint16 uint32 uint64`** `float` **`float32`** `float64` **`byte rune`** `bool` `string` `error` `list` `dict`
- 事前宣言値: `true` `false` **`nil`**

## 1.3 方針との衝突箇所リスト

凡例 — 🔴 方針と正面衝突／🟡 部分的に実現済み・要拡張／🟢 既に方針どおり

| # | 方針 | 状態 | 現状と該当箇所 |
|---|---|---|---|
| 1 | `for`/`break`/`continue` 廃止 | 🔴 | token `FOR`/`BREAK`/`CONTINUE`、`dialect/whisker.go` keywords、`whisker/parser.go:251-260`（文の分岐）・`:622 parseForStmt`、AST `RangeStmt`(ast.go:642) `WhileStmt`(:672) `BoltStmt`(:686) `SlinkStmt`(:696)、checker `enterLoop/leaveLoops`(:192)・`checkRangeStmt`(:1857)・`checkWhileStmt`(:2827)・`checkLoopJump`(:2847)、codegen `genRange`(:1928)・`genTypedRange`(:1083)・`genElementRange*`、interpreter `execRange`(:383)・`execWhile`(:1434)、runtime `rangeseq.go`、linter 5 ルール・mutation・verify・leanexport・formatter が参照。`.wsk` では `fibonacci` `fizzbuzz` `sum` の 3 本が使用 |
| 2 | 再代入・破壊的変更の禁止 | 🟢 | **既に不変**。`x = v` は parser(`parseAssign` :312)と checker(:1220)でエラー。添字代入・フィールド代入は構文として存在しない（`xs[0] = 1` は parse error を確認済み）。`append`/`sort`/`reverse` はコピーを返す。残課題は Go ブリッジ越しの値（「reading」意味論で既に隔離済み）と `for cond` の存在意義のみ |
| 3 | sized 数値型・ラップアラウンド廃止 | 🔴 | `types/sized.go`・`checker/sized.go`・`codegen/sized.go`・`runtime/meowrt/sized.go`、`types.ByteType`（21 参照）、`leanexport`、`codegen/prop.go`、`formatter/migrate.go`。仕様 `spec.md`「Integers」節が **ラップアラウンドを明記**（`uint8 255 + 1 == 0`）し、縮小変換は下位ビット保持。`.wsk` 5 本が使用（`integers.wsk`, `conversions.wsk` 等） |
| 4 | `import go` の無制限呼び出し制限 | 🟡 | 制限は `pure fn` の中だけ（`checker.importPackageMember` :1539）。純粋性がオプトインなので、**既定の `fn` からは自由に呼べる**。Go 由来の値は動的（`AnyType`）でシグネチャを持たない |
| 5 | すべてを式に | 🔴 | `if` は文のみ（`IfStmt`, ast.go:615）。`x := if c {1} else {2}` は `unexpected if`。ブロックは式ではない。暗黙 return は「本体が式 1 つ」の場合のみ。`match` は式だが、網羅しない非直和 `match` は `nil` を返す |
| 6 | デフォルト純粋・副作用の隔離 | 🔴 | 純粋性はオプトイン（文脈語 `pure`, parser.go:268 → `FuncStmt.Pure` → checker `pureFuncs`/`checkPurity` :1396-1610）。**関数型に効果の情報がない**ため、`fn(int) int` 型の引数に副作用関数を渡せる（静的に追えない）。さらに「`pure fn` は失敗できない」(:1275) という規則があり、v0.42 の「失敗は値」方針と矛盾 |
| 7 | ADT 網羅性検査 | 🟡 | 直和型については実装済み（`checker/match.go`）。網羅していれば `_` は不要。**非直和の subject（int, string 等）では網羅を要求せず、漏れは実行時 `nil`** |
| 8 | 非破壊アップデート構文 | 🔴 | なし（`{ p \| age: 2 }` は parse error を確認）。構築は位置引数 `P("a", 1)` のみ |
| 9 | ジェネリクス | 🔴 | 型変数なし。`list`/`dict` は要素型を書けない（推論のみ）。`Option` はユーザーが毎回 `type Option struct { Some(value) None }` を定義し、フィールドは型なし（= any） |
| 10 | `>>` 合成・標準 HOF | 🟡 | `\|>` はあり。`>>`/`<<` は字句すら無い。`map` `filter` `reduce` はあるが `fold`/`flat_map` は無い |
| 11 | 末尾再帰最適化 | 🟡 | **自己末尾呼び出しの loop 化は既に実装済み**（checker `markTailCalls`、codegen `genTailLoop` :871、interpreter `tailCallSignal`）。ただし対象は `return f(...)` 文のみ。**`match` アームや式の末尾位置は対象外**（`count` を `match` で書くと loop 化されないことを transpile で確認）。契約付き関数も除外。相互再帰は非対応 |
| 12 | （付随）`nil` と truthiness | 🔴 | `nil` が値として存在、`head([])` は `nil`、型不明な条件は truthiness 評価。関数型言語としては `unit` / `Option` で置き換えるべき |
| 13 | （付随）meow 方言との共有 | ⚠️ | AST/checker/codegen/interpreter を共有するため、ノード削除は meow（`.nyan` 126 本中 26 本がループ使用）にも及ぶ。meow も同じ規則に移行する（§2.10 決定 1）。 |

### 所見

- **不変性（#2）と網羅性（#7 の直和部分）、TCO の基盤（#11）は既にある**。ゼロから作るものではない。
- 本質的に大きいのは **(a) 式指向化、(b) 効果の型への組み込み、(c) ジェネリクス** の 3 つ。いずれも checker の型表現（`types.FuncType` 等）に手を入れる必要がある。
- 削除系（#1, #3）は機械的だが、周辺ツール（linter/mutation/verify/leanexport/formatter）への波及が広い。

---

# Step 2 — 新仕様案（Whisker 2）

## 2.1 予約語

以下は Whisker の綴り。meow も同じ規則に従い、対応する猫語キーワードで綴る（`effect` は `pounce`）。

```ebnf
keyword = "fn" | "if" | "else" | "match" | "type" | "import" | "let" .
```

| 変更 | 語 | 理由 |
|---|---|---|
| 削除 | `for` `break` `continue` | 反復は再帰と HOF に一本化 |
| 削除（段階的） | `return` | 本体はブロック式。早期脱出は `if`/`match`/`?` で書く。Phase 1 で非推奨、Phase 2 で削除済み（コンパイルエラー。§2.10 決定 3、§2.11 P8） |
| 維持 | `let` | 既存どおり「`x := ...` を書け」と指摘するためだけの予約 |

文脈語: `struct` `interface` `catch` `requires` `ensures` `result` `go` に加え **`effect`**（`fn` の直前でのみ意味を持つ）。
**meow 方言では `effect` を猫語キーワード `pounce` と綴る**（予約語。`pounce meow f() { ... }`）。`purr`/`bolt`/`slink` と `trill` も meow から削除する（§2.10）。
`pure` と `in` は廃止（`pure fn` は「`effect` を外せ／不要」と案内するエラーに、`whisker fmt` で自動除去）。

## 2.2 文法（EBNF・変更点中心）

```ebnf
Program    = { TopItem newline } .
TopItem    = ImportDecl | TypeDecl | FuncDecl | MethodDecl | Binding | Expr .
             (* トップレベルは暗黙の effect 文脈 = Go の main *)

ImportDecl = "import" "go" [ identifier ] string_lit .

(* ---- 型宣言（型パラメータ追加） ---- *)
TypeDecl   = "type" TypeName [ TypeParams ]
             ( "=" Type | Type | "struct" StructBody | "interface" IfaceBody ) .
TypeParams = "[" TypeParam { "," TypeParam } "]" .
TypeParam  = TypeName [ Constraint ] .
Constraint = "comparable" | "ordered" .          (* 当面この 2 つのみ *)
StructBody = "{" ( { Field sep } | { Variant sep } ) "}" .
Variant    = TypeName [ "(" Field { "," Field } ")" ] .
Field      = identifier Type .                   (* フィールド型は必須化 *)

(* ---- 関数 ---- *)
FuncDecl   = [ "effect" ] "fn" identifier [ TypeParams ]
             "(" [ Params ] ")" [ ResultType ] { Contract } Block .
MethodDecl = [ "effect" ] "fn" "(" identifier Type ")" identifier
             "(" [ Params ] ")" [ ResultType ] { Contract } Block .
Lambda     = [ "effect" ] "fn" "(" [ LParams ] ")" [ ResultType ] Block .
Contract   = ( "requires" | "ensures" ) Expr .

(* ---- ブロック = 式 ---- *)
Block      = "{" { BlockItem newline } [ Expr ] "}" .
BlockItem  = Binding | FuncDecl | Expr .         (* 末尾以外の Expr は unit 型でなければならない *)
Binding    = identifier [ Type ] ":=" Expr .

(* ---- 式 ---- *)
Expr       = CatchExpr .
CatchExpr  = OrExpr [ "catch" ( Expr | identifier Block ) ] .
...（|| && == < の各段は現行どおり）
ComposeExpr= PipeExpr { ( ">>" | "<<" ) PipeExpr } .
PipeExpr   = AddExpr { "|>" AddExpr } .
Primary    = Literal | identifier | "(" Expr ")" | "(" ")"
           | IfExpr | MatchExpr | Lambda | ListLit | DictLit | UpdateExpr
           | Primary ( Call | Index | Member | "?" ) .
IfExpr     = "if" Expr Block [ "else" ( IfExpr | Block ) ] .
MatchExpr  = "match" Expr "{" MatchArm { sep MatchArm } "}" .
MatchArm   = Pattern [ "if" Expr ] "=>" ( Block | Expr ) .
UpdateExpr = "{" Expr "|" FieldInit { "," FieldInit } "}" .
FieldInit  = identifier ":" Expr .
DictLit    = "{" [ string_lit ":" Expr { "," string_lit ":" Expr } ] "}" .

(* ---- 型 ---- *)
Type       = TypeName [ "[" Type { "," Type } "]" ] | FuncType | "(" ")" .   (* "()" は unit の別表記 *)
FuncType   = [ "effect" ] "fn" "(" [ Type { "," Type } ] ")" [ ResultType ] .
ResultType = Type [ "|" "error" ] .
```

**構文上の曖昧さの解決**

- `{` が式位置に来たとき: 次が `}` または `string_lit ":"` → `DictLit`、それ以外は `Expr` を読み `|` が続けば `UpdateExpr`。
  単独のブロック式は **本体位置**（関数・ラムダ・`if`/`else`・`match` アームの `=>` 直後）にのみ現れる。
  `match` アームで辞書リテラルを返す場合は `( {...} )` と括弧で包む。
- 型パラメータ `[` は宣言位置（`fn name[`、`type Name[`）と型位置にしか現れないので、添字 `xs[i]` と衝突しない。
  明示的な型適用 `f[int](x)` は **導入しない**（呼び出し時に推論）。
- `>>` は現在どの字句にも使われていないので新トークン `COMPOSE_R`/`COMPOSE_L` を追加するだけで済む（型位置にも `>` は現れない）。
- `|` は現行どおり型位置の `T | error` と、`UpdateExpr` の区切りの 2 箇所のみ。

## 2.3 型システム

### 基本型（型名は現行どおり小文字）

組み込み型の名前は小文字のまま（`int` `float` `bool` `string` `error` `list` `dict`、新設の `unit`）。ジェネリックな形は `list[T]` / `dict[V]`。ユーザー宣言型と型パラメータは PascalCase（`Option[T]`、`Result[T, E]`）。

| 型 | 意味 | 現行からの変更 |
|---|---|---|
| `int` | 64bit 符号付き。**オーバーフローは defect**（終了コード 3）。ラップアラウンドしない | 名前は同じ（`int8`…`uint64`, `uint`, `byte`, `rune` は削除） |
| `float` | IEEE 754 binary64 | 名前は同じ（`float32` と `float64` は削除） |
| `bool` / `string` | 現行どおり | なし |
| `unit` | 値 `()` を 1 つだけ持つ。`print` などの戻り値 | （新設。`nil` を置き換える） |
| `list[T]` / `dict[V]` | 不変リスト / 文字列キーの不変辞書 | 要素型を書けるようになる |
| `error` | 失敗値 | なし |
| `fn(A) B` / `effect fn(A) B` | 純粋関数型 / 効果付き関数型 | 効果の区別を追加（meow では `pounce meow`） |

- 型名と変換関数（`int(v)` `float(v)` `string(v)`）は同じ綴りのまま共存する（現行どおり型と関数の名前空間が分離される）。
- `int` 演算: `+ - *` はチェック付き（`math/bits` 相当）。`/` `%` はゼロ除算・`MinInt / -1` が defect。整数リテラルは `int` の範囲に収まらなければコンパイルエラー。
- `int` と `float` は混ぜない（現行どおり）。変換は `float(n)` / `int(x)`（切り捨て）。
- Go FFI から `int` に収まらない値が返った場合は現行の「opaque として保持」を維持。
- `to_bytes(s)` は `list[int]`（0–255）を返す。`byte` 型は持たない。

### `nil` と truthiness の廃止

- `nil` は廃止。「値がない」は `Option[T]`、「意味のある値を返さない」は `unit`。
- 条件式（`if`・ガード・`&&` `||` `!`）は `bool` のみ。型不明（漸進型）の値が実行時に `bool` でなければ defect。
- `head(xs)` は `Option[T]` を返す。`match` が実行時にどのアームにも当たらないことはない（§2.5）。

### ジェネリクス（パラメトリック多相）

```whisker
type Option[T] struct {
  Some(value T)
  None
}

type Pair[A, B] struct { first A, second B }

fn mapOption[A, B](o Option[A], f fn(A) B) Option[B] {
  match o {
    Some(x) => Some(f(x)),
    None    => None,
  }
}

fn maxOf[T ordered](a T, b T) T { if a > b { a } else { b } }
```

- 型引数は **呼び出し位置で局所的に単一化** して推論する（HM の完全な let 多相ではなく、Go と同程度）。
- 型パラメータで使える演算: なし（既定）／`comparable` で `==` `!=`／`ordered` で比較演算子も。
- メソッドは新たな型パラメータを導入できない（Go のジェネリクス制約に合わせる。必要なら自由関数で書く）。
- 漸進型との関係: 注釈のない束縛・ラムダ引数は従来どおり推論、推論できなければ `Any`（内部型）。
  ジェネリック関数に `Any` を渡すと型変数は `Any` に具体化され、boxed 版が使われる。

### 失敗の型: `T | error` と `Result[T, E]` の統一

```whisker
type Result[T, E] struct {
  Ok(value T)
  Err(Error E)
}
```

- `T | error` は **`Result[T, error]` の糖衣構文** と定義し直す。`?` と `catch` は任意の `Result[T, E]` に使える
  （`?` は呼び出し元の `E` と一致する必要がある）。
- `Ok(v)` / `Err(e)` で `match` できる。失敗は値なので **純粋関数も `T | error` を返せる**（現行の「pure fn は失敗できない」規則を撤廃）。
- `err("msg")` は `error` 値を作るだけの **純粋** 関数になる。

### 効果（副作用）

| 対象 | 規則 |
|---|---|
| `fn` | **既定で純粋**。効果付き関数・効果付き builtin・Go パッケージのメンバーを呼べない。効果付き関数を値として参照することもできない |
| `effect fn`（meow: `pounce meow`） | 何でも呼べる |
| トップレベル文 | 暗黙の `effect` 文脈（プログラムの `main`） |
| テスト関数（`test_` `example_` `prop_` `fuzz_`） | 暗黙に `effect`（ランナーが呼ぶ入口であるため） |
| ラムダ | 本体から推論。効果付きの呼び出しを含めば `effect fn(...)` 型。明示的に `effect fn(x) { ... }` とも書ける |
| 部分型 | `fn(A) B` は `effect fn(A) B` の部分型（純粋関数は効果付きを期待する場所に渡せる。逆は不可） |
| defect | ゼロ除算・オーバーフロー・契約違反・`exit` ではない異常終了は **効果ではない**（Haskell の `error` と同じ扱い） |
| 契約式 | `requires` / `ensures` の式は純粋でなければならない（現行どおり） |

効果付き builtin: `print` `exit` `assert` `assert_eq` `assert_not` `assert_violates` `each`。それ以外の builtin は純粋。

```whisker
fn greet(name String) String { "Hello, " + name }        // 純粋
effect fn mainLoop(names List[String]) Unit {
  each(names, fn(n) { print(greet(n)) })                  // ラムダは推論で effect
}
fn bad(x Int) Int { print(x); x }                         // エラー: 純粋関数 bad は効果付きの print を呼べない
```

### Go FFI の境界

- `import go "pkg"` はトップレベルにのみ書ける（現行どおり）。
- **Go パッケージのメンバーはすべて `effect fn(...) Any` として型付けされる**。したがって `effect fn` かトップレベルからしか呼べない。
- 返り値は従来どおり動的（`Any`）。純粋なコードに渡す前に、`effect fn` の中で `int(...)` 等の変換か `match` で型を確定させる。
- （Phase 2）型付き・純粋性を宣言する外部関数宣言を追加する：
  ```whisker
  extern fn sqrt(x Float) Float = go "math.Sqrt"          // 純粋と宣言（利用者の責任）
  extern effect fn now() Int  = go "time.Now().UnixNano"
  ```
  Phase 1 ではこれを入れず、「Go は常に effect」で始める。

## 2.4 式指向の意味論

- **ブロック** の値は末尾の式。末尾が束縛・関数宣言で終わる、または空なら `unit`。末尾以外の式は `unit` 型でなければならない（値の捨て忘れを防ぐ。不要な値は `_ := e` で明示的に捨てる）。
- **`if`**: `else` があれば両枝の型を単一化した型。`else` がない場合は then 枝が `unit` でなければならず、式全体も `unit`。
  それ以外は `if without else must have type unit; this branch is int` のエラー。
- **`T` と `T | error` の枝の混在** は `T | error` に持ち上げる（現行の `return` と同じ規則）。
- **関数本体** はブロック式で、その値が戻り値。宣言した結果型と単一化する。結果型を省略した名前付き関数は `unit`。

```whisker
fn classify(n Int) String {
  if n % 15 == 0 { "FizzBuzz" }
  else if n % 3 == 0 { "Fizz" }
  else if n % 5 == 0 { "Buzz" }
  else { toString(n) }
}

fn divide(a Int, b Int) Int | Error {
  if b == 0 { err("division by zero") } else { a / b }
}
```

## 2.5 `match` と網羅性

- **すべての `match` は網羅的でなければならない**。直和型・`bool`（`true` と `false`）・`Option`・`Result` は列挙で網羅できる。
  `int` `string` など無限の型は `_` またはバインドパターンが必要。網羅しない場合はコンパイルエラー（従来の「実行時 `nil`」は廃止）。
- 網羅していれば `_` は不要（現行どおり）。**網羅済みの後ろの `_` や到達不能アームは lint 警告**（`unreachable-arm`）。
- ガード付きアームは網羅に寄与しない（現行どおり）。
- 構造体パターンを名前付きでも書けるようにする（Phase 2）: `User(name: n, ..)`.

## 2.6 構造体の非破壊更新

```whisker
type User struct { name String, age Int }

u  := User("tama", 20)
u2 := { u | age: 21 }            // u は変わらない
u3 := { u | age: u.age + 1, name: "mike" }
```

- 左辺は構造体型（または単一バリアントの値）。直和型の値は、指定した全フィールドを全バリアントが持つ場合のみ許可。
- 存在しないフィールド・型の合わない値・同じフィールドの重複はコンパイルエラー。
- codegen は Go の値コピー + フィールド代入（Go の struct は値型なので安全）。boxed では `meowrt` にコピー関数を追加。

## 2.7 関数合成と標準高階関数

| 演算子 | 意味 | 優先順位 |
|---|---|---|
| `f >> g` | `fn(x) { g(f(x)) }` | `\|>` より 1 段緩い |
| `f << g` | `fn(x) { f(g(x)) }` | 同上 |
| `x \|> f(a)` | `f(x, a)`（現行どおり） | 現行どおり |

合成の効果は「どちらかが effect なら effect」。

## 2.8 標準ライブラリ（最小）

ジェネリクス導入後、多くは **Whisker 自身で書いたプレリュード**（`prelude.wsk` を埋め込み）で提供できる。

| 区分 | 関数 | 型 |
|---|---|---|
| リスト | `map` | `fn[A, B](list[A], fn(A) B) list[B]` |
| | `filter` | `fn[A](list[A], fn(A) bool) list[A]` |
| | `fold` | `fn[A, B](list[A], B, fn(B, A) B) B`（旧称 `reduce` はコンパイルエラーで `fold` を案内する） |
| | `flat_map` | `fn[A, B](list[A], fn(A) list[B]) list[B]` |
| | `range` | `fn(int, int) list[int]`（半開区間。`for i in a..b` の代替） |
| | `len` `append` `concat` `reverse` `sort[T ordered]` `tail` | 現行の意味 |
| | `head` / `find` | `→ Option[T]` |
| | `any` / `all` | `fn[A](list[A], fn(A) bool) bool` |
| 効果 | `each` | `effect fn[A](list[A], effect fn(A) unit) unit`（`for x in xs { print(x) }` の代替） |
| | `print` `exit` | effect |
| Option/Result | `Some` `None` `Ok` `Err` | プレリュードの型 |
| | `unwrap_or` `map_option` `and_then` `map_result` | 純粋 |
| 文字列 | `upper` `lower` `trim` `split` `join` `replace` `contains` `index_of` `slice` `pad` | 現行どおり（純粋） |
| 変換 | `int` `float` `string` `to_bytes` `to_runes` `round` | 現行どおり（`int(string)` は `int \| error`） |
| テスト | `assert` `assert_eq` `assert_not` `assert_violates` | effect（テスト関数内で使う） |

HOF（`map` `filter` `fold` `flat_map` `any` `all`）は **純粋な関数だけ** を受け取る。効果付きの反復は `each` を使う。
（効果多相 `fn[e]` は導入しない。複雑さに見合わないため。）

## 2.9 末尾再帰最適化

- **末尾位置** を式で定義し直す: 関数本体ブロックの末尾式 → `if`/`else` の各枝の末尾式 → `match` 各アームの本体 → ネストしたブロックの末尾式。
  （`catch` のフォールバック、二項演算の被演算子、`?` の内側は末尾位置ではない。）
- 自己末尾呼び出しを含む関数は、codegen で既存の `genTailLoop` 方式（ラベル付き `for` + 引数の同時再代入 + `continue`）に変換。
  式本体はまず「各末尾位置で Go の `return` を書く」文形式に下ろしてから loop 化する。
- interpreter は既存の `tailCallSignal` を同じ末尾位置判定で使う。
- 契約付き関数: `requires` を各反復の先頭で、`ensures` を最終的な戻り値で検査する形に拡張し、除外を撤廃する
  （`ensures` が引数を参照する場合に備え、元の引数を退避する）。
- 相互再帰は対象外（Phase 2 でトランポリン化を検討）。`whisker lint` に「末尾位置でない自己再帰」の注意ルール（`non-tail-recursion`）を追加。

## 2.10 決定事項

オーナーにより、旧「要決定事項」は次のとおり決定した。

1. **meow 方言も変更する（旧案 B）** — meow にも Whisker と同じ規則を適用する。`purr`/`bolt`/`slink`（ループ）と `trill` を meow から削除し、`.nyan` 126 本（うちループ使用 26 本）を移行する。共有 AST の `RangeStmt` / `WhileStmt` 等も最終的に削除できる。
   `effect` は meow では猫語キーワード **`pounce`**（予約語）と綴る: `pounce meow f() { ... }`。Whisker では `fn` の直前でのみ意味を持つ文脈語 `effect`。
2. **型名は現行どおり小文字** — `int` `float` `bool` `string` `error` `list` `dict` と新設の `unit`。ジェネリックな形は `list[T]` / `dict[V]`。ユーザー宣言型と型パラメータは PascalCase のまま（`Option[T]`、`Result[T, E]`）。大文字化と非推奨別名の移行は行わない。
3. **`return` は段階的に削除** — Phase 1: 非推奨（lint 警告 + `whisker fmt` / `meow fmt` が機械的に書き換えられる範囲を自動移行）。Phase 2: 削除（**済み**）。`return` / `bring` はコンパイルエラーになり、語は予約されたまま。`fmt` は古いソースを読んで、コードを複製せずに外せる `return` を書き換える。lint ルール `no-return` は削除した。
4. **`int` は 64bit 符号付き** — オーバーフローは defect（終了コード 3）。ラップアラウンドはしない。サイズ付き整数型は削除する。任意精度（`math/big`）は不採用。
5. **副作用は `effect fn`（Whisker）/ `pounce meow`（meow）で書く** — `IO[T]` 型は採用しない。

## 2.11 実装フェーズ案（Step 3 の見取り図）

| Phase | 内容 |
|---|---|
| P1 | 反復 builtin（`range` `each` `flat_map`、Whisker の `reduce` を `fold` に改名） |
| P2 | ループ削除（両方言: `for`/`break`/`continue`、`purr`/`bolt`/`slink`） |
| P3 | sized 整数の削除 + チェック付き `int`（オーバーフローは defect） |
| P4 | 既定で純粋 + `effect`（`pounce`）、`pure`/`in`/`trill` の削除 |
| P5 | 式指向化（`if` 式・ブロックの値・`unit`・全箇所での網羅的 `match`） |
| P6 | レコード更新構文 + `>>`/`<<` |
| P7 | ジェネリクス（`Option`/`Result` プレリュード、`T \| error` = `Result[T, error]`） |
| P8 | 式の末尾位置での TCO + `return` の非推奨 lint（削除は Phase 2 で済み） |

各 Phase は単独で `go test ./...` が通る状態でコミットする。`.wsk` / `.nyan`・golden・ドキュメントの移行は、各 Phase の中で該当する変更と同時に行う。

## 実装状況

P1〜P8 を実装済み。各項目は実装を確認したうえで書いている（確認は `whisker run` / `whisker export lean` とソースの grep による）。

| Phase | 実装したこと |
|---|---|
| P1 | `range` `each` `flat_map` を追加。Whisker の `reduce` は `fold` に改名し、旧名はチェッカがエラーで案内する。`whisker fmt` が `reduce` を `fold` に書き換える（プログラムが同名を宣言していない場合のみ）。 |
| P2 | `for`/`break`/`continue`、`purr`/`bolt`/`slink` を削除。予約語のまま残し、パーサが置き換え先を案内する。 |
| P3 | `int` は 64bit 符号付きのチェック付き。オーバーフローは defect。サイズ付き整数型を削除。 |
| P4 | 関数は既定で純粋。副作用は `effect fn`（meow は `pounce meow`）で明示し、チェッカ（`pkg/checker/effects.go`）が検査する。`pure`/`in`/`trill` は削除。`whisker fmt`/`meow fmt` が `pure`（`fn` の前）と `trill` を自動で取り除く。 |
| P5 | `if` 式、ブロックの値、`unit`、関数本体・`if`/`else`・`match` アームが最後の式を値として返す。条件は `bool` のみ。`judge`/`refuse`（Whisker は `assert`/`assert_not`）と契約節（`requires`/`ensures`、meow は `beg`/`vow`）も `bool` のみを受け付け、静的に非 bool と分かればチェッカエラー、そうでなければ実行時に defect `condition must be bool, got X`。 |
| P6 | レコード更新構文 `{ r \| field: v }`、合成演算子 `>>` / `<<`。 |
| P7 | ジェネリクス（型消去）、`Option`/`Result` プレリュード、`T \| error` = `Result[T, error]`、`ordered`/`comparable` 制約。 |
| P8 | 自己末尾呼び出しの TCO（`if`・`match` を貫通）、契約付き関数も対象。`return`/`bring` を非推奨にし、lint ルール `no-return` で警告（のち Phase 2 で削除済み: コンパイルエラーになり、`no-return` も削除）。`fmt` が機械的に外せる範囲を書き換える: (a) 本体末尾の `return e`、(b) 末尾の `if`/`else`（else-if 連鎖）・`match` アームの各 `return`、(c) 関数本体直下の早期脱出 `if c { return a }` + 残り → `if c { a } else { 残り }`、(d) 戻り値を持たない関数（`unit`/`error`/結果型なし）末尾の裸の `return`。契約付き関数、lambda・handler 内の return、関数全体を安全に書き換えられない場合は触らない。サンプル・テストプログラムを移行し、playground とサイトの例を修正。 |

### 既知の制限と先送り項目

> P1〜P8 実装時点の記録であり、書き換えていない。`?` が `T | error` にしか使えないこと、`Ok`/`Err` の失敗形の制限、未使用値のエラーなしなど、その後の決定で解消・変更された項目を含む。現行の制限は末尾の「先送りしたもの」と仕様書を参照。

- **段階的型付けの抜け道**: 型が不明（gradual `any`）な値の呼び出しは効果検査されない（`effects.go` に明記）。また、効果を持つ組み込み関数を値として純粋型の引数へ渡す場合（例: `fn run(f fn(int) unit, ...)` に `print` を渡す）は検出されない。
- **`verify` / `export lean`**: `int` を（ラップアラウンドする）固定幅整数としてモデル化しており、実行時のオーバーフロー defect とは異なる。ジェネリック関数はスキップし、`if` 式（束縛などの値位置にある `if`）は翻訳しない（`skipped: ... is not supported`）。
- **`?`** は `T | error` にのみ使える。`Result[T, E]`（`E` が `error` 以外）には使えず、`match` の `Ok`/`Err` で分解する。
- **`Ok`/`Err` の失敗形**は `return` と `match` パターンの中でのみ有効。
- **直和型**（variant を持つ struct）はレコード更新できない。
- **`ordered`** 制約を満たすのは `int` と `float` のみ（`string` は `comparable` のみ）。
- **let 多相はない**: 多相は宣言した型パラメータ付きの関数だけ。束縛した lambda は一般化されない。
- **相互再帰の TCO はない**（自己末尾呼び出しのみ）。§2.9 で予定した `non-tail-recursion` lint も未実装。
- **`return` / `bring` は削除済み**: コンパイルエラー（lint ルール `no-return` も削除）。`fmt` が書き換えない形（外すと残りのブロックを複数の枝に複製することになるもの。例: `if a { if b { return 1 } } return 2`）は手で直す。
- **未使用値のエラーなし**: 最後でない式文の値を捨てても（`x + 1` だけの行など）エラーにならない。

---

## 最初の実装後の決定事項（Decisions after the first implementation）

P1〜P8 の実装後に、設計を次のように固めた。上の §0〜§2 と「実装状況」は当時の提案と記録であり、書き換えていない。食い違う箇所（`T | error`、`catch`、`err`、`?` は `T | error` のみ、未使用値のエラーなし、サイズ付き整数の扱いなど）は、この節が優先する。仕様の正は `docs/spec.md`（meow）と `docs/whisker/spec.md`（Whisker）である。

### 削除したもの

- **ループと再代入**: `for`/`break`/`continue`（meow は `purr`/`bolt`/`slink`）と再代入。反復は再帰と高階関数（`map` `filter` `fold` `each` `range`、meow は `lick` `picky` `curl` `prowl` `pace`）に一本化した。
- **サイズ付き整数**: `int8` … `uint64`、`byte`、`rune`、`float32`。`Int` は 64bit 符号付きで、オーバーフローは defect（終了コード 3）。符号なしの型は 64bit の `UInt`（meow は `uint`）の 1 つだけを持つ。
- **組み込みのエラー型と関連する形**: `T | error`（meow は `T | furball`）、`catch`（meow は `~>`）、`err` / `hiss`、組み込みの `Error` / `furball` 型。
- **メソッドとインターフェース**: `groom` / `pose`（Whisker は `fn (x T) m()` と `interface`）。振る舞いは値を第一引数に取る普通の関数で書く。閉じた場合分けは直和型、振る舞いを呼び出し側が選ぶ場合は関数引数にする。
- **標準モジュール `file` / `http` / `json`**: ファイル・HTTP・JSON は Go の `os`・`net/http`・`encoding/json` を `import go`（meow は `nab go`）で使う。
- **変換関数**: `int()` / `float()` / `string()` と `to_int` / `to_bytes` / `to_runes` / `round`。変換は 7 つだけ（Whisker: `parseInt` `parseFloat` `toString` `toFloat` `truncate` と、`Int` と `UInt` の間の `toUInt` `toInt`。meow: `chew_int` `chew_float` `voice` `fluff` `clip` `sheathe` `unsheathe`）。それ以上の変換は effect コードから Go のパッケージで行う。
- **`return` / `bring` は削除済み**。コンパイルエラーになり、`fmt` が機械的に外せる範囲を書き換える。lint ルール `no-return` は削除した。

### 式と効果

- すべてが式で、関数は最後の式を返す。`if`/`else`・`match`・ブロックも値を持つ。
- 関数は既定で純粋。副作用は `effect fn`（meow は `pounce meow`）で明示する。
- `match` / `peek` は網羅的でなければならない。条件は `Bool` だけ。
- 使われない非 unit 値はコンパイルエラー。意図して捨てるときは `_ := …`（meow は `nyan _ = …`）と書く。

### エラー

- 失敗の仕組みは `Result` だけ。Whisker は `Result` / `Ok` / `Err` と `Option` / `Some` / `None`、meow は `landing` / `landed` / `tumbled` と `hunt` / `caught` / `missed`。
- 失敗の型は、自分で宣言した直和型、`String`、または `Option`（理由が要らないとき）。
- `?` の形は 4 つ: `r?`、`r ? f`（エラーを `f` で写して渡す）、`o ? f`（`Option` を `Err` にする）、`o?`（`Option` を返す関数の中）。`?` は任意の `Result[T, E]` に使える（`E` は関数の宣言したエラー型に代入できること）。
- `parseInt` / `parseFloat`（meow は `chew_int` / `chew_float`）は `Option` を返す。`error` を最後の結果に持つ Go の呼び出しは `Result[T, String]` を返す。
- Go の出力引数は呼び出しの `_` で表す（例: `json.unmarshal(text, _)`）。ブリッジが対象を作り、結果として返す。
- 型の分からない値（`Dynamic`、meow は `mystery`）は、Elm 風のデコーダ `Decoder[T]`（meow は `palate[T]`）で `T` として読む。`decode`（meow は `taste`）は `Result[T, String]` を返し、デコーダの組み込み関数はすべて純粋。

### データとパターン

- レコード更新 `{u | f: v}`。合成 `>>` / `<<`。ジェネリクス。自己末尾呼び出しはループとして動く。
- リストパターン `[]` `[x, ..rest]`。タプル `(a, b)` とタプルパターン・分解束縛。
- `sift`（Whisker は `partition`）: `Result` のリストを値のリストとエラーのリストに分ける。
- 契約 `requires` / `ensures` / `result`（meow は `beg` / `vow` / `prey`）は変更なし。

### 名前

- meow の組み込み関数は猫語の小文字（`pace` `prowl` `knead` `scent` `snag` `stalk` `settle` `chew_int` `chew_float` `voice` `fluff` `clip` `sift` `lick` `picky` `curl` …）。組み込みの直和型とコンストラクタはキーワード（`hunt` `landing` `caught` `missed` `landed` `tumbled`）。
- Whisker の組み込み関数は camelCase（`map` `filter` `fold` `flatMap` `unwrapOr` `parseInt` `toString` …）、組み込み型は PascalCase（`Int` `Float` `Bool` `String` `List[T]` `Dict[V]` `Unit` `Option[T]` `Result[T, E]`）。ユーザー定義の関数・束縛・引数・フィールドは camelCase、テスト関数は `testXxx` `propXxx` `fuzzXxx` `exampleXxx`。Go のメンバーは先頭を小文字にして書く（`strings.toUpper`）。
- `fmt` が移行を自動で行う: `whisker fmt` は旧名を新名に（snake_case → camelCase、`int` → `Int`、`string(v)` → `toString(v)`、`reduce` → `fold`）、`meow fmt` は `Option` `Result` `Some` `None` `Ok` `Err` と旧い組み込み名を猫語に書き換える。どちらも `pure` / `trill` を取り除き、機械的に外せる `return` / `bring` を外す。

### 実装状況

| 項目 | 状況 |
|---|---|
| ループ・再代入の削除 | 実装済み |
| サイズ付き整数の削除 | 実装済み |
| `T \| error` / `catch` / `err` / `hiss` / 組み込みエラー型の削除 | 実装済み |
| メソッドとインターフェースの削除 | 実装済み |
| `file` / `http` / `json` モジュールの削除 | 実装済み |
| 変換関数（`int()` `float()` `string()` `to_int` `to_bytes` `to_runes` `round`）の削除 | 実装済み |
| すべてが式・既定で純粋・`effect fn` / `pounce` | 実装済み |
| `match` / `peek` の網羅性検査 | 実装済み |
| 未使用値のコンパイルエラーと `_` による破棄 | 実装済み |
| `Result` / `Option` が唯一の失敗の仕組み | 実装済み |
| `?` の 4 つの形（`r?` `r ? f` `o ? f` `o?`） | 実装済み |
| `parseInt` / `parseFloat` が `Option` を返す・Go の `error` が `Result[T, String]` | 実装済み |
| Go の出力引数 `_` | 実装済み |
| 符号なし整数 `UInt`（meow は `uint`）と変換 `toUInt` / `toInt` | 実装済み |
| Elm 風の JSON デコーダ `Decoder[T]`（meow は `palate[T]`） | 実装済み |
| レコード更新・合成 `>>` / `<<`・ジェネリクス | 実装済み |
| 自己末尾呼び出しのループ化 | 実装済み |
| リストパターン・タプルとタプルパターン・`sift`（`partition`） | 実装済み |
| 契約（`requires` / `ensures` / `result`）の維持 | 実装済み |
| 命名規則（meow の猫語、Whisker の camelCase / PascalCase） | 実装済み |
| `fmt` による自動移行 | 実装済み |
| `return` / `bring` の削除（コンパイルエラーと `fmt` の書き換え。`no-return` lint は削除） | 実装済み |

### 先送りしたもの

- **`verify` / `export lean` のリストパターンとタプルは一部が未対応**: どちらもリストパターン・タプル・分解束縛を扱う。`verify` はリストを SMT の代数的データ型、タプルを要素ごとの記号として扱い、リストのパターンが取った残りに対する自己再帰を、関数自身の契約で置き換えて長さについての帰納法として証明する。`export lean` は Lean の `List` と `×`、構造的再帰として書き出す。残る未対応は、`verify` のタプルのリストとそれ以外の再帰、`export lean` のリストやタプルのパターンの中のレンジと比較する名前で、いずれも理由付きの `skipped` として報告する。`mutation` は対応済みで、タプルの要素と分解束縛の値、パターンが比べるリテラルとレンジを変異させ、リストパターンの長さの条件（`[a, b]` ↔ `[a, b, .._]`）を入れ替える。
