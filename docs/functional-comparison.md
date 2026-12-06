# Haskell / Elm との機能比較

Meow の関数型プログラミング機能を Haskell / Elm と比較し、現在の対応状況と今後の拡張候補を整理する。

## 1. 型システム

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| 型推論 (Hindley-Milner) | 完全な型推論。型注釈なしでもコンパイル可 | 部分的。段階的型付け (Gradual Typing)。型注釈付き関数はネイティブ Go コードを生成 |
| ジェネリクス（多相型） | `map :: (a -> b) -> [a] -> [b]` | あり。`meow id[T](x T) T { x }`、`kitty Pair[A, B]`、`breed Pred[T]`。制約は `comparable` と `ordered`。呼び出しごとに検査され、実行時には消える |
| 関数型 | `Int -> Int` | `paw(int) int`。引数・戻り値・束縛・kitty のフィールド・`breed` に書ける。型が分かっている非関数値の呼び出しはコンパイルエラー |
| 型クラス / トレイト | `class Eq a where (==) :: a -> a -> Bool` | なし。メソッドもインターフェースもない。値を第一引数に取る普通の関数、閉じた場合分けは sum kitty、振る舞いを呼び出し側が選ぶ場合は関数引数（`paw(T) R`）を使う |
| 代数的データ型 (ADT) | `data Maybe a = Nothing \| Just a` | `kitty` の直積型に加え、バリアントを並べた Sum 型（`kitty Option[T] { Some(value: T), None }`）。型パラメータに対応。組み込みの Sum 型は `hunt[T]`（`caught(x)` / `missed`）と `landing[T, E]`（`landed(v)` / `tumbled(e)`） |
| 型エイリアス | `type Name = String` | `breed Name = string`（透過的エイリアス。前方参照・チェーン可） |
| Newtype | `newtype Age = Age Int` | `collar Age = int`（名前的型付け。コンストラクタ `Age(42)` と `.value` アクセサ） |

### breed / collar の詳細

**breed（型エイリアス）** は Haskell の `type` に対応する透過的エイリアス。基底型と完全に互換で、条件式 (`sniff`)、算術演算、単項演算のすべてで基底型として振る舞う。前方参照やチェーン（`breed A = B` / `breed B = int`）にも対応。

```meow
breed Score = int
breed Flag = bool
nyan s Score = 42
nyan f Flag = yarn
sniff (f) { nya(s + 1) }    # Score は int として演算可
```

**collar（Newtype）** は Haskell の `newtype` に対応する名前的型。同じ基底型でも名前が異なれば別の型として扱われる。内部値には `.value` でアクセスする。

```meow
collar UserId = int
collar Email = string
nyan id = UserId(42)
nyan email = Email("nyantyu@meow.cat")
nya(id.value)                # => 42
nyan a = UserId(1)
nyan b = UserId(1)
judge(a == b, "same collar, same value")
```

### メソッドとインターフェースはない

Meow にメソッド（`groom`）とインターフェース（`pose`）はない。書くとコンパイルエラーになり、何を書くべきかが示される。値の振る舞いは、その値を第一引数に取る普通の関数で書く。

```meow
kitty Cat { name: string, age: int }

meow show(c Cat) string {
  c.name + " (age " + voice(c.age) + ")"
}
meow is_kitten(c Cat) bool {
  c.age < 1
}

nyan c = Cat("Nyantyu", 3)
nya(show(c)) # => Nyantyu (age 3)
nya(c |=| is_kitten) # => false
```

Haskell の型クラスが担う役割は次のように置き換える：
- **閉じた場合分け**: 実装が既知の有限個なら sum kitty にして `peek` で分解する
- **振る舞いを呼び出し側が選ぶ場合**: 関数そのものを引数に渡す（`paw(T) R` 型の引数）

### 型付き関数とネイティブコード生成

全パラメータと戻り値にプリミティブ型注釈（`int`, `float`, `string`, `bool`）が付いた関数は、Go のネイティブ型（`int64`, `float64`, `string`, `bool`）で直接コード生成される。ボクシング／アンボクシングのオーバーヘッドがなく、Go と同等のパフォーマンスで動作する。

```meow
# ネイティブ int64 演算にコンパイルされる
meow add(a int, b int) int {
  a + b
}
```

