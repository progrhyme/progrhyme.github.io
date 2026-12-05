package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	repoData = "../../data"
	repoSrc  = "../../src"
)

func TestRunBuildsRepositorySite(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")

	if err := run(repoData, repoSrc, out); err != nil {
		t.Fatalf("run() = %v", err)
	}

	html, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatalf("index.html がない: %v", err)
	}
	for _, want := range []string{
		"G-STZQQ44XKP",
		"https://progrhy.me/tech-notes/",
		`<span class="strong">@key_amb`,
		`href="#portfolio"`,
		`data-full-name="binqry/binq"`,
		`href="https://github.com/binqry/binq"`,
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("index.html に %q がない", want)
		}
	}
	for _, name := range []string{"css/style.css", "js/common.js", "js/portfolio.js", "img/bg-macro-header.jpg"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("%s がない: %v", name, err)
		}
	}
}

func TestRunRejectsBadData(t *testing.T) {
	tests := []struct {
		name      string
		links     string
		portfolio string
		want      string
	}{
		{name: "知らないキー", links: "headnig: x\n", want: "headnig"},
		{name: "空の url", links: "sections: [{groups: [{links: [{label: x, icon: tag}]}]}]\n", want: "links.yaml: url が空"},
		{name: "存在しないアイコン", links: "sections: [{groups: [{links: [{url: 'https://example.com', icon: nope}]}]}]\n", want: `アイコン "nope" がない`},
		{name: "owner のない repo", portfolio: "items: [{repo: xvoke}]\n", want: "portfolio.yaml: repo が owner/name の形でない"},
		{name: "ポートフォリオの存在しないアイコン", portfolio: "items: [{repo: a/b, icon: nope}]\n", want: `アイコン "nope" がない`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataDir := t.TempDir()
			for name, body := range map[string]string{"site.yaml": "", "profile.yaml": "", "links.yaml": tt.links, "portfolio.yaml": tt.portfolio} {
				if err := os.WriteFile(filepath.Join(dataDir, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			err := run(dataDir, repoSrc, filepath.Join(t.TempDir(), "site"))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run() = %v, %q を含むエラーを期待", err, tt.want)
			}
		})
	}
}

func TestAssetURLChangesWithContent(t *testing.T) {
	url := func(body string) string {
		t.Helper()
		got, err := assetURL(fstest.MapFS{"a.css": {Data: []byte(body)}})("a.css")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if !strings.HasPrefix(url("x"), "a.css?v=") {
		t.Errorf("assetURL() = %q", url("x"))
	}
	if url("x") == url("y") {
		t.Errorf("内容が違うのに同じ URL: %q", url("x"))
	}
	if _, err := assetURL(fstest.MapFS{})("a.css"); err == nil {
		t.Error("ないファイルがエラーにならない")
	}
}

func TestEmphasisEscapes(t *testing.T) {
	got := emphasis("<b> **a&b**")
	want := `&lt;b&gt; <span class="strong">a&amp;b</span>`
	if string(got) != want {
		t.Errorf("emphasis() = %q, want %q", got, want)
	}
}
