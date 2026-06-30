# Go REST API Tutorial Workspace

このリポジトリは、ルートをあなたの学習用ワークスペースとして使う前提です。
進め方は「テストを先に書く」TDD ベースです。

- 教材: `docs/`
- あなたが実装する場所: `cmd/`, `internal/`
- Unit Test の置き場所: テスト対象 package の隣の `*_test.go`
- Integration Test の置き場所: 対象境界に近い package の隣の `*_integration_test.go`
- 完成版の参照実装: `reference/complete-app/`

## 進め方

1. `mise install`
2. `docs/go-rest-api-tutorial.md` を読みながら、ルート配下に自分で TDD で実装する
3. 詰まったときだけ `reference/complete-app/` を見る

## 学習用ワークスペース

今は次のディレクトリだけ置いてあります。
Go では Python の `tests/unit` のように UT を集約せず、基本は対象コードの隣に `*_test.go` を置きます。

- `cmd/api/`
- `internal/config/`
- `internal/api/` と `internal/api/*_test.go`
- `internal/task/` と `internal/task/*_test.go`
- `internal/store/sqlite/`

ここに自分のコードを書いていってください。

## 最初のセットアップ

```bash
mise install
go mod init github.com/yourname/go-rest-api
go mod tidy
```

この 3 つの意味:

- `mise install`
  - `mise.toml` を見て、この repo で使う Go を入れる
- `go mod init ...`
  - ルートを 1 つの Go プロジェクトとして初期化する
- `go mod tidy`
  - import に応じて依存関係を整理する

## 完成版を動かしたい場合

```bash
cd reference/complete-app
go test ./...
go test -tags=integration ./...
make run
```