## 2. パターンマッチング

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| 構造の分解 | `case list of (x:xs) -> ...` | バリアント・`kitty`・`collar` を `caught(x)` / `Point(x, y)` で分解できる。リスト（`[]`、`[a, b]`、`[x, ..rest]`）とタプル（`(a, b)`）も分解できる |
| ネストパターン | `Just (Left x) -> ...` | `caught(caught(x))`、`[[a, ..more], ..others]`、`((0, _), s)` のように入れ子にできる |
| ガード条件 | `f x \| x > 0 = ...` | `caught(n) sniff (n > 0) => ...` |
| 網羅性チェック | `-Wincomplete-patterns` | すべての `peek` が対象の全値を覆う必要がある。覆わないとコンパイルエラー（`int` や `string` には `_` の腕が要る） |
| OR パターン | Elm: `Red \| Blue -> "color"` | なし |
| as パターン | `node@(Node l r) -> ...` | なし |

Meow の `peek` はリテラル、範囲 (`1..10`)、ワイルドカード (`_`) に加え、コンストラクタパターンによる分解、リストパターン、タプルパターン、ガード (`sniff`) に対応している。`peek` は常に網羅的でなければならない。

## 3. 関数型プログラミングの中核機能

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| カリー化 | デフォルトで全関数がカリー化 | 引数が足りない呼び出しは自動で部分適用になる（`add(5)`） |
| 部分適用 | `add 1` で 1 引数関数を生成 | `add(1)` で 1 引数関数を生成 |
| 関数合成 | `f . g` や `f >> g` | `f >> g`（f の後に g）と `f << g`（g の後に f）。`\|=\|` パイプもある |
| ポイントフリースタイル | `sum = foldr (+) 0` | 不可 |
| リスト内包表記 | `[x*2 \| x <- [1..10], even x]` | なし（`lick` + `picky` で代替） |
| 遅延評価 | Haskell: デフォルトで遅延評価 | なし（全て正格評価） |
| 末尾呼び出し最適化 | 末尾再帰は定数スタックで動く | 自己末尾呼び出し（本体の最後の式として `f(...)` で自分自身を呼ぶ。`sniff` / `scratch` や `peek` の腕の中でもよい）はループに変換され、定数スタックで動く。相互再帰は未対応 |

### Meow が対応済みの関数型機能

- `lick` (map) / `picky` (filter) / `curl` (reduce) — 高階関数
- `paw` — ラムダ式（パラメータの型注釈は省略できる）
- `|=|` — パイプ演算子（左辺の値を右辺の関数の第1引数に渡す）
- `landing[T, E]` — 失敗しうる関数をシグネチャに書く（Haskell の `Either E T`、Elm の `Result E T`）。`landed(v)` が成功、`tumbled(e)` が失敗で、`E` は自分で定義した sum kitty か `string`。組み込みのエラー型はなく、例外もない。唯一の失敗の仕組みである
- `hunt[T]` — 値がないかもしれないことを表す（Haskell / Elm の `Maybe`）。`caught(x)` / `missed`。`chew_int` / `chew_float`（文字列から数を読む）は `hunt` を返す
- `?` — 失敗を呼び出し元に渡す後置演算子（`f(x)?` は成功なら値、失敗ならその失敗を関数から返す。Rust の `?` に近い）。`r ? f` は失敗の中身を `f` で自分の型に変えてから渡す（Elm の `Result.mapError` に近い）。`hunt` に `o ? f` と書くと `landing` の失敗になる
- `settle(x, 既定値)` と `peek` — 失敗をその場で処理する。`peek` は全バリアントを覆う必要がある
- `sift` — `landing` のリストを成功した値のリストと失敗のリストに分ける（Haskell の `partitionEithers`）。`?` が最初の失敗で止まるのに対し、すべての失敗を集められる
- `beg` / `vow` — 契約。違反はエラーではなく欠陥として扱い、何にも捕まらず、`Yowl!` の報告を出して終了コード 3 で終わる
- `{ u | age: 21 }` — レコード更新。`u` は変わらず、フィールドを置き換えたコピーができる
- `(a, b)` — タプル。`nyan (q, r) = f()` や `peek` のタプルパターンで分解する
- 式がすべて — 関数は最後の式の値を返す。`bring` は非推奨（`meow lint` が警告し、`meow fmt` が書き換える）

## 4. モジュール・名前空間

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| ユーザー定義モジュール | `module Foo exposing (..)` | なし。`nab` で組み込みのみ |
| 選択的インポート | `import List exposing (map, filter)` | なし。パッケージ全体をインポート |
| qualified import | `import qualified Map as M` | なし |

