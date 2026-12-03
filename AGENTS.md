# AGENTS.md

個人サイト <https://progrhy.me> のリポジトリ。ページを Go で生成し、GitHub Pages で公開する。

## 言語

- 主言語は日本語。ユーザーへの応答、文書、コメント、コミットメッセージは、日本語で書く。
- コマンド、コード、ファイルパス、技術用語は、英語のまま書く。

## 構成

- `cmd/sitegen/`: サイトの生成器(Go)
- `data/`: 載せる内容(YAML)。文章、URL、並び順を持ち、HTML は書かない。説明文の `**…**` は強調になる。
- `src/`: 見せ方(テンプレート、CSS、JavaScript、画像、アイコン)。文章と URL は書かない。
- `site/`: 生成物の出力先。Git で管理せず、手で編集しない。

## コマンド

- `make build`: `site/` を作り直して、サイトを生成する。
- `make test`: `go vet` と `go test` を実行する。
- `make clean`: `site/` を削除する。

## 公開

`main` に push すると、GitHub Actions(`.github/workflows/deploy.yml`)がサイトを生成して、GitHub Pages にデプロイする。
push は公開を伴うので、事前に `make test` と `make build` で確認する。
