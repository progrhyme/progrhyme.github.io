// sitegen は、https://progrhy.me の静的サイトを生成する。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	out := flag.String("out", "site", "生成物の出力先ディレクトリ")
	flag.Parse()

	if err := run(*out); err != nil {
		log.Fatal(err)
	}
}

// run は、サイトを outDir に生成する。
func run(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("出力先を作成できない: %w", err)
	}
	return nil
}
