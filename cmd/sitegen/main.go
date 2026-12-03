// sitegen は、https://progrhy.me の静的サイトを生成する。
//
// data/ の YAML(何を載せるか)を src/ のテンプレート(どう見せるか)に流し込み、
// 静的ファイルとあわせて出力先に書き出す。
package main

import (
	"flag"
	"log"
)

func main() {
	dataDir := flag.String("data", "data", "データのディレクトリ")
	srcDir := flag.String("src", "src", "テンプレートと静的ファイルのディレクトリ")
	out := flag.String("out", "site", "生成物の出力先ディレクトリ")
	flag.Parse()

	if err := run(*dataDir, *srcDir, *out); err != nil {
		log.Fatal(err)
	}
}
