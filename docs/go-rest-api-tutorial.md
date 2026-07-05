# Go で簡易 REST API を TDD で作りながら学ぶチュートリアル

この教材は、Python を 5 年使ってきた人が Go のバックエンド開発に入ることを前提にしています。
文法だけで終わらず、実務でよく見る構成、REST API の作り方、SQLite を使った IT、そして TDD の進め方まで一通り体験する構成です。

このリポジトリの役割:

- `docs/`: 教材
- リポジトリルート: あなたの実装場所
- `reference/complete-app/`: 完成版

以降、「実装する」と書いてある箇所は、リポジトリルート配下を指します。

## 1. この教材で作るもの

作るのは `tasks` を管理する REST API です。

- `GET /healthz`
- `GET /tasks`
- `GET /tasks/{id}`
- `POST /tasks`
- `PATCH /tasks/{id}`
- `DELETE /tasks/{id}`

学べる要素:

- `package`, `import`
- `struct`, method, `interface`
- `if`, `switch`, `for`, `defer`
- pointer を使った「未指定」と「空文字」の区別
- `context.Context`
- Gin を使った HTTP ルーティング
- `database/sql` と SQLite
- error wrapping
- Unit Test / Integration Test
- goroutine と graceful shutdown
- TDD の `Red -> Green -> Refactor`

## 2. このリポジトリの使い方

学習中は、完成版を直接いじらずにルートで自分のコードを書きます。

```text
docs/                   <- 教材
reference/complete-app/ <- 完成版
cmd/                    <- あなたが実装する場所
internal/               <- あなたが実装する場所
```

テストは Python の `tests/unit` のように 1 箇所へ集約しません。
Go では package 単位で `go test` が動くため、Unit Test は基本的にテスト対象コードの隣に置きます。

```text
internal/task/
  task.go
  task_test.go
  service.go
  service_test.go

internal/api/
  handler.go
  handler_test.go
```

SQLite や HTTP サーバーまでつなぐ Integration Test は、対象境界に近い package の隣へ `*_integration_test.go` として置きます。
この教材では API 全体を外側から叩くので、`internal/api/api_integration_test.go` に置きます。

困ったときだけ `reference/complete-app/` を見てください。
最初から答えを見る前提にすると、文法と設計が頭に残りにくいです。

## 3. セットアップ

### 3-1. `mise` を入れる

macOS なら Homebrew で入れるのが手軽です。

```bash
brew install mise
```

確認:

```bash
mise --version
```

このリポジトリには [mise.toml](../mise.toml) があり、Go のバージョンは `1.26.4` に固定しています。

ここで `mise` を使う理由は、学習中の Go バージョン差異を消したいからです。
Go は標準ライブラリの振る舞いや `go` コマンドの挙動がバージョンで少しずつ変わります。
教材と手元のバージョンがずれると、「自分のコードが悪いのか、バージョン差分なのか」が切り分けにくくなります。

### 3-2. Go をインストールする

```bash
mise install
```

このコマンドで Go が入る理由は、ルートの [mise.toml](../mise.toml) に次が書いてあるからです。

```toml
[tools]
go = "1.26.4"
```

`mise install` は「今いるディレクトリの `mise.toml` を読んで、そこに書かれたツールを入れる」コマンドです。
つまり、ここでは明示的に `go` を引数で渡していなくても問題ありません。

これをやらないと困ること:

- `go` コマンド自体が使えない
- 教材どおりに進めても、ローカルの Go バージョン差分で挙動がずれる
- `go test` の失敗原因がコードではなく環境かもしれなくなる

シェル統合がまだなら、通常は `~/.zshrc` に次を入れます。

```bash
eval "$(mise activate zsh)"
```

### 3-3. Go module を初期化する

ルートで次を実行します。

```bash
go mod init github.com/yourname/go-rest-api
```

練習用なので module 名は厳密でなくて構いません。
ただし、GitHub に置く前提なら `github.com/<yourname>/<repo>` 形式にしておくのが一般的です。

このコマンドの目的は 3 つあります。

- このルートを 1 つの Go プロジェクトとして宣言する
- `go.mod` を作って依存管理の起点にする
- 自分の package を import するときの基準名を決める

たとえば module 名を `github.com/yourname/go-rest-api` にすると、ルート配下の package はこう import されます。

```go
import "github.com/yourname/go-rest-api/internal/task"
```

これをやらないと困ること:

- `go test ./...` を「このプロジェクト全体」に対して素直に回しづらい
- `internal/task` などを import するときの基準パスが決まらない
- `go mod tidy` で何を依存として管理するか決められない

### 3-4. ディレクトリとテスト配置を確認する

すでに空ディレクトリは置いてあります。最終的にこうなれば OK です。

```text
cmd/api/main.go
internal/config/config.go
internal/api/handler.go
internal/api/handler_test.go
internal/task/task.go
internal/task/task_test.go
internal/task/service.go
internal/task/service_test.go
internal/store/sqlite/
internal/api/api_integration_test.go
```

この教材では、Go の標準的な package 単位のテスト配置を前提にします。

- `internal/task/task_test.go`
  - `internal/task/task.go` の domain logic を確認する Unit Test
- `internal/task/service_test.go`
  - `internal/task/service.go` の service logic を確認する Unit Test
- `internal/api/handler_test.go`
  - `internal/api/handler.go` の HTTP 入出力変換を確認する Unit Test
- `internal/api/api_integration_test.go`
  - HTTP から SQLite までつなぐ Integration Test

つまり `tests/unit/` は作りません。
対象 package に近い場所へ置くことで、`go test ./internal/task` のように変更箇所だけ素早く回せます。

### 3-5. 依存関係を解決する

最初は依存がなくても構いませんが、SQLite ドライバを入れたあとや import を増やしたあとに実行します。

```bash
go mod tidy
```

`go.mod` は Python の `pyproject.toml` や `requirements.txt` に近い役割です。
`go mod tidy` は「使っている import を見て、必要な依存だけを `go.mod` / `go.sum` に反映する」コマンドです。

これをやる理由:

- 依存の入れ忘れを防ぐ
- 逆に不要になった依存を消せる
- 他の人が clone したときに、同じ依存セットを復元しやすくなる

Go では package manager に個別 install するより、「コードを書いてから `go mod tidy` で整える」流れがかなり一般的です。

## 4. 先に押さえる Go 文法

### 4-1. `package` と `import`

Go ファイルは package 宣言から始まります。

```go
package task
```

- package はコードのまとまり
- Go では directory と package の対応がかなり明確
- import は他 package の読み込み

### 4-2. 変数宣言と型推論

```go
var count int
name := "gopher"
limit := 20
```

- `var` は明示的な宣言
- `:=` は関数内で使う短縮宣言
- Go は型推論するが、動的型付けではない

### 4-3. `struct`

```go
type Task struct {
	ID          int64
	Title       string
	Description string
	Status      Status
}
```

- Go には class がない
- データのまとまりは `struct`
- 大文字始まりの field は package 外から参照可能

### 4-4. method

```go
func (t Task) Validate() error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	return nil
}
```

- `(t Task)` は receiver
- Python の `self` に少し近い
- 値 receiver と pointer receiver を使い分ける

完成版では [internal/task/task.go](../reference/complete-app/internal/task/task.go) で `Validate()` を定義しています。

### 4-5. `interface`

```go
type Repository interface {
	List(ctx context.Context, filter Filter) ([]Task, error)
	GetByID(ctx context.Context, id int64) (Task, error)
}
```

- 明示的な `implements` は不要
- 必要な method を持っていれば満たす
- 小さく保つのが定石

### 4-6. `if`, `switch`, `for`

```go
if err != nil {
	return err
}

switch status {
case StatusTodo:
	...
default:
	...
}

for rows.Next() {
	...
}
```

- 条件式に丸括弧は不要
- `if err != nil` は最頻出
- Go には `while` がなく、繰り返しは `for` に統一