## 5. 不変性・純粋性

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| 参照透過性の保証 | コンパイラが副作用を追跡 | 関数は既定で純粋。副作用は `pounce`（Whisker: `effect`）で明示し、コンパイラが追跡する |
| 純粋関数の強制 | Haskell: IO モナドで分離 / Elm: Cmd/Sub | 既定で強制。`pounce` の付かない関数の本体では、副作用のない関数と組み込みのみ呼び出せる（`nya`・`scram`・`prowl`・アサーション・インポートパッケージ・`pounce` 付き関数の呼び出しはコンパイルエラー。`tumbled` は値を作るだけなので純粋）。トップレベルとテスト関数は効果文脈。`lick`/`picky`/`curl`/`knead` は渡された関数の効果を引き継ぐ |
| 不変変数の宣言 | 全変数がデフォルト不変 | 全変数がデフォルト不変（同一スコープでの再宣言はエラー。内側スコープでのシャドーイングは可） |

> **既知の限界**: 型が分からない値（段階的型付けの `any`）の呼び出しは検査しない。

## 6. 高度な型システム機能

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| モナド | `Maybe`, `Either`, `IO` など | 型クラスとしてのモナドはなし。`Maybe` に当たる `hunt[T]` と `Either` に当たる `landing[T, E]` は言語に組み込まれていて、`?` と `settle`、`peek` で扱う。`IO` に当たるのが `pounce`（効果）の印 |
| ファンクタ / Applicative | `fmap`, `<*>` | なし |
| 高カインド型 | `Functor f => f a -> f b` | なし |
| レコード更新構文 | Elm: `{ model \| count = 1 }` | あり。`{ u \| count: 1 }`（`kitty` のフィールドを置き換えたコピー） |
| Phantom Type | `data Tagged tag a = Tagged a` | なし |

## 7. その他

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| where / let ... in | ローカルスコープの定義 | なし |
| do 記法 | モナドの糖衣構文 | なし |
| タプル | `(1, "hello", True)` | あり。`(1, "hello", yarn)`。値で比較され、パターンで分解する（`.0` のようなアクセスはない） |
| カスタム演算子定義 | Haskell: `(+++) a b = ...` | なし |
| テストフレームワーク | 外部ライブラリ (HUnit, QuickCheck) | 組み込み。`judge`/`expect`/`refuse` + `test_` / `catwalk_` 規約 |

## 現在の型システムの対応状況まとめ

```text
        ┌───────────────────────────────────────────────────────┐
        │                  Meow 型システム                        │
        ├──────────────┬──────────────┬────────────┬────────────┤
        │ プリミティブ  │ ユーザー定義  │ 型修飾子    │ 関数型      │
        │ int          │ kitty(構造体)│ breed(透過) │ paw(T) R   │
        │ float        │              │ collar(名前)│            │
        │ string       │              │            │            │
        │ bool         │              │            │            │
        │ litter       │              │            │            │
        │ hunt[T]      │              │            │            │
        │ landing[T,E] │              │            │            │
        └──────────────┴──────────────┴────────────┴────────────┘
                │               │               │
                ▼               ▼               ▼
        ┌───────────────┐ ┌──────────────┐ ┌──────────────────┐
        │ 型注釈あり     │ │ 前方参照      │ │ 関数も値          │
        │ → ネイティブ   │ │ チェーン解決   │ │ 引数・戻り値・     │
        │   Go コード生成│ │ breed A = B   │ │ フィールドに書ける │
        │ 型注釈なし     │ │ breed B = int │ │                  │
        │ → meow.Value  │ │ → A は int    │ │                  │
        │   ボクシング   │ │   と互換      │ │                  │
        └───────────────┘ └──────────────┘ └──────────────────┘
```

## 優先度の高い拡張候補

Meow の関数型機能を強化する場合、以下の 3 つが最もインパクトが大きい。

### 1. 代数的データ型 (ADT) — Sum 型の導入（実装済み）

`kitty` の本体にフィールドではなくバリアントを並べると Sum 型になる。各バリアントがそのままコンストラクタになり、フィールドのないバリアントは値になる。型パラメータも取れる。

```meow
kitty Maybe[T] {
  Just(value: T)
  Nothing
}
```

### 2. ジェネリクス（パラメトリック多相）（実装済み）

型パラメータは `meow`、`kitty`、`breed` に付けられる。呼び出しごとに検査され、実行時には消える。

```meow
meow id[T](x T) T { x }
nya(id(42))
```

### 3. 高度なパターンマッチング（実装済み）

`peek` はコンストラクタパターンによる分解、入れ子のパターン、リストパターン、タプルパターン、`sniff` によるガード、網羅性チェックに対応した。

```meow
meow describe(p (hunt[int], litter[int])) string {
  peek(p) {
    (caught(n), [first, .._]) => voice(n) + " and " + voice(first),
    (caught(n), []) => voice(n) + " alone",
    (missed, [_, .._]) => "only a list",
    (missed, []) => "nothing"
  }
}
```

OR パターンと as パターンは未対応。
