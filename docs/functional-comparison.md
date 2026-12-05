# Haskell / Elm との機能比較

Meow の関数型プログラミング機能を Haskell / Elm と比較し、現在の対応状況と今後の拡張候補を整理する。

## 1. 型システム

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| 型推論 (Hindley-Milner) | 完全な型推論。型注釈なしでもコンパイル可 | 部分的。段階的型付け (Gradual Typing)。型注釈付き関数はネイティブ Go コードを生成 |
| ジェネリクス（多相型） | `map :: (a -> b) -> [a] -> [b]` | なし。全て `meowrt.Value` でボクシング |
| 関数型 | `Int -> Int` | `paw(int) int`。引数・戻り値・束縛・kitty のフィールド・pose・`breed` に書ける。型が分かっている非関数値の呼び出しはコンパイルエラー |
| 型クラス / トレイト | `class Eq a where (==) :: a -> a -> Bool` | `pose`（インターフェース定義）+ `groom`（メソッド実装）。構造的型付け。デフォルト実装・ジェネリクスは未対応 |
| 代数的データ型 (ADT) | `data Maybe a = Nothing \| Just a` | `kitty` の直積型に加え、バリアントを並べた Sum 型（`kitty Option { Some(value), None }`）。型パラメータは未対応 |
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

### pose / groom の詳細

**pose（インターフェース）** は Haskell の `class` / Go の `interface` に対応する。メソッドシグネチャの集合を定義する。型が pose を満たすかは構造的に判定される（明示的な宣言は不要）。

```meow
pose Showable {
    meow show() string
}
```

**groom（メソッド実装）** は Haskell の `instance` / Go のメソッドレシーバに対応する。`kitty` や `collar` 型にメソッドを追加する。メソッド本体では `self` で自身のインスタンスを参照する。

```meow
kitty Cat { name: string, age: int }

groom Cat {
    meow show() string {
        bring self.name + " (age " + to_string(self.age) + ")"
    }
    meow is_kitten() bool {
        bring self.age < 1
    }
}

nyan c = Cat("Nyantyu", 3)
nya(c.show())       # => Nyantyu (age 3)
nya(c.is_kitten())  # => false
```

`collar` 型にもメソッドを追加できる。内部値には `self.value` でアクセスする。

```meow
collar Label = string

groom Label {
    meow display() string {
        bring "[ " + self.value + " ]"
    }
}

nyan tag = Label("important")
nya(tag.display())   # => [ important ]
```

Haskell の型クラスとの主な違い：
- **構造的型付け**: Haskell は `instance Eq Cat where ...` と明示的に宣言するが、Meow は必要なメソッドを `groom` で定義すれば自動的に pose を満たす
- **デフォルト実装なし**: Haskell の `class` ではデフォルト実装を定義できるが、Meow の `pose` はシグネチャのみ
- **ジェネリクスなし**: `pose Functor f where fmap :: (a -> b) -> f a -> f b` のような型パラメータ付き pose は未対応

### 型付き関数とネイティブコード生成

全パラメータと戻り値にプリミティブ型注釈（`int`, `float`, `string`, `bool`）が付いた関数は、Go のネイティブ型（`int64`, `float64`, `string`, `bool`）で直接コード生成される。ボクシング／アンボクシングのオーバーヘッドがなく、Go と同等のパフォーマンスで動作する。

```meow
# ネイティブ int64 演算にコンパイルされる
meow add(a int, b int) int {
    bring a + b
}
```

## 2. パターンマッチング

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| 構造の分解 | `case list of (x:xs) -> ...` | バリアント・`kitty`・`collar` を `Some(x)` / `Point(x, y)` で分解できる。リストの分解は不可 |
| ネストパターン | `Just (Left x) -> ...` | `Some(Some(x))` のように入れ子にできる |
| ガード条件 | `f x \| x > 0 = ...` | `Some(n) sniff (n > 0) => ...` |
| 網羅性チェック | `-Wincomplete-patterns` | Sum 型を分解する `peek` が全バリアントを覆わないとコンパイルエラー |
| OR パターン | Elm: `Red \| Blue -> "color"` | なし |
| as パターン | `node@(Node l r) -> ...` | なし |