`switch status { ... }` は、`status` と各 `case` の値を比較します。

```go
switch status {
case StatusTodo:
	return nil
default:
	return ErrInvalidTask
}
```

これは感覚としては次と同じです。

```go
if status == StatusTodo {
	return nil
}
return ErrInvalidTask
```

一方で、条件式をそのまま `case` に書きたい場合は、`switch` の後ろを空にします。

```go
switch {
case status == StatusTodo:
	return nil
case status == StatusDone:
	return nil
default:
	return ErrInvalidTask
}
```

この教材では、`Status` の値が許可されたものか確認するときに `switch status` を使います。

### 4-7. slice と map

`slice` は「長さを後から増やせる配列」です。
Go で一覧データを扱うときは、固定長の array より slice を使うことが多いです。

```go
var tasks []Task
tasks = append(tasks, task)
```

上のコードはこう読みます。

- `var tasks []Task` は「`Task` を複数入れられる slice を用意する」
- `append(tasks, task)` は「既存の `tasks` に `task` を追加した新しい slice を返す」
- `tasks = ...` は「追加後の slice を `tasks` に入れ直す」

`append` は元の変数を必ず直接変更する関数ではありません。
そのため、Go では基本的に戻り値を受け直します。

```go
tasks = append(tasks, task)
```

この教材では、`GET /tasks` のレスポンスや repository の `List` 結果として `[]Task` が出てきます。

```go
func (m *Manager) List(ctx context.Context, filter Filter) ([]Task, error)
```

`[]Task` は「`Task` の一覧を返す」という意味です。

`map` は「キーから値を取り出す表」です。
Python の `dict` にかなり近いです。

```go
codes := map[string]int{"ok": 200}
```

これは「`string` のキーから `int` の値を取り出す map」です。

- `map[string]int` は「キーが `string`、値が `int`」
- `"ok"` はキー
- `200` は値

値を取り出すときはこう書きます。

```go
statusCode := codes["ok"]
```

存在しないキーを読んでも、Go では例外になりません。
値の型の zero value が返ります。

```go
missing := codes["not_found"] // 0
```

存在確認もしたい場合は、2 つ目の戻り値を受け取ります。

```go
statusCode, ok := codes["ok"]
if !ok {
	return errors.New("status code not found")
}
```

- `statusCode` は取り出した値
- `ok` はキーが存在したかどうか

この教材では、主に slice は `Task` 一覧、map はテストや JSON まわりの補助データで出てきます。

### 4-8. pointer

今回の教材では `PATCH` の未指定表現に使います。

pointer は「値そのもの」ではなく「値が置かれている場所」を持つ型です。
最初は次の 2 記号だけ押さえれば十分です。

- `&x` は「`x` の場所を取る」
- `*p` は「`p` が指している先の値を読む、または書く」

```go
title := "buy milk"
titlePointer := &title

fmt.Println(*titlePointer) // "buy milk"
```

`title` は普通の `string` です。
`&title` は `string` を指す pointer なので、型は `*string` になります。

```go
type UpdateInput struct {
	Title  *string `json:"title"`
	Status *Status `json:"status"`
}
```

この `*string` と `*Status` は、`PATCH` でとても重要です。
`PATCH` では「フィールドを送っていない」と「空文字に更新したい」を区別したいからです。

```json
{}
```

これは `Title == nil` です。
つまり「title は未指定なので変更しない」と読めます。

```json
{"title": ""}
```

これは `Title != nil` で、`*Title == ""` です。
つまり「title を空文字に更新したい」と読めます。

もし `Title string` にしてしまうと、未指定でも空文字でも Go 側では `""` になり、区別できません。
この教材で pointer を使う一番大きな理由はここです。

### 4-9. `error`

Go は例外ではなく `error` を返します。

```go
id, err := strconv.ParseInt(rawID, 10, 64)
if err != nil {
	return 0, fmt.Errorf("parse id: %w", err)
}
```

- 複数戻り値を多用する
- `%w` で元の error を包める

Go では、失敗する可能性がある関数はだいたい最後に `error` を返します。

```go
value, err := doSomething()
if err != nil {
	return err
}
```

この形は頻出です。
`err != nil` は「エラーが起きたか」を確認しています。
`nil` は「エラーなし」です。

`fmt.Errorf("parse id: %w", err)` の `%w` は、元の error を失わずに文脈を足すために使います。

```go
return 0, fmt.Errorf("parse id: %w", err)
```

これにより、呼び出し元は「ID の parse に失敗した」という文脈を読めます。
同時に、元の error も `errors.Is` や `errors.As` で調べられます。

この教材では、handler で HTTP status に変換するために、service や repository から返る error を見ます。

### 4-10. `defer`

```go
rows, err := db.QueryContext(ctx, query)
if err != nil {
	return err
}
defer rows.Close()
```

Python の `with` 文に近い場面があります。

`defer` は「今の関数が終わる直前に実行する処理」を予約します。
DB の `rows.Close()` や HTTP response body の `Close()` のように、後片付けを忘れたくない場面で使います。

```go
file, err := os.Open("data.txt")
if err != nil {
	return err
}
defer file.Close()
```

この書き方にすると、途中で `return` しても `file.Close()` が呼ばれます。
Go では `try/finally` の代わりに `defer` を使う場面が多いです。

注意点として、`defer` は成功して resource を取れた後に書きます。
上の DB 例でも、`err != nil` を確認してから `defer rows.Close()` しています。

### 4-11. `context.Context`

```go
func (m *Manager) List(ctx context.Context, filter Filter) ([]Task, error)
```

- ほぼ慣習として第一引数
- HTTP から DB まで渡す
- timeout / cancel を伝播する

`context.Context` は、リクエストの締切やキャンセルを下の層へ伝えるための値です。
ビジネスデータそのものではなく、「この処理をいつまで続けてよいか」という制御情報を持ちます。

REST API では、HTTP request がキャンセルされたら DB query も止めたいです。
そのため、handler で受け取った context を service、repository へ渡していきます。

```go
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.List(r.Context(), filter)
	...
}
```

service 側では、第一引数として受け取ります。

```go
func (m *Manager) List(ctx context.Context, filter Filter) ([]Task, error) {
	return m.repository.List(ctx, filter)
}
```

最初は「HTTP から DB まで同じ `ctx` を渡す」と覚えれば十分です。
`context.Background()` は、テストや `main.go` の起点で使うことがあります。

### 4-12. goroutine

```go
go func() {
	serverErrors <- server.ListenAndServe()
}()
```

- `go` を付けると並行実行
- 最初は乱用しない方がよい

goroutine は、関数を別の流れで同時に動かす仕組みです。
普通の関数呼び出しは、終わるまで次の行に進みません。

```go
server.ListenAndServe()
fmt.Println("server stopped")
```

この場合、server が動いている間は次の行に進みません。
一方で `go` を付けると、server 起動を別の goroutine に任せて、呼び出し元は次の処理へ進めます。

```go
go func() {
	serverErrors <- server.ListenAndServe()
}()
```

この教材では、`main.go` で HTTP server を動かしながら終了シグナルも待つために使います。
CRUD の通常処理では、まず goroutine を自分で増やさなくて構いません。

### 4-13. zero value

Go の変数にはデフォルト値があります。

- `int` は `0`
- `string` は `""`
- `bool` は `false`
- pointer は `nil`

zero value は、明示的に初期値を入れなかったときの値です。

```go
var count int
var title string
var titlePointer *string
```

この時点で値はこうなります。

- `count` は `0`
- `title` は `""`
- `titlePointer` は `nil`

Go では zero value を前提にしたコードが多いです。
たとえば `var tasks []Task` はまだ要素がない slice ですが、`append` できます。

```go
var tasks []Task
tasks = append(tasks, Task{Title: "buy milk"})
```

一方で、pointer の zero value は `nil` なので、指している先を読む前に確認が必要です。

