# [v0.62.2](https://github.com/135yshr/meow/compare/v0.62.1...v0.62.2) (2026-12-07)

# [v0.62.1](https://github.com/135yshr/meow/compare/v0.62.0...v0.62.1) (2026-12-07)

# [v0.62.0](https://github.com/135yshr/meow/compare/v0.61.0...v0.62.0) (2026-12-07)

## ✨ New Features
- [`422c5e9`](https://github.com/135yshr/meow/commit/422c5e9)  feat: strict モードの残りの穴を塞ぐ（束縛・戻り値・フィールドと、契約のない関数の検証） (#346) (Issues: [`#346`](https://github.com/135yshr/meow/issues/346) [`135yshr/meow#344`](https://github.com/135yshr/meow/issues/344) [`135yshr/meow#345`](https://github.com/135yshr/meow/issues/345))

# [v0.61.0](https://github.com/135yshr/meow/compare/v0.60.0...v0.61.0) (2026-12-07)

## ✨ New Features
- [`eea60c6`](https://github.com/135yshr/meow/commit/eea60c6)  feat: guard -since と check を足す（ガードレール P3・P4） (#345) (Issues: [`#345`](https://github.com/135yshr/meow/issues/345) [`135yshr/meow#344`](https://github.com/135yshr/meow/issues/344))

# [v0.60.0](https://github.com/135yshr/meow/compare/v0.59.3...v0.60.0) (2026-12-07)

## ✨ New Features
- [`c26ec72`](https://github.com/135yshr/meow/commit/c26ec72)  feat: verify -strict と strict な純粋性検査を足す（ガードレール P1・P2） (#344) (Issues: [`#344`](https://github.com/135yshr/meow/issues/344))

# [v0.59.3](https://github.com/135yshr/meow/compare/v0.59.2...v0.59.3) (2026-12-07)

# [v0.59.2](https://github.com/135yshr/meow/compare/v0.59.1...v0.59.2) (2026-12-07)

## 🐛 Bug Fixes
- [`c91b41d`](https://github.com/135yshr/meow/commit/c91b41d)  fix: 整数の桁あふれの欠陥メッセージで型名をプログラムの方言で書く (#342) (Issues: [`#342`](https://github.com/135yshr/meow/issues/342))

# [v0.59.1](https://github.com/135yshr/meow/compare/v0.59.0...v0.59.1) (2026-12-07)

# [v0.59.0](https://github.com/135yshr/meow/compare/v0.58.3...v0.59.0) (2026-12-07)

## ✨ New Features
- [`592cd93`](https://github.com/135yshr/meow/commit/592cd93)  feat!: Go の基本型へのポインタを値として型付けし、.deref() で読む（#328） (#340) (Issues: [`#328`](https://github.com/135yshr/meow/issues/328) [`#340`](https://github.com/135yshr/meow/issues/340) [`#328`](https://github.com/135yshr/meow/issues/328) [`#330`](https://github.com/135yshr/meow/issues/330) [`#336`](https://github.com/135yshr/meow/issues/336) [`#324`](https://github.com/135yshr/meow/issues/324) [`#325`](https://github.com/135yshr/meow/issues/325))

# [v0.58.3](https://github.com/135yshr/meow/compare/v0.58.2...v0.58.3) (2026-12-07)

# [v0.58.2](https://github.com/135yshr/meow/compare/v0.58.1...v0.58.2) (2026-12-07)

# [v0.58.1](https://github.com/135yshr/meow/compare/v0.58.0...v0.58.1) (2026-12-07)

## 🐛 Bug Fixes
- [`33c762c`](https://github.com/135yshr/meow/commit/33c762c)  fix: 深い入れ子でパーサーとインタプリタが Go のスタックを溢れさせないようにする（#321） (#334) (Issues: [`#321`](https://github.com/135yshr/meow/issues/321) [`#334`](https://github.com/135yshr/meow/issues/334) [`#321`](https://github.com/135yshr/meow/issues/321) [`#330`](https://github.com/135yshr/meow/issues/330))

# [v0.58.0](https://github.com/135yshr/meow/compare/v0.57.0...v0.58.0) (2026-12-07)

## ✨ New Features
- [`2d3699f`](https://github.com/135yshr/meow/commit/2d3699f)  feat!: Go の名前付きの型の計算で型を保ち、Go の型への変換を認める（#324 #325） (#336) (Issues: [`#324`](https://github.com/135yshr/meow/issues/324) [`#325`](https://github.com/135yshr/meow/issues/325) [`#336`](https://github.com/135yshr/meow/issues/336) [`#324`](https://github.com/135yshr/meow/issues/324) [`#325`](https://github.com/135yshr/meow/issues/325) [`#324`](https://github.com/135yshr/meow/issues/324) [`#325`](https://github.com/135yshr/meow/issues/325) [`#330`](https://github.com/135yshr/meow/issues/330) [`#324`](https://github.com/135yshr/meow/issues/324) [`#325`](https://github.com/135yshr/meow/issues/325))

# [v0.57.0](https://github.com/135yshr/meow/compare/v0.56.0...v0.57.0) (2026-12-07)

## ✨ New Features
- [`a8c358d`](https://github.com/135yshr/meow/commit/a8c358d)  feat!: テスト関数に戻り値の型を書くとコンパイルエラーにする（#329） (#338) (Issues: [`#329`](https://github.com/135yshr/meow/issues/329) [`#338`](https://github.com/135yshr/meow/issues/338) [`#329`](https://github.com/135yshr/meow/issues/329) [`#330`](https://github.com/135yshr/meow/issues/330))

# [v0.56.0](https://github.com/135yshr/meow/compare/v0.55.0...v0.56.0) (2026-12-07)

## ✨ New Features
- [`f951013`](https://github.com/135yshr/meow/commit/f951013)  feat: prop の litter[T] の引数を要素の型の生成器で作る（#322） (#335) (Issues: [`#322`](https://github.com/135yshr/meow/issues/322) [`#335`](https://github.com/135yshr/meow/issues/335) [`#322`](https://github.com/135yshr/meow/issues/322) [`#330`](https://github.com/135yshr/meow/issues/330) [`#332`](https://github.com/135yshr/meow/issues/332) [`#323`](https://github.com/135yshr/meow/issues/323))

# [v0.55.0](https://github.com/135yshr/meow/compare/v0.54.0...v0.55.0) (2026-12-07)

## ✨ New Features
- [`574f7a5`](https://github.com/135yshr/meow/commit/574f7a5)  feat: fmt の Go のコマンドをネットワークに出さずに走らせ、-w を rename で安全に書く（#326） (#333) (Issues: [`#326`](https://github.com/135yshr/meow/issues/326) [`#333`](https://github.com/135yshr/meow/issues/333) [`#326`](https://github.com/135yshr/meow/issues/326) [`#309`](https://github.com/135yshr/meow/issues/309) [`#313`](https://github.com/135yshr/meow/issues/313) [`#330`](https://github.com/135yshr/meow/issues/330) [`#330`](https://github.com/135yshr/meow/issues/330))

# [v0.54.0](https://github.com/135yshr/meow/compare/v0.53.1...v0.54.0) (2026-12-07)

## ✨ New Features
- [`9e8a9fe`](https://github.com/135yshr/meow/commit/9e8a9fe)  feat: fuzz / prop のシードの型・個数・リテラルをチェッカーで検査する（#323） (#332) (Issues: [`#323`](https://github.com/135yshr/meow/issues/323) [`#332`](https://github.com/135yshr/meow/issues/332) [`#323`](https://github.com/135yshr/meow/issues/323) [`#330`](https://github.com/135yshr/meow/issues/330) [`#330`](https://github.com/135yshr/meow/issues/330))

# [v0.53.1](https://github.com/135yshr/meow/compare/v0.53.0...v0.53.1) (2026-12-07)

## 🐛 Bug Fixes
- [`c04694e`](https://github.com/135yshr/meow/commit/c04694e)  fix: meow fmt が .int / .uint の後ろの - を二項演算子として整形する（#327） (#331) (Issues: [`#327`](https://github.com/135yshr/meow/issues/327) [`#331`](https://github.com/135yshr/meow/issues/331) [`#327`](https://github.com/135yshr/meow/issues/327) [`#330`](https://github.com/135yshr/meow/issues/330) [`#330`](https://github.com/135yshr/meow/issues/330))

# [v0.53.0](https://github.com/135yshr/meow/compare/v0.52.1...v0.53.0) (2026-12-06)

## ✨ New Features
- [`70f8fc1`](https://github.com/135yshr/meow/commit/70f8fc1)  feat: prop・fuzz の UInt の引数、Go の UInt の定数、UInt リテラルの変異（#278 G） (#318) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#318`](https://github.com/135yshr/meow/issues/318) [`#278`](https://github.com/135yshr/meow/issues/278) [`#278`](https://github.com/135yshr/meow/issues/278) [`#310`](https://github.com/135yshr/meow/issues/310))

# [v0.52.1](https://github.com/135yshr/meow/compare/v0.52.0...v0.52.1) (2026-12-06)

# [v0.52.0](https://github.com/135yshr/meow/compare/v0.51.0...v0.52.0) (2026-12-06)

## ✨ New Features
- [`ffa4f21`](https://github.com/135yshr/meow/commit/ffa4f21)  feat: fmt がラムダ・契約・入れ子の早期 return も消す（#270） (#315) (Issues: [`#270`](https://github.com/135yshr/meow/issues/270) [`#315`](https://github.com/135yshr/meow/issues/315) [`#270`](https://github.com/135yshr/meow/issues/270) [`#270`](https://github.com/135yshr/meow/issues/270) [`#270`](https://github.com/135yshr/meow/issues/270))

# [v0.51.0](https://github.com/135yshr/meow/compare/v0.50.1...v0.51.0) (2026-12-06)

## ✨ New Features
- [`a5fc672`](https://github.com/135yshr/meow/commit/a5fc672)  feat: 符号なし整数 UInt を足し、Go の uint64 を UInt にする（#278） (#310) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#310`](https://github.com/135yshr/meow/issues/310) [`#278`](https://github.com/135yshr/meow/issues/278) [`#278`](https://github.com/135yshr/meow/issues/278) [`#309`](https://github.com/135yshr/meow/issues/309) [`#278`](https://github.com/135yshr/meow/issues/278))

# [v0.50.1](https://github.com/135yshr/meow/compare/v0.50.0...v0.50.1) (2026-12-06)

## 🐛 Bug Fixes
- [`beb171d`](https://github.com/135yshr/meow/commit/beb171d)  fix: fmt の Go フィールドの書き換えを、長い連鎖・BOM・構文の移行でも 1 回で済ませる（#278 E のあと） (#313) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#313`](https://github.com/135yshr/meow/issues/313) [`#278`](https://github.com/135yshr/meow/issues/278) [`#309`](https://github.com/135yshr/meow/issues/309) [`#278`](https://github.com/135yshr/meow/issues/278) [`#310`](https://github.com/135yshr/meow/issues/310) [`#309`](https://github.com/135yshr/meow/issues/309))

# [v0.50.0](https://github.com/135yshr/meow/compare/v0.49.0...v0.50.0) (2026-12-06)

## ✨ New Features
- [`fe41871`](https://github.com/135yshr/meow/commit/fe41871)  feat: fmt が Go の struct への v[&quot;x&quot;] を v.x に書き換える（#278 E） (#309) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#309`](https://github.com/135yshr/meow/issues/309) [`#278`](https://github.com/135yshr/meow/issues/278) [`#308`](https://github.com/135yshr/meow/issues/308) [`#278`](https://github.com/135yshr/meow/issues/278) [`#278`](https://github.com/135yshr/meow/issues/278))

# [v0.49.0](https://github.com/135yshr/meow/compare/v0.48.0...v0.49.0) (2026-12-06)

## ✨ New Features
- [`90b3c9d`](https://github.com/135yshr/meow/commit/90b3c9d)  feat: Go の値のフィールドとメソッドに型を付け、struct の v[&quot;x&quot;] を断る（#278 D） (#308) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#308`](https://github.com/135yshr/meow/issues/308) [`#278`](https://github.com/135yshr/meow/issues/278) [`#306`](https://github.com/135yshr/meow/issues/306) [`#278`](https://github.com/135yshr/meow/issues/278) [`#272`](https://github.com/135yshr/meow/issues/272) [`#278`](https://github.com/135yshr/meow/issues/278) [`#278`](https://github.com/135yshr/meow/issues/278))

# [v0.48.0](https://github.com/135yshr/meow/compare/v0.47.0...v0.48.0) (2026-12-06)

## ✨ New Features
- [`39298bf`](https://github.com/135yshr/meow/commit/39298bf)  feat: Go の関数の引数と結果に型を付ける（#278 C） (#306) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#306`](https://github.com/135yshr/meow/issues/306) [`#278`](https://github.com/135yshr/meow/issues/278) [`#304`](https://github.com/135yshr/meow/issues/304) [`#278`](https://github.com/135yshr/meow/issues/278) [`#278`](https://github.com/135yshr/meow/issues/278) [`#273`](https://github.com/135yshr/meow/issues/273) [`#279`](https://github.com/135yshr/meow/issues/279))

# [v0.47.0](https://github.com/135yshr/meow/compare/v0.46.0...v0.47.0) (2026-12-06)

## ✨ New Features
- [`7048117`](https://github.com/135yshr/meow/commit/7048117)  feat: Go の型をチェッカーの型として表し、pkg.Type と書けるようにする (#278 B) (#304) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#304`](https://github.com/135yshr/meow/issues/304) [`#278`](https://github.com/135yshr/meow/issues/278) [`#302`](https://github.com/135yshr/meow/issues/302) [`#278`](https://github.com/135yshr/meow/issues/278) [`#302`](https://github.com/135yshr/meow/issues/302) [`#297`](https://github.com/135yshr/meow/issues/297) [`#272`](https://github.com/135yshr/meow/issues/272) [`#278`](https://github.com/135yshr/meow/issues/278))

# [v0.46.0](https://github.com/135yshr/meow/compare/v0.45.0...v0.46.0) (2026-12-06)

## ✨ New Features
- [`aa3e248`](https://github.com/135yshr/meow/commit/aa3e248)  feat: チェッカーが Go のパッケージの型を読む入口とローダを作る (#278 A) (#302) (Issues: [`#278`](https://github.com/135yshr/meow/issues/278) [`#302`](https://github.com/135yshr/meow/issues/302) [`#278`](https://github.com/135yshr/meow/issues/278) [`#272`](https://github.com/135yshr/meow/issues/272) [`#297`](https://github.com/135yshr/meow/issues/297) [`#297`](https://github.com/135yshr/meow/issues/297) [`#272`](https://github.com/135yshr/meow/issues/272) [`#272`](https://github.com/135yshr/meow/issues/272) [`#278`](https://github.com/135yshr/meow/issues/278) [`#278`](https://github.com/135yshr/meow/issues/278))

# [v0.45.0](https://github.com/135yshr/meow/compare/v0.44.0...v0.45.0) (2026-12-06)

## ✨ New Features
- [`14b2f90`](https://github.com/135yshr/meow/commit/14b2f90)  feat: Go の公開名を、パッケージが実際に公開している名前と照らし合わせて決める (#272) (#297) (Issues: [`#272`](https://github.com/135yshr/meow/issues/272) [`#297`](https://github.com/135yshr/meow/issues/297) [`#272`](https://github.com/135yshr/meow/issues/272) [`#278`](https://github.com/135yshr/meow/issues/278) [`#279`](https://github.com/135yshr/meow/issues/279) [`#295`](https://github.com/135yshr/meow/issues/295))
- [`d9c246d`](https://github.com/135yshr/meow/commit/d9c246d)  feat: if や match の分岐の中に ? を書けるようにする (#271) (#299) (Issues: [`#271`](https://github.com/135yshr/meow/issues/271) [`#299`](https://github.com/135yshr/meow/issues/299) [`#271`](https://github.com/135yshr/meow/issues/271))
- [`bd1ffd1`](https://github.com/135yshr/meow/commit/bd1ffd1)  feat: タプルを Go の any・スライス・配列の引数に渡せるようにする (#273) (#300) (Issues: [`#273`](https://github.com/135yshr/meow/issues/273) [`#300`](https://github.com/135yshr/meow/issues/300) [`#273`](https://github.com/135yshr/meow/issues/273) [`#279`](https://github.com/135yshr/meow/issues/279) [`#295`](https://github.com/135yshr/meow/issues/295))
- [`0bc3fce`](https://github.com/135yshr/meow/commit/0bc3fce)  feat: 型名 Dynamic / mystery と、Elm 式のデコーダ Decoder / palate を足す (#280, #268) (#301) (Issues: [`#280`](https://github.com/135yshr/meow/issues/280) [`#268`](https://github.com/135yshr/meow/issues/268) [`#301`](https://github.com/135yshr/meow/issues/301) [`#280`](https://github.com/135yshr/meow/issues/280) [`#268`](https://github.com/135yshr/meow/issues/268) [`#268`](https://github.com/135yshr/meow/issues/268) [`#280`](https://github.com/135yshr/meow/issues/280) [`#280`](https://github.com/135yshr/meow/issues/280) [`#268`](https://github.com/135yshr/meow/issues/268) [`#280`](https://github.com/135yshr/meow/issues/280))
- [`89fa00b`](https://github.com/135yshr/meow/commit/89fa00b)  feat: playground から一部の Go パッケージを呼べるようにする (#279) (#295) (Issues: [`#279`](https://github.com/135yshr/meow/issues/279) [`#295`](https://github.com/135yshr/meow/issues/295) [`#279`](https://github.com/135yshr/meow/issues/279) [`#272`](https://github.com/135yshr/meow/issues/272) [`#272`](https://github.com/135yshr/meow/issues/272))

## 🐛 Bug Fixes
- [`c46ef6a`](https://github.com/135yshr/meow/commit/c46ef6a)  fix: レコードの関数フィールドへの _ をコンパイル時に断る (#281) (#296) (Issues: [`#281`](https://github.com/135yshr/meow/issues/281) [`#296`](https://github.com/135yshr/meow/issues/296) [`#281`](https://github.com/135yshr/meow/issues/281))

# [v0.44.0](https://github.com/135yshr/meow/compare/v0.43.1...v0.44.0) (2026-12-06)

## ✨ New Features
- [`33e052b`](https://github.com/135yshr/meow/commit/33e052b)  feat: mutate tuples and list patterns in meow test -mutate (#298) (Issues: [`#298`](https://github.com/135yshr/meow/issues/298) [`#276`](https://github.com/135yshr/meow/issues/276) [`#276`](https://github.com/135yshr/meow/issues/276))
- [`ecb8906`](https://github.com/135yshr/meow/commit/ecb8906)  feat: write lists, tuples and list patterns in meow export lean (#303) (Issues: [`#303`](https://github.com/135yshr/meow/issues/303) [`#275`](https://github.com/135yshr/meow/issues/275) [`#298`](https://github.com/135yshr/meow/issues/298) [`#298`](https://github.com/135yshr/meow/issues/298) [`#275`](https://github.com/135yshr/meow/issues/275))
- [`c94f357`](https://github.com/135yshr/meow/commit/c94f357)  feat: verify lists, tuples and recursion on the rest of a list (#305) (Issues: [`#305`](https://github.com/135yshr/meow/issues/305) [`#269`](https://github.com/135yshr/meow/issues/269) [`#298`](https://github.com/135yshr/meow/issues/298) [`#298`](https://github.com/135yshr/meow/issues/298) [`#303`](https://github.com/135yshr/meow/issues/303) [`#269`](https://github.com/135yshr/meow/issues/269))

# [v0.43.1](https://github.com/135yshr/meow/compare/v0.43.0...v0.43.1) (2026-12-06)

## 🐛 Bug Fixes
- [`a2497c1`](https://github.com/135yshr/meow/commit/a2497c1)  fix: leave a _ discard out of verify and export lean (#294) (Issues: [`#294`](https://github.com/135yshr/meow/issues/294) [`#277`](https://github.com/135yshr/meow/issues/277) [`#269`](https://github.com/135yshr/meow/issues/269) [`#275`](https://github.com/135yshr/meow/issues/275) [`#277`](https://github.com/135yshr/meow/issues/277))

# [v0.43.0](https://github.com/135yshr/meow/compare/v0.42.0...v0.43.0) (2026-12-06)

## ✨ New Features
- [`201a9d1`](https://github.com/135yshr/meow/commit/201a9d1)  feat: make meow and Whisker a purely functional language (#287) (Issues: [`#287`](https://github.com/135yshr/meow/issues/287) [`135yshr/meow#268`](https://github.com/135yshr/meow/issues/268) [`135yshr/meow#286`](https://github.com/135yshr/meow/issues/286) [`135yshr/whisker-site#14`](https://github.com/135yshr/whisker-site/issues/14) [`135yshr/meow#285`](https://github.com/135yshr/meow/issues/285))

# [v0.42.0](https://github.com/135yshr/meow/compare/v0.41.0...v0.42.0) (2026-12-05)

## ✨ New Features
- [`b0a3213`](https://github.com/135yshr/meow/commit/b0a3213)  feat: a failure is a value — ?, err and defects (v0.42.0, #253) (#266) (Issues: [`#253`](https://github.com/135yshr/meow/issues/253) [`#266`](https://github.com/135yshr/meow/issues/266) [`#253`](https://github.com/135yshr/meow/issues/253) [`#254`](https://github.com/135yshr/meow/issues/254) [`#255`](https://github.com/135yshr/meow/issues/255) [`#256`](https://github.com/135yshr/meow/issues/256) [`#257`](https://github.com/135yshr/meow/issues/257) [`#258`](https://github.com/135yshr/meow/issues/258) [`#259`](https://github.com/135yshr/meow/issues/259) [`#260`](https://github.com/135yshr/meow/issues/260) [`#254`](https://github.com/135yshr/meow/issues/254) [`#262`](https://github.com/135yshr/meow/issues/262) [`#255`](https://github.com/135yshr/meow/issues/255) [`#256`](https://github.com/135yshr/meow/issues/256) [`#261`](https://github.com/135yshr/meow/issues/261) [`#258`](https://github.com/135yshr/meow/issues/258) [`#263`](https://github.com/135yshr/meow/issues/263) [`#264`](https://github.com/135yshr/meow/issues/264) [`#257`](https://github.com/135yshr/meow/issues/257) [`#265`](https://github.com/135yshr/meow/issues/265) [`#259`](https://github.com/135yshr/meow/issues/259) [`#264`](https://github.com/135yshr/meow/issues/264))

# [v0.41.0](https://github.com/135yshr/meow/compare/v0.40.1...v0.41.0) (2026-12-04)

## ✨ New Features
- [`d36aa2a`](https://github.com/135yshr/meow/commit/d36aa2a)  feat: New error model (catch, | error, structured errors, contract defects) and Whisker :&#x3D; bindings (#251) (Issues: [`#251`](https://github.com/135yshr/meow/issues/251) [`#236`](https://github.com/135yshr/meow/issues/236) [`#243`](https://github.com/135yshr/meow/issues/243) [`#244`](https://github.com/135yshr/meow/issues/244) [`#242`](https://github.com/135yshr/meow/issues/242) [`#245`](https://github.com/135yshr/meow/issues/245) [`#238`](https://github.com/135yshr/meow/issues/238) [`#246`](https://github.com/135yshr/meow/issues/246) [`#237`](https://github.com/135yshr/meow/issues/237) [`#247`](https://github.com/135yshr/meow/issues/247) [`#239`](https://github.com/135yshr/meow/issues/239) [`#248`](https://github.com/135yshr/meow/issues/248) [`#240`](https://github.com/135yshr/meow/issues/240) [`#249`](https://github.com/135yshr/meow/issues/249) [`#241`](https://github.com/135yshr/meow/issues/241) [`#250`](https://github.com/135yshr/meow/issues/250) [`#236`](https://github.com/135yshr/meow/issues/236) [`#237`](https://github.com/135yshr/meow/issues/237) [`#238`](https://github.com/135yshr/meow/issues/238) [`#239`](https://github.com/135yshr/meow/issues/239) [`#240`](https://github.com/135yshr/meow/issues/240) [`#241`](https://github.com/135yshr/meow/issues/241) [`#242`](https://github.com/135yshr/meow/issues/242) [`#243`](https://github.com/135yshr/meow/issues/243) [`135yshr/whisker-site#11`](https://github.com/135yshr/whisker-site/issues/11) [`#246`](https://github.com/135yshr/meow/issues/246) [`#246`](https://github.com/135yshr/meow/issues/246) [`#247`](https://github.com/135yshr/meow/issues/247) [`#247`](https://github.com/135yshr/meow/issues/247) [`#248`](https://github.com/135yshr/meow/issues/248) [`#248`](https://github.com/135yshr/meow/issues/248) [`#249`](https://github.com/135yshr/meow/issues/249) [`#246`](https://github.com/135yshr/meow/issues/246) [`#250`](https://github.com/135yshr/meow/issues/250) [`#250`](https://github.com/135yshr/meow/issues/250))

# [v0.40.1](https://github.com/135yshr/meow/compare/v0.40.0...v0.40.1) (2026-12-04)

# [v0.40.0](https://github.com/135yshr/meow/compare/v0.39.0...v0.40.0) (2026-12-04)

## ✨ New Features
- [`e1a151e`](https://github.com/135yshr/meow/commit/e1a151e)  feat: Report the functions and methods &#x60;export lean&#x60; leaves out (#235) (Issues: [`#235`](https://github.com/135yshr/meow/issues/235) [`#230`](https://github.com/135yshr/meow/issues/230))

# [v0.39.0](https://github.com/135yshr/meow/compare/v0.38.0...v0.39.0) (2026-12-04)

## ✨ New Features
- [`6ae4004`](https://github.com/135yshr/meow/commit/6ae4004)  feat: [whisker] Reach Go packages directly, and read a Go record field with a dot (#233) (Issues: [`#233`](https://github.com/135yshr/meow/issues/233))

# [v0.38.0](https://github.com/135yshr/meow/compare/v0.37.4...v0.38.0) (2026-12-04)

## ✨ New Features
- [`115d46b`](https://github.com/135yshr/meow/commit/115d46b)  feat: [whisker] Speak in Whisker&#x27;s own voice: nil, and error: instead of Hiss! … nya~ (#232) (Issues: [`#232`](https://github.com/135yshr/meow/issues/232))

# [v0.37.4](https://github.com/135yshr/meow/compare/v0.37.3...v0.37.4) (2026-12-04)

## 🐛 Bug Fixes
- [`36cdecf`](https://github.com/135yshr/meow/commit/36cdecf)  fix: [website] Keep a linked heading below the sticky header, and let a wide table scroll on a phone (#231) (Issues: [`#231`](https://github.com/135yshr/meow/issues/231) [`#227`](https://github.com/135yshr/meow/issues/227) [`#228`](https://github.com/135yshr/meow/issues/228) [`#226`](https://github.com/135yshr/meow/issues/226))

# [v0.37.3](https://github.com/135yshr/meow/compare/v0.37.2...v0.37.3) (2026-12-04)

# [v0.37.2](https://github.com/135yshr/meow/compare/v0.37.1...v0.37.2) (2026-12-04)

## 🐛 Bug Fixes
- [`9872882`](https://github.com/135yshr/meow/commit/9872882)  fix: [website] Make the relative .md links between the documents work on the site (#228) (Issues: [`#228`](https://github.com/135yshr/meow/issues/228) [`#227`](https://github.com/135yshr/meow/issues/227) [`#227`](https://github.com/135yshr/meow/issues/227))

# [v0.37.1](https://github.com/135yshr/meow/compare/v0.37.0...v0.37.1) (2026-12-04)

# [v0.37.0](https://github.com/135yshr/meow/compare/v0.36.0...v0.37.0) (2026-12-04)

## ✨ New Features
- [`fdcb033`](https://github.com/135yshr/meow/commit/fdcb033)  feat: property tests, contracts, verify and Lean export (#213–#225) (#226) (Issues: [`#213`](https://github.com/135yshr/meow/issues/213) [`#225`](https://github.com/135yshr/meow/issues/225) [`#226`](https://github.com/135yshr/meow/issues/226) [`#210`](https://github.com/135yshr/meow/issues/210) [`#211`](https://github.com/135yshr/meow/issues/211) [`#212`](https://github.com/135yshr/meow/issues/212) [`#213`](https://github.com/135yshr/meow/issues/213) [`#214`](https://github.com/135yshr/meow/issues/214) [`#215`](https://github.com/135yshr/meow/issues/215) [`#216`](https://github.com/135yshr/meow/issues/216) [`#217`](https://github.com/135yshr/meow/issues/217) [`#218`](https://github.com/135yshr/meow/issues/218) [`#219`](https://github.com/135yshr/meow/issues/219) [`#220`](https://github.com/135yshr/meow/issues/220) [`#221`](https://github.com/135yshr/meow/issues/221) [`#222`](https://github.com/135yshr/meow/issues/222) [`#223`](https://github.com/135yshr/meow/issues/223) [`#224`](https://github.com/135yshr/meow/issues/224) [`#225`](https://github.com/135yshr/meow/issues/225) [`#210`](https://github.com/135yshr/meow/issues/210) [`#211`](https://github.com/135yshr/meow/issues/211) [`#212`](https://github.com/135yshr/meow/issues/212))

# Unreleased

## ✨ New Features
- feat: [prop] Property tests: a `prop_` function in a test file runs on generated inputs, shrinks a failing input, and reports the seed; `meow test` and `whisker test` take `-seed <n>` and `-prop-count <n>` (Issues: [`#210`](https://github.com/135yshr/meow/issues/210) [`#213`](https://github.com/135yshr/meow/issues/213) [`#214`](https://github.com/135yshr/meow/issues/214) [`#215`](https://github.com/135yshr/meow/issues/215))
- feat: [contract] Contracts: a function or method may carry `requires` / `ensures` clauses (meow: `beg` / `vow`, with `prey` for the returned value) between its signature and its body. They are checked by the checker, checked every time the function runs (a violation is a Furball), tried on generated inputs by `meow test` for each pure function in the source under test, and proved for every input by the new `meow verify` / `whisker verify`, which hand SMT-LIB to z3. `beg`, `vow` and `prey` are now reserved words in meow. (Issues: [`#211`](https://github.com/135yshr/meow/issues/211) [`#216`](https://github.com/135yshr/meow/issues/216) [`#217`](https://github.com/135yshr/meow/issues/217) [`#218`](https://github.com/135yshr/meow/issues/218) [`#219`](https://github.com/135yshr/meow/issues/219) [`#220`](https://github.com/135yshr/meow/issues/220) [`#221`](https://github.com/135yshr/meow/issues/221) [`#222`](https://github.com/135yshr/meow/issues/222))
- feat: [lean] `meow export lean <file> [-o out.lean]` (and `whisker export lean`) writes the pure functions of a file as Lean 4 definitions, ordered after the functions they call, with each `vow` / `ensures` as a theorem whose proof is `sorry`. A function that cannot be written is reported as `skipped: f (reason)`. See docs/proving-with-lean.md. (Issues: [`#212`](https://github.com/135yshr/meow/issues/212) [`#223`](https://github.com/135yshr/meow/issues/223) [`#224`](https://github.com/135yshr/meow/issues/224) [`#225`](https://github.com/135yshr/meow/issues/225))

# [v0.36.0](https://github.com/135yshr/meow/compare/v0.35.0...v0.36.0) (2026-12-03)

## ✨ New Features
- [`8b74832`](https://github.com/135yshr/meow/commit/8b74832)  feat: [whisker] Catch an error with recover(x, fallback) instead of ~&gt; (#209) (Issues: [`#209`](https://github.com/135yshr/meow/issues/209))

# [v0.35.0](https://github.com/135yshr/meow/compare/v0.34.6...v0.35.0) (2026-12-02)

## ✨ New Features
- [`7f30610`](https://github.com/135yshr/meow/commit/7f30610)  feat: [whisker] Convert by the type&#x27;s name: int(v), float(v), string(v) (#208) (Issues: [`#208`](https://github.com/135yshr/meow/issues/208))

# [v0.34.6](https://github.com/135yshr/meow/compare/v0.34.5...v0.34.6) (2026-12-02)

## 🔒 Security Issues
- [`9fefd55`](https://github.com/135yshr/meow/commit/9fefd55) ️ fix: [meow] Load Google Analytics only after consent, and add a privacy policy (#207) (Issues: [`#207`](https://github.com/135yshr/meow/issues/207) [`135yshr/whisker-site#4`](https://github.com/135yshr/whisker-site/issues/4))

# [v0.34.5](https://github.com/135yshr/meow/compare/v0.34.4...v0.34.5) (2026-12-02)

## 🐛 Bug Fixes
- [`dc96bbe`](https://github.com/135yshr/meow/commit/dc96bbe)  fix: [whisker] Keep the space before a method receiver in fmt (#204) (Issues: [`#204`](https://github.com/135yshr/meow/issues/204))

# [v0.34.4](https://github.com/135yshr/meow/compare/v0.34.3...v0.34.4) (2026-12-02)

# [v0.34.3](https://github.com/135yshr/meow/compare/v0.34.2...v0.34.3) (2026-12-02)

## 🐛 Bug Fixes
- [`dd5890b`](https://github.com/135yshr/meow/commit/dd5890b)  fix: [whisker] Name Whisker&#x27;s builtins and types in runtime messages (#206) (Issues: [`#206`](https://github.com/135yshr/meow/issues/206) [`#202`](https://github.com/135yshr/meow/issues/202) [`#202`](https://github.com/135yshr/meow/issues/202))

# [v0.34.2](https://github.com/135yshr/meow/compare/v0.34.1...v0.34.2) (2026-12-01)

# [v0.34.1](https://github.com/135yshr/meow/compare/v0.34.0...v0.34.1) (2026-12-01)

## 🐛 Bug Fixes
- [`a23541e`](https://github.com/135yshr/meow/commit/a23541e)  fix: [whisker] Name Whisker&#x27;s words and types in its error messages (#202) (Issues: [`#202`](https://github.com/135yshr/meow/issues/202))

# [v0.34.0](https://github.com/135yshr/meow/compare/v0.33.1...v0.34.0) (2026-12-01)

## ✨ New Features
- [`6b2d0b8`](https://github.com/135yshr/meow/commit/6b2d0b8)  feat: [whisker] Let a body of one expression be a function&#x27;s result (#201) (Issues: [`#201`](https://github.com/135yshr/meow/issues/201) [`#200`](https://github.com/135yshr/meow/issues/200))

# [v0.33.1](https://github.com/135yshr/meow/compare/v0.33.0...v0.33.1) (2026-12-01)

# [v0.33.0](https://github.com/135yshr/meow/compare/v0.32.2...v0.33.0) (2026-11-30)

## ✨ New Features
- [`8b7ff57`](https://github.com/135yshr/meow/commit/8b7ff57)  feat: [playground] Run Whisker programs in the playground WASM (#198) (Issues: [`#198`](https://github.com/135yshr/meow/issues/198) [`#186`](https://github.com/135yshr/meow/issues/186))

# [v0.32.2](https://github.com/135yshr/meow/compare/v0.32.1...v0.32.2) (2026-11-30)

## 🐛 Bug Fixes
- [`4c9194b`](https://github.com/135yshr/meow/commit/4c9194b)  fix: [whisker] Address the review of the Whisker parser (#196) (Issues: [`#196`](https://github.com/135yshr/meow/issues/196) [`#176`](https://github.com/135yshr/meow/issues/176) [`#179`](https://github.com/135yshr/meow/issues/179) [`#190`](https://github.com/135yshr/meow/issues/190) [`#179`](https://github.com/135yshr/meow/issues/179) [`#192`](https://github.com/135yshr/meow/issues/192) [`#192`](https://github.com/135yshr/meow/issues/192))

# [v0.32.1](https://github.com/135yshr/meow/compare/v0.32.0...v0.32.1) (2026-11-30)

# [v0.32.0](https://github.com/135yshr/meow/compare/v0.31.0...v0.32.0) (2026-11-30)

## ✨ New Features
- [`126b44c`](https://github.com/135yshr/meow/commit/126b44c)  feat: [whisker] Add the whisker command and release it beside meow (#194) (Issues: [`#194`](https://github.com/135yshr/meow/issues/194) [`#183`](https://github.com/135yshr/meow/issues/183))

# [v0.31.0](https://github.com/135yshr/meow/compare/v0.30.0...v0.31.0) (2026-11-30)

## ✨ New Features
- [`74e6c0b`](https://github.com/135yshr/meow/commit/74e6c0b)  feat: [whisker] Run sized integers on the interpreter as the CLI does (#193) (Issues: [`#193`](https://github.com/135yshr/meow/issues/193) [`#182`](https://github.com/135yshr/meow/issues/182) [`#181`](https://github.com/135yshr/meow/issues/181) [`#181`](https://github.com/135yshr/meow/issues/181) [`#182`](https://github.com/135yshr/meow/issues/182) [`#192`](https://github.com/135yshr/meow/issues/192) [`#181`](https://github.com/135yshr/meow/issues/181) [`#192`](https://github.com/135yshr/meow/issues/192) [`#192`](https://github.com/135yshr/meow/issues/192))

# [v0.30.0](https://github.com/135yshr/meow/compare/v0.29.1...v0.30.0) (2026-11-30)

## ✨ New Features
- [`9659d35`](https://github.com/135yshr/meow/commit/9659d35)  feat: [whisker] Add sized and unsigned integers to the checker and codegen (#192) (Issues: [`#192`](https://github.com/135yshr/meow/issues/192) [`#181`](https://github.com/135yshr/meow/issues/181) [`#182`](https://github.com/135yshr/meow/issues/182))

# [v0.29.1](https://github.com/135yshr/meow/compare/v0.29.0...v0.29.1) (2026-11-30)

# [v0.29.0](https://github.com/135yshr/meow/compare/v0.28.3...v0.29.0) (2026-11-30)

## ✨ New Features
- [`cdd79f9`](https://github.com/135yshr/meow/commit/cdd79f9)  feat: [whisker] Parse Whisker into the shared AST (#190) (Issues: [`#190`](https://github.com/135yshr/meow/issues/190) [`#179`](https://github.com/135yshr/meow/issues/179) [`#177`](https://github.com/135yshr/meow/issues/177) [`#177`](https://github.com/135yshr/meow/issues/177) [`#180`](https://github.com/135yshr/meow/issues/180) [`#179`](https://github.com/135yshr/meow/issues/179) [`#183`](https://github.com/135yshr/meow/issues/183) [`#177`](https://github.com/135yshr/meow/issues/177))

# [v0.28.3](https://github.com/135yshr/meow/compare/v0.28.2...v0.28.3) (2026-11-30)

# [v0.28.2](https://github.com/135yshr/meow/compare/v0.28.1...v0.28.2) (2026-11-30)

# [v0.28.1](https://github.com/135yshr/meow/compare/v0.28.0...v0.28.1) (2026-11-30)

## 🐛 Bug Fixes
- [`b664f49`](https://github.com/135yshr/meow/commit/b664f49)  fix: Check piped calls with the piped value, and call common sum fields (#175) (Issues: [`#175`](https://github.com/135yshr/meow/issues/175) [`#174`](https://github.com/135yshr/meow/issues/174) [`#174`](https://github.com/135yshr/meow/issues/174))

# [v0.28.0](https://github.com/135yshr/meow/compare/v0.27.1...v0.28.0) (2026-11-30)

## ✨ New Features
- [`b5ff0d1`](https://github.com/135yshr/meow/commit/b5ff0d1)  feat: Add function type syntax paw(int) int (#174) (Issues: [`#174`](https://github.com/135yshr/meow/issues/174))

# [v0.27.1](https://github.com/135yshr/meow/compare/v0.27.0...v0.27.1) (2026-11-30)

# [v0.27.0](https://github.com/135yshr/meow/compare/v0.26.7...v0.27.0) (2026-11-30)

## ✨ New Features
- [`ebc9689`](https://github.com/135yshr/meow/commit/ebc9689)  feat: Add sum kitties and destructuring pattern matching (#172) (Issues: [`#172`](https://github.com/135yshr/meow/issues/172))

# [v0.26.7](https://github.com/135yshr/meow/compare/v0.26.6...v0.26.7) (2026-11-29)

## 🐛 Bug Fixes
- [`ee04dc9`](https://github.com/135yshr/meow/commit/ee04dc9)  fix: QA で見つかった不具合を修正する (#171) (Issues: [`#171`](https://github.com/135yshr/meow/issues/171))

# [v0.26.6](https://github.com/135yshr/meow/compare/v0.26.5...v0.26.6) (2026-11-23)

# [v0.26.5](https://github.com/135yshr/meow/compare/v0.26.4...v0.26.5) (2026-10-19)

# [v0.26.4](https://github.com/135yshr/meow/compare/v0.26.3...v0.26.4) (2026-10-12)

# [v0.26.3](https://github.com/135yshr/meow/compare/v0.26.2...v0.26.3) (2026-09-29)

# [v0.26.2](https://github.com/135yshr/meow/compare/v0.26.1...v0.26.2) (2026-09-27)

## 🐛 Bug Fixes
- [`38a0651`](https://github.com/135yshr/meow/commit/38a0651)  fix: Blame a failure a boxed body returns on the line that failed (#164) (Issues: [`#164`](https://github.com/135yshr/meow/issues/164) [`#163`](https://github.com/135yshr/meow/issues/163) [`#159`](https://github.com/135yshr/meow/issues/159))

# [v0.26.1](https://github.com/135yshr/meow/compare/v0.26.0...v0.26.1) (2026-09-27)

## 🐛 Bug Fixes
- [`9268c24`](https://github.com/135yshr/meow/commit/9268c24)  fix: Say a top-level binding reached too early is not bound yet (#162) (Issues: [`#162`](https://github.com/135yshr/meow/issues/162) [`#161`](https://github.com/135yshr/meow/issues/161) [`#154`](https://github.com/135yshr/meow/issues/154))

# [v0.26.0](https://github.com/135yshr/meow/compare/v0.25.1...v0.26.0) (2026-09-26)

## ✨ New Features
- [`4027208`](https://github.com/135yshr/meow/commit/4027208)  feat: Let a member, a call and a subscript follow any operand (#160) (Issues: [`#160`](https://github.com/135yshr/meow/issues/160) [`#153`](https://github.com/135yshr/meow/issues/153))

# [v0.25.1](https://github.com/135yshr/meow/compare/v0.25.0...v0.25.1) (2026-09-26)

## 🐛 Bug Fixes
- [`b1c1407`](https://github.com/135yshr/meow/commit/b1c1407)  fix: Let judge, expect and refuse run outside meow test (#159) (Issues: [`#159`](https://github.com/135yshr/meow/issues/159) [`#151`](https://github.com/135yshr/meow/issues/151) [`#140`](https://github.com/135yshr/meow/issues/140) [`#158`](https://github.com/135yshr/meow/issues/158) [`#152`](https://github.com/135yshr/meow/issues/152))

# [v0.25.0](https://github.com/135yshr/meow/compare/v0.24.0...v0.25.0) (2026-09-23)

## ✨ New Features
- [`d1b27bc`](https://github.com/135yshr/meow/commit/d1b27bc)  feat: Let a binding take a builtin&#x27;s name where it is called (#158) (Issues: [`#158`](https://github.com/135yshr/meow/issues/158))

# [v0.24.0](https://github.com/135yshr/meow/compare/v0.23.0...v0.24.0) (2026-09-23)

## ✨ New Features
- [`4259edb`](https://github.com/135yshr/meow/commit/4259edb)  feat: Count a builtin&#x27;s arguments where they are written (#157) (Issues: [`#157`](https://github.com/135yshr/meow/issues/157))

# [v0.23.0](https://github.com/135yshr/meow/compare/v0.22.3...v0.23.0) (2026-09-21)

## ✨ New Features
- [`83b2826`](https://github.com/135yshr/meow/commit/83b2826)  feat: Let a builtin be named as a value, not only called (#156) (Issues: [`#156`](https://github.com/135yshr/meow/issues/156) [`#152`](https://github.com/135yshr/meow/issues/152) [`#136`](https://github.com/135yshr/meow/issues/136) [`#154`](https://github.com/135yshr/meow/issues/154) [`#155`](https://github.com/135yshr/meow/issues/155) [`#151`](https://github.com/135yshr/meow/issues/151) [`#155`](https://github.com/135yshr/meow/issues/155))

# [v0.22.3](https://github.com/135yshr/meow/compare/v0.22.2...v0.22.3) (2026-09-21)

# [v0.22.2](https://github.com/135yshr/meow/compare/v0.22.1...v0.22.2) (2026-09-21)

# [v0.22.1](https://github.com/135yshr/meow/compare/v0.22.0...v0.22.1) (2026-09-21)

# [v0.22.0](https://github.com/135yshr/meow/compare/v0.21.4...v0.22.0) (2026-09-20)

## ✨ New Features
- [`f9b10eb`](https://github.com/135yshr/meow/commit/f9b10eb)  feat: Let a pipe chain carry on to the next line (#145) (Issues: [`#145`](https://github.com/135yshr/meow/issues/145) [`#142`](https://github.com/135yshr/meow/issues/142) [`#141`](https://github.com/135yshr/meow/issues/141) [`#144`](https://github.com/135yshr/meow/issues/144) [`#144`](https://github.com/135yshr/meow/issues/144))

## 🐛 Bug Fixes
- [`8a3aadd`](https://github.com/135yshr/meow/commit/8a3aadd)  fix: Make both backends agree about Furballs and builtin names (#144) (Issues: [`#144`](https://github.com/135yshr/meow/issues/144) [`#114`](https://github.com/135yshr/meow/issues/114) [`#122`](https://github.com/135yshr/meow/issues/122) [`#140`](https://github.com/135yshr/meow/issues/140) [`#141`](https://github.com/135yshr/meow/issues/141) [`#140`](https://github.com/135yshr/meow/issues/140) [`#136`](https://github.com/135yshr/meow/issues/136))
- [`7cad07b`](https://github.com/135yshr/meow/commit/7cad07b)  fix: Give a fuzz target somewhere to put its failure (#146) (Issues: [`#146`](https://github.com/135yshr/meow/issues/146) [`#143`](https://github.com/135yshr/meow/issues/143) [`#114`](https://github.com/135yshr/meow/issues/114) [`#114`](https://github.com/135yshr/meow/issues/114) [`FuzzHalf_round_trip/seed#2`](https://github.com/FuzzHalf_round_trip/seed/issues/2))

# [v0.21.4](https://github.com/135yshr/meow/compare/v0.21.3...v0.21.4) (2026-08-20)

# [v0.21.3](https://github.com/135yshr/meow/compare/v0.21.2...v0.21.3) (2026-08-20)

## 🐛 Bug Fixes
- [`2aa1a85`](https://github.com/135yshr/meow/commit/2aa1a85)  fix: Judge purity by the declaration a name reaches (#138) (Issues: [`#138`](https://github.com/135yshr/meow/issues/138) [`#137`](https://github.com/135yshr/meow/issues/137) [`#137`](https://github.com/135yshr/meow/issues/137) [`#137`](https://github.com/135yshr/meow/issues/137))

# [v0.21.2](https://github.com/135yshr/meow/compare/v0.21.1...v0.21.2) (2026-08-20)

## 🐛 Bug Fixes
- [`db6e3d0`](https://github.com/135yshr/meow/commit/db6e3d0)  fix: Send a call to the declaration the name reaches (#137) (Issues: [`#137`](https://github.com/135yshr/meow/issues/137) [`#136`](https://github.com/135yshr/meow/issues/136) [`#136`](https://github.com/135yshr/meow/issues/136))

# [v0.21.1](https://github.com/135yshr/meow/compare/v0.21.0...v0.21.1) (2026-08-20)

## 🐛 Bug Fixes
- [`82e85cf`](https://github.com/135yshr/meow/commit/82e85cf)  fix: Let a top-level function be named rather than called (#136) (Issues: [`#136`](https://github.com/135yshr/meow/issues/136))

# [v0.21.0](https://github.com/135yshr/meow/compare/v0.20.0...v0.21.0) (2026-08-19)

## ✨ New Features
- [`9858940`](https://github.com/135yshr/meow/commit/9858940)  feat: Let a member be read as well as called (#135) (Issues: [`#135`](https://github.com/135yshr/meow/issues/135))

# [v0.20.0](https://github.com/135yshr/meow/compare/v0.19.1...v0.20.0) (2026-08-19)

## ✨ New Features
- [`80567e8`](https://github.com/135yshr/meow/commit/80567e8)  feat: Keep what a value read out of Go was read out of (#134) (Issues: [`#134`](https://github.com/135yshr/meow/issues/134) [`#131`](https://github.com/135yshr/meow/issues/131) [`#131`](https://github.com/135yshr/meow/issues/131) [`#131`](https://github.com/135yshr/meow/issues/131))

# [v0.19.1](https://github.com/135yshr/meow/compare/v0.19.0...v0.19.1) (2026-08-19)

## 🐛 Bug Fixes
- [`fbebbe1`](https://github.com/135yshr/meow/commit/fbebbe1)  fix: Let a member be named after a keyword (#133) (Issues: [`#133`](https://github.com/135yshr/meow/issues/133) [`#130`](https://github.com/135yshr/meow/issues/130) [`#129`](https://github.com/135yshr/meow/issues/129) [`#132`](https://github.com/135yshr/meow/issues/132))

# [v0.19.0](https://github.com/135yshr/meow/compare/v0.18.0...v0.19.0) (2026-08-19)

## ✨ New Features
- [`761b8db`](https://github.com/135yshr/meow/commit/761b8db)  feat: Let a record be read and still be passed on as itself (#131) (Issues: [`#131`](https://github.com/135yshr/meow/issues/131) [`#130`](https://github.com/135yshr/meow/issues/130))

# [v0.18.0](https://github.com/135yshr/meow/compare/v0.17.0...v0.18.0) (2026-08-19)

## ✨ New Features
- [`fbfa86a`](https://github.com/135yshr/meow/commit/fbfa86a)  feat: Reach a Go package from a .nyan by naming its import path (#130) (Issues: [`#130`](https://github.com/135yshr/meow/issues/130) [`#129`](https://github.com/135yshr/meow/issues/129))

# [v0.17.0](https://github.com/135yshr/meow/compare/v0.16.3...v0.17.0) (2026-08-19)

## ✨ New Features
- [`3da09e8`](https://github.com/135yshr/meow/commit/3da09e8)  feat: Keep a body that was written on one line (#128) (Issues: [`#128`](https://github.com/135yshr/meow/issues/128))
- [`be445bb`](https://github.com/135yshr/meow/commit/be445bb)  feat: Let Meow reach a Go library without wrapping it (#129) (Issues: [`#129`](https://github.com/135yshr/meow/issues/129))

# [v0.16.3](https://github.com/135yshr/meow/compare/v0.16.2...v0.16.3) (2026-08-18)

## 🐛 Bug Fixes
- [`58e0b52`](https://github.com/135yshr/meow/commit/58e0b52)  fix: Stop fmt rewriting what nobody writes, and let a litter hold mixed things (#127) (Issues: [`#127`](https://github.com/135yshr/meow/issues/127))

# [v0.16.2](https://github.com/135yshr/meow/compare/v0.16.1...v0.16.2) (2026-08-18)

## 🐛 Bug Fixes
- [`bddfab3`](https://github.com/135yshr/meow/commit/bddfab3)  fix: Say why a test file could not be tested (#126) (Issues: [`#126`](https://github.com/135yshr/meow/issues/126))

# [v0.16.1](https://github.com/135yshr/meow/compare/v0.16.0...v0.16.1) (2026-08-18)

## 🐛 Bug Fixes
- [`1b763ea`](https://github.com/135yshr/meow/commit/1b763ea)  fix: Stop fmt pushing an index away from its subject, and free up &#x60;tag&#x60; (#125) (Issues: [`#125`](https://github.com/135yshr/meow/issues/125))

# [v0.16.0](https://github.com/135yshr/meow/compare/v0.15.1...v0.16.0) (2026-08-18)

## ✨ New Features
- [`a60fbfb`](https://github.com/135yshr/meow/commit/a60fbfb)  feat: Say where a program was when it failed (#123) (Issues: [`#123`](https://github.com/135yshr/meow/issues/123))
- [`87e6e88`](https://github.com/135yshr/meow/commit/87e6e88)  feat: Add a conditional purr, and bolt / slink to steer a loop (#124) (Issues: [`#124`](https://github.com/135yshr/meow/issues/124))

# [v0.15.1](https://github.com/135yshr/meow/compare/v0.15.0...v0.15.1) (2026-08-17)

## 🐛 Bug Fixes
- [`21ff5d4`](https://github.com/135yshr/meow/commit/21ff5d4)  fix: Compile nested functions, and stop typed calls losing failures (#122) (Issues: [`#122`](https://github.com/135yshr/meow/issues/122) [`#118`](https://github.com/135yshr/meow/issues/118) [`#114`](https://github.com/135yshr/meow/issues/114) [`#118`](https://github.com/135yshr/meow/issues/118) [`#114`](https://github.com/135yshr/meow/issues/114))

# [v0.15.0](https://github.com/135yshr/meow/compare/v0.14.0...v0.15.0) (2026-08-17)

## ✨ New Features
- [`f89f7ec`](https://github.com/135yshr/meow/commit/f89f7ec)  feat: Add scram for exit statuses and env.haul for arguments (#121) (Issues: [`#121`](https://github.com/135yshr/meow/issues/121))

# [v0.14.0](https://github.com/135yshr/meow/compare/v0.13.0...v0.14.0) (2026-08-17)

## ✨ New Features
- [`a27b258`](https://github.com/135yshr/meow/commit/a27b258)  feat: Add upper, lower, trim, replace, pad, sort, reverse and round (#120) (Issues: [`#120`](https://github.com/135yshr/meow/issues/120) [`#118`](https://github.com/135yshr/meow/issues/118))

# [v0.13.0](https://github.com/135yshr/meow/compare/v0.12.0...v0.13.0) (2026-08-17)

## ✨ New Features
- [`f854931`](https://github.com/135yshr/meow/commit/f854931)  feat: Add the basket type, basket iteration, and the json package (#119) (Issues: [`#119`](https://github.com/135yshr/meow/issues/119) [`#116`](https://github.com/135yshr/meow/issues/116) [`#117`](https://github.com/135yshr/meow/issues/117) [`#115`](https://github.com/135yshr/meow/issues/115))

# [v0.12.0](https://github.com/135yshr/meow/compare/v0.11.3...v0.12.0) (2026-08-17)

## ✨ New Features
- [`fe61fd5`](https://github.com/135yshr/meow/commit/fe61fd5)  feat: Read numbers from strings, and report unknown names as Meow errors (#117) (Issues: [`#117`](https://github.com/135yshr/meow/issues/117) [`#116`](https://github.com/135yshr/meow/issues/116))

# [v0.11.3](https://github.com/135yshr/meow/compare/v0.11.2...v0.11.3) (2026-08-17)

## 🐛 Bug Fixes
- [`fc57672`](https://github.com/135yshr/meow/commit/fc57672)  fix: Let any value be compared to catnap (#115) (Issues: [`#115`](https://github.com/135yshr/meow/issues/115) [`#116`](https://github.com/135yshr/meow/issues/116) [`#116`](https://github.com/135yshr/meow/issues/116) [`#116`](https://github.com/135yshr/meow/issues/116) [`#116`](https://github.com/135yshr/meow/issues/116))

# [v0.11.2](https://github.com/135yshr/meow/compare/v0.11.1...v0.11.2) (2026-08-16)

## 🐛 Bug Fixes
- [`7705d41`](https://github.com/135yshr/meow/commit/7705d41)  fix: Four compiler defects found by writing real programs in Meow (#116) (Issues: [`#116`](https://github.com/135yshr/meow/issues/116))

# [v0.11.1](https://github.com/135yshr/meow/compare/v0.11.0...v0.11.1) (2026-08-16)

## 🐛 Bug Fixes
- [`cfbb08c`](https://github.com/135yshr/meow/commit/cfbb08c)  fix: Compile a list-form purr inside a typed function (#113) (Issues: [`#113`](https://github.com/135yshr/meow/issues/113))

# [v0.11.0](https://github.com/135yshr/meow/compare/v0.10.7...v0.11.0) (2026-08-16)

## ✨ New Features
- [`c9f2537`](https://github.com/135yshr/meow/commit/c9f2537)  feat: Add the clock, random and aws packages (#112) (Issues: [`#112`](https://github.com/135yshr/meow/issues/112))

# [v0.10.7](https://github.com/135yshr/meow/compare/v0.10.6...v0.10.7) (2026-08-15)

## 🐛 Bug Fixes
- [`08737a9`](https://github.com/135yshr/meow/commit/08737a9)  fix: Repair the gaps found writing a real program in Meow (#111) (Issues: [`#111`](https://github.com/135yshr/meow/issues/111))

# [v0.10.6](https://github.com/135yshr/meow/compare/v0.10.5...v0.10.6) (2026-08-15)

# [v0.10.5](https://github.com/135yshr/meow/compare/v0.10.4...v0.10.5) (2026-07-27)

# [v0.10.4](https://github.com/135yshr/meow/compare/v0.10.3...v0.10.4) (2026-07-22)

# [v0.10.3](https://github.com/135yshr/meow/compare/v0.10.2...v0.10.3) (2026-07-22)

## 🐛 Bug Fixes
- [`3ce3150`](https://github.com/135yshr/meow/commit/3ce3150)  fix: make GA4 tag detectable under Consent Mode v2 (#103) (Issues: [`#103`](https://github.com/135yshr/meow/issues/103))

# [v0.10.2](https://github.com/135yshr/meow/compare/v0.10.1...v0.10.2) (2026-07-19)

# [v0.10.1](https://github.com/135yshr/meow/compare/v0.10.0...v0.10.1) (2026-07-19)

# [v0.10.0](https://github.com/135yshr/meow/compare/v0.9.3...v0.10.0) (2026-07-13)

## ✨ New Features
- [`b714fde`](https://github.com/135yshr/meow/commit/b714fde)  feat: Detect non-pure functions referenced as bare values in trill (#100) (Issues: [`#100`](https://github.com/135yshr/meow/issues/100))

# [v0.9.3](https://github.com/135yshr/meow/compare/v0.9.2...v0.9.3) (2026-07-13)

# [v0.9.2](https://github.com/135yshr/meow/compare/v0.9.1...v0.9.2) (2026-07-12)

# [v0.9.1](https://github.com/135yshr/meow/compare/v0.9.0...v0.9.1) (2026-07-12)

# [v0.9.0](https://github.com/135yshr/meow/compare/v0.8.2...v0.9.0) (2026-07-12)

## ✨ New Features
- [`583b882`](https://github.com/135yshr/meow/commit/583b882)  feat: add trill pure-function modifier and purity checker (#97) (Issues: [`#97`](https://github.com/135yshr/meow/issues/97))

# [v0.8.2](https://github.com/135yshr/meow/compare/v0.8.1...v0.8.2) (2026-07-12)

# [v0.8.1](https://github.com/135yshr/meow/compare/v0.8.0...v0.8.1) (2026-06-27)

# [v0.8.0](https://github.com/135yshr/meow/compare/v0.7.5...v0.8.0) (2026-06-14)

## ✨ New Features
- [`d87bea8`](https://github.com/135yshr/meow/commit/d87bea8)  feat: improve SEO for Meow Programming Language (#93) (Issues: [`#93`](https://github.com/135yshr/meow/issues/93))

# [v0.7.5](https://github.com/135yshr/meow/compare/v0.7.4...v0.7.5) (2026-06-13)

# [v0.7.4](https://github.com/135yshr/meow/compare/v0.7.3...v0.7.4) (2026-06-10)

# [v0.7.3](https://github.com/135yshr/meow/compare/v0.7.2...v0.7.3) (2026-06-10)

# [v0.7.2](https://github.com/135yshr/meow/compare/v0.7.1...v0.7.2) (2026-06-10)

# [v0.7.1](https://github.com/135yshr/meow/compare/v0.7.0...v0.7.1) (2026-06-08)

# [v0.7.0](https://github.com/135yshr/meow/compare/v0.6.0...v0.7.0) (2026-06-02)

## ✨ New Features
- [`2f2009f`](https://github.com/135yshr/meow/commit/2f2009f)  feat: Add Meow vs MeowLang comparison page

# [v0.6.0](https://github.com/135yshr/meow/compare/v0.5.11...v0.6.0) (2026-06-01)

## ✨ New Features
- [`0f7afd1`](https://github.com/135yshr/meow/commit/0f7afd1)  feat: Canonicalize &quot;Meow Programming Language&quot; name across site (#84) (Issues: [`#84`](https://github.com/135yshr/meow/issues/84))

# [v0.5.11](https://github.com/135yshr/meow/compare/v0.5.10...v0.5.11) (2026-06-01)

# [v0.5.10](https://github.com/135yshr/meow/compare/v0.5.9...v0.5.10) (2026-04-21)

# [v0.5.9](https://github.com/135yshr/meow/compare/v0.5.8...v0.5.9) (2026-04-18)

## 🐛 Bug Fixes
- [`ac0510c`](https://github.com/135yshr/meow/commit/ac0510c)  fix: Revert async style.css that caused layout shift (#77) (Issues: [`#77`](https://github.com/135yshr/meow/issues/77) [`#76`](https://github.com/135yshr/meow/issues/76) [`#75`](https://github.com/135yshr/meow/issues/75) [`#76`](https://github.com/135yshr/meow/issues/76))

# [v0.5.8](https://github.com/135yshr/meow/compare/v0.5.7...v0.5.8) (2026-04-18)

# [v0.5.7](https://github.com/135yshr/meow/compare/v0.5.6...v0.5.7) (2026-04-18)

# [v0.5.6](https://github.com/135yshr/meow/compare/v0.5.5...v0.5.6) (2026-04-18)

# [v0.5.5](https://github.com/135yshr/meow/compare/v0.5.4...v0.5.5) (2026-04-18)

# [v0.5.4](https://github.com/135yshr/meow/compare/v0.5.3...v0.5.4) (2026-04-18)

# [v0.5.3](https://github.com/135yshr/meow/compare/v0.5.2...v0.5.3) (2026-03-31)

# [v0.5.2](https://github.com/135yshr/meow/compare/v0.5.1...v0.5.2) (2026-03-19)

# [v0.5.1](https://github.com/135yshr/meow/compare/v0.5.0...v0.5.1) (2026-03-16)

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-03-03

### Added
- macOS binary signing and notarization
- Automatic currying (partial application)
- Qualified import with tag alias
- `pose` (interface definition) and `groom` (method implementation)
- `collar` (newtype wrapper) and `breed` (type alias)
- Pattern matching with `peek`
- Pipe operator `|=|`
- Error recovery operator `~>`
- Standard library: `nab "file"`, `nab "http"`
- Playground (WASM-based)
- Homebrew formula

### Fixed
- Overlapping nav icons spacing
- X card preview with twitter:image:src
- OGP Twitter Card not rendering on X

## [0.1.1] - 2026-02-23

### Fixed
- Minor bug fixes and stability improvements

## [0.1.0] - 2026-02-22

### Added
- Initial release
- Core language: `nyan`, `meow`, `sniff`, `scratch`, `purr`, `paw`, `nya`
- Literals: `yarn` (true), `hairball` (false), `catnap` (nil)
- List operations: `lick` (map), `picky` (filter), `curl` (reduce)
- Error handling: `hiss`, `gag`, `is_furball`
- `kitty` (struct definition)
- Compiler pipeline: Lexer → Parser → Checker → Codegen → Go build
- CLI: `run`, `build`, `transpile`, `test`, `version`, `help`
- Golden file test infrastructure

[Unreleased]: https://github.com/135yshr/meow/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/135yshr/meow/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/135yshr/meow/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/135yshr/meow/releases/tag/v0.1.0
