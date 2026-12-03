# AGENTS.md

個人サイト <https://progrhy.me> のリポジトリ。ページを Go で生成し、GitHub Pages で公開する形に移行中。

## 言語

- 主言語は日本語。ユーザーへの応答、文書、コメント、コミットメッセージは、日本語で書く。
- コマンド、コード、ファイルパス、技術用語は、英語のまま書く。

## 構成

- `cmd/sitegen/`: サイトの生成器(Go)
- `data/`: 載せる内容(YAML)。文章、URL、並び順を持ち、HTML は書かない。説明文の `**…**` は強調になる。
- `src/`: 見せ方(テンプレート、CSS、JavaScript、画像、アイコン)。文章と URL は書かない。
- `site/`: 生成物の出力先。Git で管理せず、手で編集しない。
- `index.html`、`img/`、`js/`、`scss/`、`gulpfile.js`、`package.json`、`package-lock.json`: 作り替え前の gulp 版。作り替えが済むまで、参照用に残す。

## コマンド

- `make build`: `site/` を作り直して、サイトを生成する。
- `make test`: `go vet` と `go test` を実行する。
- `make clean`: `site/` を削除する。

## 公開

現行のサイトは、`master` ブランチの内容を配信している。GitHub Pages の設定上のソースは `src` ブランチである。
`src` に push すると表示が崩れる可能性があるので、push しない。