```go
if input.Title != nil {
	title := *input.Title
	...
}
```

この教材では、`UpdateInput` の `nil` 判定と、`Filter` の limit 既定値処理で zero value の考え方が出てきます。

## 5. この教材の進め方は TDD

このチュートリアルでは、常に次の順で進めます。

1. `Red`
2. `Green`
3. `Refactor`

この 3 つは「作業の気分」ではなく、今やっていることを分けるためのルールです。

- `Red` は「まだ存在しない振る舞いを、先にテストで表現する」
- `Green` は「そのテストを通すためだけに、最小限の実装を書く」
- `Refactor` は「テストが通った状態を保ったまま、名前や構造を整える」

Go の学習初期は、`Red` が compile error になることがよくあります。
これは失敗ではなく、「まだ必要な型や関数がない」という状態をテストが教えてくれているだけです。

たとえば、先に次のようなテストを書いたとします。

```go
task := newTask(CreateInput{Title: "buy milk"}, fixedNow)
```

この時点で `newTask` や `CreateInput` が未定義なら、当然 compile error になります。
次の `Green` では、まず compile error を 1 つずつ消し、最後に assertion が通るところまで実装します。

### 5-1. `Red`

- まずテストを書く
- まだ実装していないので失敗させる
- compile error でも最初の失敗としては許容

なぜ先に失敗させるのか:

- 何を固定したいかを先に言語化できる
- 実装に引きずられず、外から見た振る舞いを先に決められる
- 後から「何となく通ったコード」ではなく「このテストを通すためのコード」になる

### 5-2. `Green`

- テストを通す最小限の実装を書く
- 先回りして機能を盛らない

なぜ最小限にするのか:

- 最初から設計を広げると、何が本当に必要か見えにくくなる
- Go は書けることが多いが、最初の一歩を小さくした方が責務分離を学びやすい
- 不要な抽象化を減らせる

### 5-3. `Refactor`

- 重複を減らす
- 命名を整える
- 責務の位置を見直す
- テストを壊さずに構造だけよくする

ここで重要なのは、「機能追加」と「設計改善」を分けることです。
Python だと実装しながら同時に整えたくなりがちですが、TDD では Green と Refactor を分けた方が判断がぶれません。

### 5-4. この教材のテスト戦略

テスト戦略はテストピラミッドです。

- Unit Test
  - 対象 package の隣に `*_test.go` を置く
  - domain、service、handler を速く回す
- Integration Test
  - 対象境界に近い package の隣に `*_integration_test.go` として置く
  - SQLite をつないで HTTP から DB まで確認する

理由は、学習対象が Go 文法と設計の基礎だからです。
まず UT で責務ごとのフィードバックを早く回し、結合不整合だけ IT で押さえる形が最も学びやすいです。

この教材では `tests/unit/` やトップレベルの `integration/` のような集約ディレクトリは使いません。
Go のテストは package 単位で実行されるため、テストは対象 package の近くに置く方が import path、未公開関数の扱い、実行範囲が分かりやすくなります。

## 6. TDD で実装する順番

ここからは、実際にどう進めるかをイテレーション単位で書きます。
基本は 1 イテレーションごとに `go test` を回してください。

この章は、次のハンズオン形式で進める想定です。

1. まず「課題」を読む
2. 指定されたファイルに、自分でコードを書く
3. 指定された `go test` を実行して失敗または成功を見る
4. 詰まったら「回答例」を開く
5. 回答例を写すだけで終わらず、自分のコードとの差分を確認する

回答例は `<details>` で折りたたんでいます。
GitHub や対応エディタでは、クリックすると開けます。
先に開くと写経になりやすいので、まずは 10 分だけ自分で書いてください。

Unit Test は、基本的に対象関数の戻り値と error で観測できる振る舞いを確認します。
stub や fake repository は DB を置き換えるために使いますが、不要に「repository に何を渡したか」へ寄せると実装詳細に依存しやすくなります。
ただし、「不正入力なら保存しない」のように副作用を起こさないこと自体が仕様の場合は、repository が呼ばれないことを確認して構いません。

各イテレーションは、次の順で読むと迷いにくいです。

1. 「最初に書くテスト」で、今回固定したい振る舞いを確認する
2. テストを書いて、compile error または test failure を見る
3. 「Green で実装する場所」に、通すための最小コードを書く
4. テストが通ったら、重複や名前だけを整える
5. 次のイテレーションへ進む

まだ全体像が見えない段階で、完成版と同じ構造を一気に作ろうとしなくて構いません。
この教材では、必要になった型、関数、interface をその都度足していきます。

### 6-1. イテレーション 0: 土台を作る

最初にやること:

- `go mod init ...`
- `go mod tidy`
- 必要なら空ファイルを作る

この段階ではまだテストを書かなくて構いません。
ここは TDD の前提準備です。

理由:

- `go mod init` 前は、そもそも Go プロジェクトとしての単位が未確定
- package を切る場所と import path が未確定な状態でテストを書くと、失敗理由が環境と設計で混ざる
- まずは「テストを実行できる土台」だけ先に作る

### 6-2. イテレーション 1: `Task` の作成ルールを UT で決める

このイテレーションのゴールは、HTTP、DB、repository、service をまだ考えずに、「入力から新しい `Task` を作る」という純粋なビジネスロジックを unit test で固定することです。

ここで repository を出す必要はありません。
保存はまだ扱わず、`CreateInput` と時刻から `Task` を組み立てる関数だけをテストします。

今回固定する振る舞い:

- title の前後空白が除去される
- description の前後空白が除去される
- status が `todo` で初期化される
- 作成前なので ID は zero value の `0`
- `CreatedAt` と `UpdatedAt` に指定した時刻が入る

#### 6-2-1. 課題: まず domain のテストを書く

作成するファイル:

- `internal/task/task_test.go`

まず次のテストを自分で書いてください。
この時点で compile error になって構いません。
まだ `newTask`, `CreateInput`, `StatusTodo` などを作っていないからです。

```go
func TestNewTask_CreateInput_ReturnsNormalizedTodoTask(t *testing.T)
```

テストで確認すること:

- `CreateInput{Title: "  Write Go tutorial  "}` を渡す
- 戻り値の `Title` が `"Write Go tutorial"` になっている
- 戻り値の `Description` が `"Cover structs and interfaces"` になっている
- 戻り値の `Status` が `StatusTodo` になっている
- 戻り値の `ID` が `0` のままになっている
- 戻り値の `CreatedAt` と `UpdatedAt` が指定した時刻になっている

テストを書いたら実行します。

```bash
go test ./internal/task
```

最初は compile error で問題ありません。
ここでの `Red` は「まだ必要な型や関数がない」と確認する段階です。

<details>
<summary>回答例: task_test.go</summary>

```go
package task

import (
	"testing"
	"time"
)

func TestNewTask_CreateInput_ReturnsNormalizedTodoTask(t *testing.T) {
	fixedNow := time.Date(2026, 6, 7, 1, 2, 3, 0, time.FixedZone("JST", 9*60*60))

	task := newTask(CreateInput{
		Title:       "  Write Go tutorial  ",
		Description: "  Cover structs and interfaces  ",
	}, fixedNow)

	expectedTime := fixedNow.UTC()
	if task.ID != 0 {
		t.Fatalf("expected zero ID before persistence, got %d", task.ID)
	}
	if task.Title != "Write Go tutorial" {
		t.Fatalf("expected trimmed title, got %q", task.Title)
	}
	if task.Description != "Cover structs and interfaces" {
		t.Fatalf("expected trimmed description, got %q", task.Description)
	}
	if task.Status != StatusTodo {
		t.Fatalf("expected default status %q, got %q", StatusTodo, task.Status)
	}
	if !task.CreatedAt.Equal(expectedTime) {
		t.Fatalf("expected CreatedAt %v, got %v", expectedTime, task.CreatedAt)
	}
	if !task.UpdatedAt.Equal(expectedTime) {
		t.Fatalf("expected UpdatedAt %v, got %v", expectedTime, task.UpdatedAt)
	}
}
```

