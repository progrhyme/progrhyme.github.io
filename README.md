# progrhyme's site

[English](README_en.md)

progrhyme の個人サイト <https://progrhy.me> のソースです。

## 構成

- `data/`: 載せる内容(YAML)
- `src/`: テンプレート、CSS、JavaScript、画像、アイコン
- `cmd/sitegen/`: `data/` と `src/` からサイトを生成する Go のプログラム
- `site/`: 生成物の出力先(Git で管理しない)

## 開発

[Go](https://go.dev/) と GNU Make が必要です。Go の版は `go.mod` を参照してください。

```sh
make build   # site/ を作り直して、サイトを生成する
make test    # go vet と go test を実行する
make clean   # site/ を削除する
```

生成した `site/index.html` を、ブラウザで開いて確認します。

掲載内容を変えるときは、`data/` の YAML を編集します。説明文の `**…**` は強調になります。

## 公開

GitHub Actions のワークフロー(`.github/workflows/deploy.yml`)で、GitHub Pages にデプロイします。

## クレジット

- デザインは、[Start Bootstrap](https://startbootstrap.com/) のテーマ [Grayscale](https://startbootstrap.com/theme/grayscale)(MIT License)を基にしています。
- アイコンは、[Font Awesome Free](https://fontawesome.com/)([CC BY 4.0](https://fontawesome.com/license/free))を使っています。

## Copyright

Copyright &copy; progrhyme 2018-2026