Meow の `peek` はリテラル、範囲 (`1..10`)、ワイルドカード (`_`) に加え、コンストラクタパターンによる分解とガード (`sniff`) に対応している。Sum 型を分解する `peek` は全バリアントを覆う必要がある。

## 3. 関数型プログラミングの中核機能

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| カリー化 | デフォルトで全関数がカリー化 | 引数が足りない呼び出しは自動で部分適用になる（`add(5)`） |
| 部分適用 | `add 1` で 1 引数関数を生成 | `add(1)` で 1 引数関数を生成 |
| 関数合成 | `f . g` や `f >> g` | `\|=\|` パイプのみ（合成演算子なし） |
| ポイントフリースタイル | `sum = foldr (+) 0` | 不可 |
| リスト内包表記 | `[x*2 \| x <- [1..10], even x]` | なし（`lick` + `picky` で代替） |
| 遅延評価 | Haskell: デフォルトで遅延評価 | なし（全て正格評価） |
| 末尾呼び出し最適化 | 末尾再帰は定数スタックで動く | 自己末尾呼び出し（`bring f(...)` で自分自身を全引数で呼ぶ）はループに変換され、定数スタックで動く。相互再帰は未対応 |

### Meow が対応済みの関数型機能

- `lick` (map) / `picky` (filter) / `curl` (reduce) — 高階関数
- `paw` — ラムダ式（型注釈付きパラメータが必須）
- `|=|` — パイプ演算子（左辺の値を右辺の関数の第1引数に渡す）
- `~>` — エラー回復演算子（左辺が失敗した場合に右辺の既定値、または `~> err { ... }` のハンドラの結果を使う）
- `?` — 失敗を呼び出し元に渡す後置演算子（`f(x)?` は成功なら値、失敗ならその失敗を関数から返す。Rust の `?` に近い）
- `hiss` — エラーを作る（`"Hiss! "` プレフィックス付き）。失敗は値で、`bring hiss(...)` で関数を失敗させる。`hiss(V)` に自分で定義した型の値を渡すと、値を持つエラーになる
- `int | furball` — 失敗しうる関数をシグネチャに書く。呼び出しは「成功した値か失敗」を持つ値で、`?` か `~>` で処理し忘れるとチェッカーが指摘する
- `beg` / `vow` — 契約。違反はエラーではなく欠陥として扱い、`~>` では捕まらず、`Yowl!` の報告を出して終了コード 3 で終わる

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
| 純粋関数の強制 | Haskell: IO モナドで分離 / Elm: Cmd/Sub | 既定で強制。`pounce` の付かない関数の本体では、副作用のない関数と組み込みのみ呼び出せる（`nya`・`scram`・`each`・アサーション・インポートパッケージ・`pounce` 付き関数の呼び出しはコンパイルエラー。`hiss` は値を作るだけなので純粋）。トップレベルとテスト関数は効果文脈。`lick`/`picky`/`curl`/`flat_map` は渡された関数の効果を引き継ぐ |
| 不変変数の宣言 | 全変数がデフォルト不変 | 全変数がデフォルト不変（同一スコープでの再宣言はエラー。内側スコープでのシャドーイングは可） |

> **既知の限界**: 型が分からない値（段階的型付けの `any`）の呼び出しは検査しない。

## 6. 高度な型システム機能

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| モナド | `Maybe`, `Either`, `IO` など | 型クラスとしてのモナドはなし。`Option` は Sum 型で定義できる。`Result` 相当は言語に組み込まれていて、`int | furball` が `Result<int, Furball>` に近く、`?` と `~>` で扱う |
| ファンクタ / Applicative | `fmap`, `<*>` | なし |
| 高カインド型 | `Functor f => f a -> f b` | なし |
| レコード更新構文 | Elm: `{ model \| count = 1 }` | なし |
| Phantom Type | `data Tagged tag a = Tagged a` | なし |