</details>

#### 6-2-2. 課題: compile error を消す domain 実装を書く

作成するファイル:

- `internal/task/task.go`

まずはテストを通すために必要な型と関数だけ作ります。

`internal/task/task.go` に必要なもの:

- `Status`
- `StatusTodo`
- `Task`
- `CreateInput`
- `newTask`
- `normalizeTitle`
- `normalizeDescription`

この段階では `Repository`, `Manager`, `Service`, `Create` method はまだ不要です。
保存やユースケースの配線が必要になったタイミングで足します。

実装したらもう一度実行します。

```bash
go test ./internal/task
```

<details>
<summary>回答例: task.go</summary>

```go
package task

import (
	"strings"
	"time"
)

type Status string

const (
	StatusTodo Status = "todo"
)

type Task struct {
	ID          int64
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateInput struct {
	Title       string
	Description string
}

func newTask(input CreateInput, now time.Time) Task {
	return Task{
		Title:       normalizeTitle(input.Title),
		Description: normalizeDescription(input.Description),
		Status:      StatusTodo,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
}

func normalizeTitle(title string) string {
	return strings.TrimSpace(title)
}

func normalizeDescription(description string) string {
	return strings.TrimSpace(description)
}
```

</details>

#### 6-2-3. このイテレーションで見てほしいこと

この段階のテスト対象は、repository を使う service ではありません。
入力を受け取り、正規化し、初期値を入れて `Task` を返すだけの domain 関数です。

- `newTask` は DB に保存しない
- `newTask` は ID を発行しない
- `newTask` は `error` を返さない
- `newTask` は入力と時刻だけで結果が決まる
- だから stub や mock が不要

最初はこのような純粋な関数からテストします。
service は、後で repository へ保存する必要が出たときに追加します。

完成版の参照:

- [internal/task/task.go](../reference/complete-app/internal/task/task.go)
- [internal/task/task_test.go](../reference/complete-app/internal/task/task_test.go)

### 6-3. イテレーション 2: validation を UT で足す

次に書くテスト:

- title が空なら `ErrInvalidTask`
- 不正な status なら `ErrInvalidTask`
- limit 未指定なら既定値 20

おすすめのテスト名:

```go
func TestTaskValidate_EmptyTitle_ReturnsInvalidTask(t *testing.T)
func TestStatusValidate_UnknownStatus_ReturnsInvalidTask(t *testing.T)
func TestFilterNormalize_EmptyLimit_UsesDefaultLimit(t *testing.T)
```

`Green` でやること:

- `ErrInvalidTask`
- `Status.Validate()`
- `Filter.Normalize()`
- `Task.Validate()`

`Refactor` の観点:

- validation を handler ではなく domain 側に寄せる
- 既定値ロジックを一箇所にまとめる

この順番にする理由:

- 作成成功系だけ先に通してから、失敗系を足した方が流れを追いやすい
- いきなり正常系と異常系を全部入れると、Go の型と error 処理に慣れる前に情報量が増えすぎる
- repository や service を使わなくても検証できるルールは、まず純粋な domain test にした方が失敗原因を狭くできる

<details>
<summary>回答例: internal/task/task_test.go</summary>

```go
package task

import (
	"errors"
	"testing"
	"time"
)

func TestNewTask_CreateInput_ReturnsNormalizedTodoTask(t *testing.T) {
	fixedNow := time.Date(2026, 6, 7, 1, 2, 3, 0, time.FixedZone("JST", 9*60*60))

	task := newTask(CreateInput{
		Title:       "  Write Go tutorial  ",
		Description: "  Cover structs and interfaces  ",
	}, fixedNow)

	expectedTime := fixedNow.UTC()
	if task.ID != 0 {
		t.Fatalf("expected zero ID before persistence, got %d", task.ID)
	}
	if task.Title != "Write Go tutorial" {
		t.Fatalf("expected trimmed title, got %q", task.Title)
	}
	if task.Description != "Cover structs and interfaces" {
		t.Fatalf("expected trimmed description, got %q", task.Description)
	}
	if task.Status != StatusTodo {
		t.Fatalf("expected default status %q, got %q", StatusTodo, task.Status)
	}
	if !task.CreatedAt.Equal(expectedTime) {
		t.Fatalf("expected CreatedAt %v, got %v", expectedTime, task.CreatedAt)
	}
	if !task.UpdatedAt.Equal(expectedTime) {
		t.Fatalf("expected UpdatedAt %v, got %v", expectedTime, task.UpdatedAt)
	}
}

func TestTaskValidate_EmptyTitle_ReturnsInvalidTask(t *testing.T) {
	task := Task{
		Title:       "  ",
		Description: "Cover structs and interfaces",
		Status:      StatusTodo,
	}

	err := task.Validate()

	if !errors.Is(err, ErrInvalidTask) {
		t.Fatalf("expected ErrInvalidTask, got %v", err)
	}
}

func TestStatusValidate_UnknownStatus_ReturnsInvalidTask(t *testing.T) {
	status := Status("blocked")

	err := status.Validate()

	if !errors.Is(err, ErrInvalidTask) {
		t.Fatalf("expected ErrInvalidTask, got %v", err)
	}
}

func TestFilterNormalize_EmptyLimit_UsesDefaultLimit(t *testing.T) {
	filter := Filter{}

	normalized := filter.Normalize()

	if normalized.Limit != 20 {
		t.Fatalf("expected default limit 20, got %d", normalized.Limit)
	}
}
```

</details>

<details>
<summary>回答例: internal/task/task.go</summary>

```go
package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidTask  = errors.New("invalid task")
)

type Status string

const (
	StatusTodo  Status = "todo"
	StatusDoing Status = "doing"
	StatusDone  Status = "done"
)

var validStatuses = map[Status]struct{}{
	StatusTodo:  {},
	StatusDoing: {},
	StatusDone:  {},
}

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Filter struct {
	Status *Status
	Limit  int
}

type CreateInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *Status `json:"status"`
}

func newTask(input CreateInput, now time.Time) Task {
	return Task{
		Title:       normalizeTitle(input.Title),
		Description: normalizeDescription(input.Description),
		Status:      StatusTodo,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
}

func (s Status) Validate() error {
	if _, ok := validStatuses[s]; ok {
		return nil
	}

	return fmt.Errorf("%w: unknown status %q", ErrInvalidTask, s)
}

func (t Task) Validate() error {
	switch {
	case strings.TrimSpace(t.Title) == "":
		return fmt.Errorf("%w: title is required", ErrInvalidTask)
	case len([]rune(t.Title)) > 100:
		return fmt.Errorf("%w: title must be 100 characters or fewer", ErrInvalidTask)
	case len([]rune(t.Description)) > 500:
		return fmt.Errorf("%w: description must be 500 characters or fewer", ErrInvalidTask)
	}

	if err := t.Status.Validate(); err != nil {
		return err
	}

	return nil
}

func (f Filter) Normalize() Filter {
	switch {
	case f.Limit <= 0:
		f.Limit = 20
	case f.Limit > 100:
		f.Limit = 100
	}

	return f
}

func normalizeTitle(title string) string {
	return strings.TrimSpace(title)
}

func normalizeDescription(description string) string {
	return strings.TrimSpace(description)
}
```

</details>

### 6-4. イテレーション 3: handler の JSON 変換を UT で決める

次は HTTP 層に入ります。

最初に書くテスト:

- `internal/api/handler_test.go`
- 振る舞い:
  - 想定外フィールドを含む JSON は 400
  - 正しい query parameter なら JSON レスポンスを返す

テスト名の例:

```go
func TestCreateTask_UnknownField_ReturnsBadRequest(t *testing.T)
func TestListTasks_ValidQuery_ReturnsTasks(t *testing.T)
```

