package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// staticDirs は、src/ からそのまま出力先にコピーするディレクトリ。
var staticDirs = []string{"css", "js", "img"}

var emphasisPattern = regexp.MustCompile(`\*\*(.+?)\*\*`)

// run は、dataDir と srcDir から、サイトを outDir に生成する。
func run(dataDir, srcDir, outDir string) error {
	page, err := loadPage(dataDir)
	if err != nil {
		return err
	}
	html, err := render(srcDir, page)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("出力先を作成できない: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), html, 0o644); err != nil {
		return fmt.Errorf("index.html を書き込めない: %w", err)
	}
	for _, dir := range staticDirs {
		if err := os.CopyFS(filepath.Join(outDir, dir), os.DirFS(filepath.Join(srcDir, dir))); err != nil {
			return fmt.Errorf("%s をコピーできない: %w", dir, err)
		}
	}
	return nil
}

// render は、srcDir のテンプレートに page を流し込んだ HTML を返す。
func render(srcDir string, page Page) ([]byte, error) {
	funcs := template.FuncMap{
		"icon":     iconLoader(os.DirFS(filepath.Join(srcDir, "icons"))),
		"emphasis": emphasis,
	}
	tmpl, err := template.New("index.html").Funcs(funcs).ParseFiles(filepath.Join(srcDir, "index.html"))
	if err != nil {
		return nil, fmt.Errorf("テンプレートを解析できない: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, page); err != nil {
		return nil, fmt.Errorf("テンプレートを描画できない: %w", err)
	}
	return buf.Bytes(), nil
}

// iconLoader は、名前に対応する SVG を、ページに埋め込む形で返す関数を作る。
func iconLoader(icons fs.FS) func(string) (template.HTML, error) {
	return func(name string) (template.HTML, error) {
		svg, err := fs.ReadFile(icons, name+".svg")
		if err != nil {
			return "", fmt.Errorf("アイコン %q がない: %w", name, err)
		}
		embedded := strings.Replace(string(svg), "<svg ", `<svg class="icon" aria-hidden="true" `, 1)
		// アイコンはリポジトリで管理するファイルなので、エスケープしない。
		return template.HTML(strings.TrimSpace(embedded)), nil
	}
}

// emphasis は、text をエスケープして、**…** で囲んだ部分を強調にする。
func emphasis(text string) template.HTML {
	escaped := template.HTMLEscapeString(text)
	return template.HTML(emphasisPattern.ReplaceAllString(escaped, `<span class="strong">$1</span>`))
}
