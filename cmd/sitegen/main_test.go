package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunCreatesOutputDir(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")

	if err := run(out); err != nil {
		t.Fatalf("run(%q) = %v", out, err)
	}

	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("出力先がない: %v", err)
	}
	if !info.IsDir() {
		t.Errorf("%q がディレクトリでない", out)
	}
}