`Green` で実装する場所:

- `internal/api/handler.go`

ここで初めて HTTP 層に行く理由:

- service の契約が先に固まっていれば、handler は「HTTP と service の変換」に専念できる
- 逆に service が曖昧なまま handler を書くと、どこに validation を置くかがぶれやすい

ここで学ぶこと:

- `httptest`
- `json.Decoder`
- `DisallowUnknownFields`
- `http.ResponseWriter`

完成版の参照:

- [internal/api/handler.go](../reference/complete-app/internal/api/handler.go)
- [internal/api/handler_test.go](../reference/complete-app/internal/api/handler_test.go)

<details>
<summary>回答例: internal/task/service.go</summary>

```go
package task

import (
	"context"
	"fmt"
	"time"
)

type Repository interface {
	List(ctx context.Context, filter Filter) ([]Task, error)
	GetByID(ctx context.Context, id int64) (Task, error)
	Create(ctx context.Context, value Task) (Task, error)
	Update(ctx context.Context, value Task) (Task, error)
	Delete(ctx context.Context, id int64) error
}

type Service interface {
	List(ctx context.Context, filter Filter) ([]Task, error)
	Get(ctx context.Context, id int64) (Task, error)
	Create(ctx context.Context, input CreateInput) (Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (Task, error)
	Delete(ctx context.Context, id int64) error
}

type Manager struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Manager {
	return newService(repo, time.Now)
}

func newService(repo Repository, now func() time.Time) *Manager {
	return &Manager{
		repo: repo,
		now:  now,
	}
}

func (m *Manager) List(ctx context.Context, filter Filter) ([]Task, error) {
	tasks, err := m.repo.List(ctx, filter.Normalize())
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	return tasks, nil
}

func (m *Manager) Get(ctx context.Context, id int64) (Task, error) {
	if err := validateID(id); err != nil {
		return Task{}, err
	}

	task, err := m.repo.GetByID(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", err)
	}

	return task, nil
}

func (m *Manager) Create(ctx context.Context, input CreateInput) (Task, error) {
	task := newTask(input, m.now())

	if err := task.Validate(); err != nil {
		return Task{}, err
	}

	createdTask, err := m.repo.Create(ctx, task)
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", err)
	}

	return createdTask, nil
}

func (m *Manager) Update(ctx context.Context, id int64, input UpdateInput) (Task, error) {
	if err := validateID(id); err != nil {
		return Task{}, err
	}

	currentTask, err := m.repo.GetByID(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("get task for update: %w", err)
	}

	if input.Title != nil {
		currentTask.Title = normalizeTitle(*input.Title)
	}

	if input.Description != nil {
		currentTask.Description = normalizeDescription(*input.Description)
	}

	if input.Status != nil {
		currentTask.Status = *input.Status
	}

	currentTask.UpdatedAt = m.now().UTC()

	if err := currentTask.Validate(); err != nil {
		return Task{}, err
	}

	updatedTask, err := m.repo.Update(ctx, currentTask)
	if err != nil {
		return Task{}, fmt.Errorf("update task: %w", err)
	}

	return updatedTask, nil
}

func (m *Manager) Delete(ctx context.Context, id int64) error {
	if err := validateID(id); err != nil {
		return err
	}

	if err := m.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	return nil
}

func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidTask)
	}

	return nil
}
```

</details>

<details>
<summary>回答例: internal/task/service_test.go</summary>

```go
package task

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUpdateTask_InvalidStatus_ReturnsValidationError(t *testing.T) {
	repository := &stubRepository{
		getByIDFn: func(_ context.Context, id int64) (Task, error) {
			return Task{
				ID:          id,
				Title:       "Review code",
				Description: "Check the API tutorial",
				Status:      StatusTodo,
				CreatedAt:   time.Date(2026, 6, 7, 1, 2, 3, 0, time.UTC),
				UpdatedAt:   time.Date(2026, 6, 7, 1, 2, 3, 0, time.UTC),
			}, nil
		},
		updateFn: func(_ context.Context, value Task) (Task, error) {
			t.Fatalf("repository.Update should not be called for invalid input, got %+v", value)
			return Task{}, nil
		},
	}
	service := newService(repository, time.Now)
	invalidStatus := Status("blocked")

	_, err := service.Update(context.Background(), 1, UpdateInput{Status: &invalidStatus})

	if !errors.Is(err, ErrInvalidTask) {
		t.Fatalf("expected ErrInvalidTask, got %v", err)
	}
}

type stubRepository struct {
	listFn    func(ctx context.Context, filter Filter) ([]Task, error)
	getByIDFn func(ctx context.Context, id int64) (Task, error)
	createFn  func(ctx context.Context, value Task) (Task, error)
	updateFn  func(ctx context.Context, value Task) (Task, error)
	deleteFn  func(ctx context.Context, id int64) error
}

func (s *stubRepository) List(ctx context.Context, filter Filter) ([]Task, error) {
	if s.listFn == nil {
		return nil, nil
	}
	return s.listFn(ctx, filter)
}

func (s *stubRepository) GetByID(ctx context.Context, id int64) (Task, error) {
	if s.getByIDFn == nil {
		return Task{}, nil
	}
	return s.getByIDFn(ctx, id)
}

func (s *stubRepository) Create(ctx context.Context, value Task) (Task, error) {
	if s.createFn == nil {
		return value, nil
	}
	return s.createFn(ctx, value)
}

func (s *stubRepository) Update(ctx context.Context, value Task) (Task, error) {
	if s.updateFn == nil {
		return value, nil
	}
	return s.updateFn(ctx, value)
}

func (s *stubRepository) Delete(ctx context.Context, id int64) error {
	if s.deleteFn == nil {
		return nil
	}
	return s.deleteFn(ctx, id)
}
```

</details>

<details>
<summary>回答例: internal/api/handler_test.go</summary>

```go
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/miura/go-rest-api/internal/task"
)

func TestCreateTask_UnknownField_ReturnsBadRequest(t *testing.T) {
	handler := &Handler{taskService: stubTaskService{}}
	body := bytes.NewBufferString(`{"title":"Write tests","unexpected":"field"}`)
	request := httptest.NewRequest(http.MethodPost, "/tasks", body)
	recorder := httptest.NewRecorder()
	ginContext := newTestContext(recorder, request)

	handler.createTask(ginContext)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
}

func TestListTasks_ValidQuery_ReturnsTasks(t *testing.T) {
	now := time.Date(2026, 6, 7, 1, 2, 3, 0, time.UTC)
	service := stubTaskService{
		listFn: func(_ context.Context, filter task.Filter) ([]task.Task, error) {
			if filter.Status == nil || *filter.Status != task.StatusDoing {
				t.Fatalf("expected status filter %q, got %+v", task.StatusDoing, filter.Status)
			}
			return []task.Task{
				{
					ID:          7,
					Title:       "Ship tutorial",
					Description: "Explain the Go API structure",
					Status:      task.StatusDoing,
					CreatedAt:   now,
					UpdatedAt:   now,
				},
			}, nil
		},
	}
	handler := &Handler{taskService: service}
	request := httptest.NewRequest(http.MethodGet, "/tasks?status=doing&limit=10", nil)
	recorder := httptest.NewRecorder()
	ginContext := newTestContext(recorder, request)

	handler.listTasks(ginContext)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var payload struct {
		Tasks []task.Task `json:"tasks"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(payload.Tasks))
	}
	if payload.Tasks[0].ID != 7 {
		t.Fatalf("expected task ID 7, got %d", payload.Tasks[0].ID)
	}
}

func newTestContext(recorder *httptest.ResponseRecorder, request *http.Request) *gin.Context {
	ginContext, _ := gin.CreateTestContext(recorder)
	ginContext.Request = request
	return ginContext
}