## 7. その他

| 機能 | Haskell/Elm | Meow の現状 |
|------|-------------|-------------|
| where / let ... in | ローカルスコープの定義 | なし |
| do 記法 | モナドの糖衣構文 | なし |
| タプル | `(1, "hello", True)` | なし（`kitty` で名前付きフィールドのみ） |
| カスタム演算子定義 | Haskell: `(+++) a b = ...` | なし |
| テストフレームワーク | 外部ライブラリ (HUnit, QuickCheck) | 組み込み。`judge`/`expect`/`refuse` + `test_` / `catwalk_` 規約 |

## 現在の型システムの対応状況まとめ

```text
        ┌───────────────────────────────────────────────────────┐
        │                  Meow 型システム                        │
        ├──────────────┬──────────────┬────────────┬────────────┤
        │ プリミティブ  │ ユーザー定義  │ 型修飾子    │ 型クラス    │
        │ int          │ kitty(構造体)│ breed(透過) │ pose(IF)   │
        │ float        │              │ collar(名前)│ groom(実装) │
        │ string       │              │            │ self(参照)  │
        │ bool         │              │            │            │
        │ litter       │              │            │            │
        │ furball      │              │            │            │
        └──────────────┴──────────────┴────────────┴────────────┘
                │               │               │
                ▼               ▼               ▼
        ┌───────────────┐ ┌──────────────┐ ┌──────────────────┐
        │ 型注釈あり     │ │ 前方参照      │ │ 構造的型付け      │
        │ → ネイティブ   │ │ チェーン解決   │ │ pose のメソッドを  │
        │   Go コード生成│ │ breed A = B   │ │ groom で全て定義  │
        │ 型注釈なし     │ │ breed B = int │ │ すれば自動的に満足 │
        │ → meow.Value  │ │ → A は int    │ │                  │
        │   ボクシング   │ │   と互換      │ │                  │
        └───────────────┘ └──────────────┘ └──────────────────┘
```

## 優先度の高い拡張候補

Meow の関数型機能を強化する場合、以下の 3 つが最もインパクトが大きい。

### 1. 代数的データ型 (ADT) — Sum 型の導入（実装済み）

`kitty` の本体にフィールドではなくバリアントを並べると Sum 型になる。各バリアントがそのままコンストラクタになり、フィールドのないバリアントは値になる。

```meow
kitty Option {
  Some(value)
  None
}
```

残る課題は型パラメータで、`Option` の中身の型を `Option[int]` のように書くことはまだできない。

### 2. ジェネリクス（パラメトリック多相）

型安全な汎用関数が書けず、全て `Value` 型に頼っている。ジェネリクスを導入すると `lick` / `picky` / `curl` などの高階関数や `pose` のメソッドシグネチャを型安全に記述できる。

```meow
# 構想例
meow identity(x T) T { bring x }

# ジェネリクス付き pose
pose Functor F {
    meow fmap(f paw(a) { b }, fa F) F
}
```

### 3. 高度なパターンマッチング（実装済み）

`peek` はコンストラクタパターンによる分解、入れ子のパターン、`sniff` によるガード、Sum 型の網羅性チェックに対応した。

```meow
peek (option) {
  Some(x) sniff (x > 0) => nya(x),
  Some(_) => nya("not positive"),
  None => nya("nothing"),
}
```

リストの分解（`[x, ...rest]`）や OR パターンは未対応。

### 4. pose の拡張

現在の `pose` / `groom` は基本的な構造的型付けのみ。以下の拡張で Haskell の型クラスに近づく。

- **デフォルト実装**: pose 内でメソッドのデフォルト本体を定義可能にする
- **pose 継承**: `pose Ord extends Eq { ... }` のような pose 間の継承
- **プリミティブ型への groom**: `groom int { ... }` で組み込み型にもメソッドを追加