type stubTaskService struct {
	listFn   func(ctx context.Context, filter task.Filter) ([]task.Task, error)
	getFn    func(ctx context.Context, id int64) (task.Task, error)
	createFn func(ctx context.Context, input task.CreateInput) (task.Task, error)
	updateFn func(ctx context.Context, id int64, input task.UpdateInput) (task.Task, error)
	deleteFn func(ctx context.Context, id int64) error
}

func (s stubTaskService) List(ctx context.Context, filter task.Filter) ([]task.Task, error) {
	if s.listFn == nil {
		return nil, nil
	}
	return s.listFn(ctx, filter)
}

func (s stubTaskService) Get(ctx context.Context, id int64) (task.Task, error) {
	if s.getFn == nil {
		return task.Task{}, nil
	}
	return s.getFn(ctx, id)
}

func (s stubTaskService) Create(ctx context.Context, input task.CreateInput) (task.Task, error) {
	if s.createFn == nil {
		return task.Task{}, nil
	}
	return s.createFn(ctx, input)
}

func (s stubTaskService) Update(ctx context.Context, id int64, input task.UpdateInput) (task.Task, error) {
	if s.updateFn == nil {
		return task.Task{}, nil
	}
	return s.updateFn(ctx, id, input)
}

func (s stubTaskService) Delete(ctx context.Context, id int64) error {
	if s.deleteFn == nil {
		return nil
	}
	return s.deleteFn(ctx, id)
}
```

</details>

<details>
<summary>回答例: internal/api/handler.go</summary>

```go
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/miura/go-rest-api/internal/task"
)

type Handler struct {
	taskService task.Service
}

func (h *Handler) healthz(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listTasks(c *gin.Context) {
	filter, err := readFilter(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}

	tasks, err := h.taskService.List(c.Request.Context(), filter)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusOK, map[string]any{"tasks": tasks})
}

func (h *Handler) getTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	currentTask, err := h.taskService.Get(c.Request.Context(), id)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusOK, currentTask)
}

func (h *Handler) createTask(c *gin.Context) {
	var input task.CreateInput
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	createdTask, err := h.taskService.Create(c.Request.Context(), input)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusCreated, createdTask)
}

func (h *Handler) updateTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	var input task.UpdateInput
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	updatedTask, err := h.taskService.Update(c.Request.Context(), id, input)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusOK, updatedTask)
}

func (h *Handler) deleteTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	if err := h.taskService.Delete(c.Request.Context(), id); err != nil {
		handleTaskError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func handleTaskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, task.ErrInvalidTask):
		writeError(c, http.StatusBadRequest, "invalid_task", err.Error())
	case errors.Is(err, task.ErrTaskNotFound):
		writeError(c, http.StatusNotFound, "task_not_found", err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "internal_server_error", "internal server error")
	}
}

func readFilter(c *gin.Context) (task.Filter, error) {
	query := c.Request.URL.Query()
	filter := task.Filter{}

	if rawStatus := query.Get("status"); rawStatus != "" {
		status := task.Status(rawStatus)
		if err := status.Validate(); err != nil {
			return task.Filter{}, err
		}
		filter.Status = &status
	}

	if rawLimit := query.Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			return task.Filter{}, fmt.Errorf("limit must be an integer: %w", err)
		}
		filter.Limit = limit
	}

	return filter, nil
}

func parseTaskID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("path parameter id must be an integer: %w", err)
	}

	return id, nil
}

func decodeJSON(c *gin.Context, destination any) error {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("request body must contain a single JSON object: %w", err)
	}

	return errors.New("request body must contain a single JSON object")
}

func writeJSON(c *gin.Context, statusCode int, payload any) {
	c.JSON(statusCode, payload)
}

func writeError(c *gin.Context, statusCode int, code, message string) {
	writeJSON(c, statusCode, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
```

</details>

### 6-5. イテレーション 4: router と middleware を最小限で通す

ここでは大きなテストはまだ増やさず、必要最小限で実装します。

`Green` で実装する場所:

- `internal/api/router.go`
- `internal/api/middleware.go`

最初は次だけで十分です。

- `GET /healthz`
- `GET /tasks`
- `POST /tasks`

その後で:

- `GET /tasks/{id}`
- `PATCH /tasks/{id}`
- `DELETE /tasks/{id}`

を足してください。

実務でも最初から全 endpoint を広げるより、縦に 1 本通してから広げる方が安全です。

ここで大きいテストを増やしすぎない理由:

- router は配線の色が強く、service ほどロジックの中心ではない
- 先に handler の責務を固めてから router を載せた方が、失敗原因を追いやすい

完成版の参照:

- [internal/api/router.go](../reference/complete-app/internal/api/router.go)
- [internal/api/middleware.go](../reference/complete-app/internal/api/middleware.go)

<details>
<summary>回答例: internal/api/router.go</summary>

```go
package api

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/miura/go-rest-api/internal/task"
)

type RouterDependencies struct {
	Logger      *slog.Logger
	TaskService task.Service
}

func NewRouter(dependencies RouterDependencies) *gin.Engine {
	handler := &Handler{
		taskService: dependencies.TaskService,
	}

	router := gin.New()
	router.Use(withRequestID())
	router.Use(withLogging(dependencies.Logger))
	router.Use(withRecover(dependencies.Logger))

	router.GET("/healthz", handler.healthz)
	router.GET("/tasks", handler.listTasks)
	router.GET("/tasks/:id", handler.getTask)
	router.POST("/tasks", handler.createTask)
	router.PATCH("/tasks/:id", handler.updateTask)
	router.DELETE("/tasks/:id", handler.deleteTask)

	return router
}
```

</details>

<details>
<summary>回答例: internal/api/middleware.go</summary>

```go
package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

const requestIDContextKey = "requestID"

var requestCounter atomic.Uint64

func withRequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := fmt.Sprintf("req-%06d", requestCounter.Add(1))
		c.Set(requestIDContextKey, requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func withLogging(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startedAt := time.Now()
		c.Next()

		logger.InfoContext(
			c.Request.Context(),
			"request completed",
			"request_id", requestIDFromContext(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(startedAt).String(),
		)
	}
}

func withRecover(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.ErrorContext(
					c.Request.Context(),
					"request panicked",
					"request_id", requestIDFromContext(c),
					"panic", recovered,
					"panic_type", fmt.Sprintf("%T", recovered),
				)
				writeError(c, http.StatusInternalServerError, "internal_server_error", "internal server error")
				c.Abort()
			}
		}()
		c.Next()
	}
}

func requestIDFromContext(c *gin.Context) string {
	rawRequestID, ok := c.Get(requestIDContextKey)
	if !ok {
		return ""
	}

	requestID, _ := rawRequestID.(string)
	return requestID
}
```

</details>

### 6-6. イテレーション 5: SQLite をつなぐ前に IT を書く

ここで初めて Integration Test を書きます。

最初に書くテスト:

- `internal/api/api_integration_test.go`
- 振る舞い:
  - `POST /tasks` で作成できる
  - `GET /tasks` で取得できる

最初のテスト名の例:

```go
func TestTaskLifecycle_SQLiteBackedAPI_WorksEndToEnd(t *testing.T)
```

最初は当然失敗します。
repository も DB 初期化もまだ無いからです。

ここで初めて IT に行く理由:

- 内側の振る舞いが UT で固まったあとに、結合点の不整合だけを見たいから
- 最初から DB をつなぐと、「Go 文法の理解」と「DB 連携の問題」が混ざって学習効率が落ちるから

`Green` で実装する場所:

- `internal/store/sqlite/task_repository.go`

ここで学ぶこと:

- `database/sql`
- `sql.DB`
- `QueryContext`, `ExecContext`
- `sql.ErrNoRows`
- migration

完成版の参照:

- [internal/store/sqlite/task_repository.go](../reference/complete-app/internal/store/sqlite/task_repository.go)
- [internal/api/api_integration_test.go](../reference/complete-app/internal/api/api_integration_test.go)

<details>
<summary>回答例: internal/store/sqlite/task_repository.go</summary>

```go
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/miura/go-rest-api/internal/task"
)

type Repository struct {
	db *sql.DB
}

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
`

	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("create tasks table: %w", err)
	}

	return nil
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, filter task.Filter) ([]task.Task, error) {
	normalizedFilter := filter.Normalize()

	query := `
SELECT id, title, description, status, created_at, updated_at
FROM tasks
`
	args := make([]any, 0, 2)

	if normalizedFilter.Status != nil {
		query += "WHERE status = ?\n"
		args = append(args, string(*normalizedFilter.Status))
	}

	query += "ORDER BY id DESC\nLIMIT ?"
	args = append(args, normalizedFilter.Limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []task.Task
	for rows.Next() {
		currentTask, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, currentTask)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return tasks, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (task.Task, error) {
	const query = `
SELECT id, title, description, status, created_at, updated_at
FROM tasks
WHERE id = ?
`

	row := r.db.QueryRowContext(ctx, query, id)
	currentTask, err := scanTask(row)
	if err != nil {
		return task.Task{}, err
	}

	return currentTask, nil
}

func (r *Repository) Create(ctx context.Context, value task.Task) (task.Task, error) {
	const query = `
INSERT INTO tasks (title, description, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
`

	result, err := r.db.ExecContext(
		ctx,
		query,
		value.Title,
		value.Description,
		string(value.Status),
		formatTime(value.CreatedAt),
		formatTime(value.UpdatedAt),
	)
	if err != nil {
		return task.Task{}, fmt.Errorf("insert task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return task.Task{}, fmt.Errorf("get last insert id: %w", err)
	}

	value.ID = id
	return value, nil
}

func (r *Repository) Update(ctx context.Context, value task.Task) (task.Task, error) {
	const query = `
UPDATE tasks
SET title = ?, description = ?, status = ?, updated_at = ?
WHERE id = ?
`

	result, err := r.db.ExecContext(
		ctx,
		query,
		value.Title,
		value.Description,
		string(value.Status),
		formatTime(value.UpdatedAt),
		value.ID,
	)
	if err != nil {
		return task.Task{}, fmt.Errorf("update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return task.Task{}, fmt.Errorf("count updated rows: %w", err)
	}

	if rowsAffected == 0 {
		return task.Task{}, task.ErrTaskNotFound
	}

	return value, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `
DELETE FROM tasks
WHERE id = ?
`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted rows: %w", err)
	}

	if rowsAffected == 0 {
		return task.ErrTaskNotFound
	}

	return nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanTask(scanner scannable) (task.Task, error) {
	var currentTask task.Task
	var createdAt string
	var updatedAt string

	err := scanner.Scan(
		&currentTask.ID,
		&currentTask.Title,
		&currentTask.Description,
		&currentTask.Status,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return task.Task{}, task.ErrTaskNotFound
		}
		return task.Task{}, fmt.Errorf("scan task: %w", err)
	}

	parsedCreatedAt, err := parseTime(createdAt)
	if err != nil {
		return task.Task{}, err
	}

	parsedUpdatedAt, err := parseTime(updatedAt)
	if err != nil {
		return task.Task{}, err
	}

	currentTask.CreatedAt = parsedCreatedAt
	currentTask.UpdatedAt = parsedUpdatedAt

	return currentTask, nil
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func parseTime(value string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse stored time %q: %w", value, err)
	}

	return parsedTime, nil
}
```

</details>

<details>
<summary>回答例: internal/api/api_integration_test.go</summary>

```go
//go:build integration

package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/miura/go-rest-api/internal/api"
	"github.com/miura/go-rest-api/internal/store/sqlite"
	"github.com/miura/go-rest-api/internal/task"
)

func TestTaskLifecycle_SQLiteBackedAPI_WorksEndToEnd(t *testing.T) {
	router := newIntegrationRouter(t)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	createdTask := createTaskThroughAPI(t, server.URL, map[string]string{
		"title":       "Learn Go",
		"description": "Build a REST API with SQLite",
	})

	updatedTask := updateTaskThroughAPI(t, server.URL, createdTask.ID, map[string]string{
		"status": "done",
	})
	listedTasks := listTasksThroughAPI(t, server.URL, "?status=done&limit=5")
	getResponse := getTaskThroughAPI(t, server.URL, createdTask.ID)
	deleteTaskThroughAPI(t, server.URL, createdTask.ID)
	finalStatusCode := getTaskStatusCode(t, server.URL, createdTask.ID)

	if updatedTask.Status != task.StatusDone {
		t.Fatalf("expected status %q, got %q", task.StatusDone, updatedTask.Status)
	}
	if len(listedTasks) != 1 {
		t.Fatalf("expected 1 listed task, got %d", len(listedTasks))
	}
	if listedTasks[0].ID != createdTask.ID {
		t.Fatalf("expected listed task ID %d, got %d", createdTask.ID, listedTasks[0].ID)
	}
	if getResponse.ID != createdTask.ID {
		t.Fatalf("expected fetched task ID %d, got %d", createdTask.ID, getResponse.ID)
	}
	if finalStatusCode != http.StatusNotFound {
		t.Fatalf("expected status 404 after delete, got %d", finalStatusCode)
	}
}

func newIntegrationRouter(t *testing.T) http.Handler {
	t.Helper()

	db := newSQLiteDatabase(t)
	repository := sqlite.NewRepository(db)
	service := task.NewService(repository)
	logger := slog.New(slog.NewTextHandler(ioDiscard{}, nil))

	return api.NewRouter(api.RouterDependencies{
		Logger:      logger,
		TaskService: service,
	})
}

func newSQLiteDatabase(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "integration.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := sqlite.Migrate(context.Background(), db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	return db
}

func createTaskThroughAPI(t *testing.T, serverURL string, payload map[string]string) task.Task {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	response, err := http.Post(serverURL+"/tasks", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create task through API: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", response.StatusCode)
	}

	var createdTask task.Task
	if err := json.NewDecoder(response.Body).Decode(&createdTask); err != nil {
		t.Fatalf("decode created task: %v", err)
	}

	return createdTask
}

func updateTaskThroughAPI(t *testing.T, serverURL string, taskID int64, payload map[string]string) task.Task {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	request, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/tasks/%d", serverURL, taskID), bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build update request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("update task through API: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var updatedTask task.Task
	if err := json.NewDecoder(response.Body).Decode(&updatedTask); err != nil {
		t.Fatalf("decode updated task: %v", err)
	}

	return updatedTask
}

func listTasksThroughAPI(t *testing.T, serverURL, query string) []task.Task {
	t.Helper()

	response, err := http.Get(serverURL + "/tasks" + query)
	if err != nil {
		t.Fatalf("list tasks through API: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var payload struct {
		Tasks []task.Task `json:"tasks"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}

	return payload.Tasks
}

func getTaskThroughAPI(t *testing.T, serverURL string, taskID int64) task.Task {
	t.Helper()

	response, err := http.Get(fmt.Sprintf("%s/tasks/%d", serverURL, taskID))
	if err != nil {
		t.Fatalf("get task through API: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var currentTask task.Task
	if err := json.NewDecoder(response.Body).Decode(&currentTask); err != nil {
		t.Fatalf("decode get response: %v", err)
	}

	return currentTask
}

func deleteTaskThroughAPI(t *testing.T, serverURL string, taskID int64) {
	t.Helper()

	request, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/tasks/%d", serverURL, taskID), nil)
	if err != nil {
		t.Fatalf("build delete request: %v", err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("delete task through API: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", response.StatusCode)
	}
}

func getTaskStatusCode(t *testing.T, serverURL string, taskID int64) int {
	t.Helper()

	response, err := http.Get(fmt.Sprintf("%s/tasks/%d", serverURL, taskID))
	if err != nil {
		t.Fatalf("get task status code through API: %v", err)
	}
	defer response.Body.Close()

	return response.StatusCode
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) {
	return len(p), nil
}
```

</details>

### 6-7. イテレーション 6: 更新と削除を IT で広げる

次に既存の IT を広げます。

追加する振る舞い:

- `PATCH /tasks/{id}` で status を更新できる
- `DELETE /tasks/{id}` 後に 404 になる

この段階で:

- handler
- service
- repository

の 3 層すべてに変更が入ります。

これは実務でもよくある「仕様追加時の縦切り変更」です。
1 本の failing integration test から入ると、全体の接続ミスを見つけやすいです。

この段階で学ぶこと:

- pointer を使った partial update
- not found の扱い
- service / repository / handler をまたぐ変更

### 6-8. イテレーション 7: `main.go` と設定を仕上げる

最後にアプリ起動まで通します。

実装する場所:

- `internal/config/config.go`
- `cmd/api/main.go`

やること:

- env から設定を読む
- DB を開く
- migration を流す
- router を組み立てる
- graceful shutdown を入れる

ここは厳密な TDD がやややりづらい箇所です。
そのため、この教材では「内側は TDD、配線の最後だけ薄く実装」で進めます。
実務でもこの割り切りは普通にあります。

理由:

- `main.go` はロジックというより wiring の責務が中心
- テスト可能性より、読みやすく薄く保つことの方が重要
- ここまでで内側の振る舞いが固まっていれば、最後の配線は比較的安全に進められる

完成版の参照:

- [internal/config/config.go](../reference/complete-app/internal/config/config.go)
- [cmd/api/main.go](../reference/complete-app/cmd/api/main.go)

<details>
<summary>回答例: internal/config/config.go</summary>

```go
package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Addr            string
	DBPath          string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	readTimeout, err := durationEnv("APP_READ_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}

	writeTimeout, err := durationEnv("APP_WRITE_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := durationEnv("APP_SHUTDOWN_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Addr:            stringEnv("APP_ADDR", ":8080"),
		DBPath:          stringEnv("APP_DB_PATH", "var/app.db"),
		ReadTimeout:     readTimeout,
		WriteTimeout:    writeTimeout,
		ShutdownTimeout: shutdownTimeout,
	}, nil
}

func stringEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}

	return value, nil
}
```

</details>

<details>
<summary>回答例: cmd/api/main.go</summary>

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/miura/go-rest-api/internal/api"
	"github.com/miura/go-rest-api/internal/config"
	"github.com/miura/go-rest-api/internal/store/sqlite"
	"github.com/miura/go-rest-api/internal/task"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if err := ensureDirectory(cfg.DBPath); err != nil {
		return fmt.Errorf("prepare database directory: %w", err)
	}

	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open sqlite database: %w", err)
	}
	defer db.Close()

	migrationCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := sqlite.Migrate(migrationCtx, db); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	taskService := task.NewService(sqlite.NewRepository(db))
	handler := api.NewRouter(api.RouterDependencies{
		Logger:      logger,
		TaskService: taskService,
	})

	server := &http.Server{
		Addr:         cfg.Addr,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  30 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("starting api server", "addr", cfg.Addr, "db_path", cfg.DBPath)
		serverErrors <- server.ListenAndServe()
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("listen and serve: %w", err)
	case <-signalCtx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}

	return nil
}

func ensureDirectory(dbPath string) error {
	dir := filepath.Dir(dbPath)
	if dir == "." {
		return nil
	}

	return os.MkdirAll(dir, 0o755)
}
```

</details>

## 7. まずどこに何を書くか

### 7-1. `internal/task/`

ここには domain model と service を置きます。

- `Task`
- `Status`
- `Filter`
- `CreateInput`
- `UpdateInput`
- `Repository interface`
- `Service`

### 7-2. `internal/api/`

ここには HTTP 層を置きます。

- handler
- router
- middleware

### 7-3. `internal/store/sqlite/`

ここには SQLite の repository 実装を置きます。

- `Open`
- `Migrate`
- `Repository`

### 7-4. `cmd/api/`

ここには起動処理を書きます。

- config 読み込み
- DB 初期化
- service と router の配線
- HTTP server 起動
- graceful shutdown

### 7-5. Integration Test

SQLite をつないだ IT は、トップレベルの `integration/` には置きません。
この教材では HTTP router、service、repository、SQLite をまとめて接続する API 境界のテストなので、`internal/api/api_integration_test.go` に置きます。

## 8. 実行コマンド

イテレーションごとに、まず変更範囲だけ回します。

これは実務でも重要です。
毎回いきなり全部回すより、まず変更箇所に近いテストを回した方がフィードバックが速く、失敗原因も追いやすいです。

### 8-1. service を触ったとき

```bash
go test ./internal/task
```

### 8-2. handler を触ったとき

```bash
go test ./internal/api
```

### 8-3. 全 UT を回すとき

```bash
go test ./...
```

### 8-4. IT を回すとき

```bash
go test -tags=integration ./...
```

完成版をすぐ動かしたい場合:

```bash
cd reference/complete-app
go test ./...
go test -tags=integration ./...
make run
```

## 9. 実務っぽく進めるためのコツ

- 1 イテレーション 1 振る舞いに絞る
- まず UT で内側を固め、結合点だけ IT で確認する
- コンパイルを通すことより、「どの振る舞いを固定したいか」を先に決める
- 実装はテストを通す最小限にする
- `Refactor` で初めて構造改善に入る

特に Python 経験者は、最初から完成形を頭の中で大きく作りすぎることがあります。
Go では小さく通してから広げる方がかなりうまくいきます。

## 10. Python 経験者向けの見方

### 10-1. `class` より `struct`

Python では class ベースで組み立てがちですが、Go ではまず `struct` と関数で十分です。
継承はなく、interface で振る舞いの契約を表します。

### 10-2. 例外ではなく `error`

Go は基本的に戻り値で `error` を返します。
冗長に見えても、失敗地点がかなり明示されます。

### 10-3. `None` の代わりに pointer

`PATCH` のように「未指定」と「空文字」を分けたいとき、Go では pointer がよく使われます。

### 10-4. goroutine は乱用しない

Go は並行処理が書きやすいですが、最初の CRUD 学習では増やしすぎない方がよいです。

## 11. 次にやるとよいこと

この教材の次にやるなら、順番としては次がおすすめです。

1. `PUT /tasks/{id}` を追加する
2. pagination を追加する
3. transaction を使う処理を入れる
4. 認証 middleware を入れる
5. Docker / CI / lint を追加する
6. `sqlmock` や Testcontainers も触る

## 12. 一般的な Go バックエンドの作法

- `main` は薄くする
- `標準ライブラリ` と Gin の使い分けは要件次第
- interface は producer 側ではなく consumer 側に置く
- `context.Context` は第一引数で渡す
- JSON decode 時は `DisallowUnknownFields` を検討する
- error は握り潰さず `%w` で包む
- ログには request ID を入れる
- DB をまたぐテストを最低 1 本は入れる

## 13. 完成版を読む順番

完成版を読むなら次の順番がおすすめです。

1. [internal/task/task_test.go](../reference/complete-app/internal/task/task_test.go)
2. [internal/task/service_test.go](../reference/complete-app/internal/task/service_test.go)
3. [internal/api/handler_test.go](../reference/complete-app/internal/api/handler_test.go)
4. [internal/api/api_integration_test.go](../reference/complete-app/internal/api/api_integration_test.go)
5. [internal/task/task.go](../reference/complete-app/internal/task/task.go)
6. [internal/task/service.go](../reference/complete-app/internal/task/service.go)
7. [internal/api/handler.go](../reference/complete-app/internal/api/handler.go)
8. [internal/store/sqlite/task_repository.go](../reference/complete-app/internal/store/sqlite/task_repository.go)
9. [cmd/api/main.go](../reference/complete-app/cmd/api/main.go)
