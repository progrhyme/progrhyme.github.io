package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"
)

// Site は、ページ全体の情報。
type Site struct {
	Title           string `yaml:"title"`
	Description     string `yaml:"description"`
	Author          string `yaml:"author"`
	Copyright       string `yaml:"copyright"`
	GAMeasurementID string `yaml:"ga_measurement_id"`
}

// Profile は、自己紹介の内容。
type Profile struct {
	Heading string   `yaml:"heading"`
	Handle  string   `yaml:"handle"`
	Tagline string   `yaml:"tagline"`
	Bio     []string `yaml:"bio"`
	Social  []Link   `yaml:"social"`
}

// Links は、リンク集の内容。
type Links struct {
	Heading     string    `yaml:"heading"`
	Description string    `yaml:"description"`
	Sections    []Section `yaml:"sections"`
}

// Section は、リンク集の1つのまとまり。
type Section struct {
	Title       string  `yaml:"title"`
	Description string  `yaml:"description"`
	Archived    bool    `yaml:"archived"`
	Groups      []Group `yaml:"groups"`
}

// Group は、Section の中の分類。
type Group struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Links       []Link `yaml:"links"`
}

// Link は、外部へのリンク。
type Link struct {
	Prefix string `yaml:"prefix"`
	Label  string `yaml:"label"`
	URL    string `yaml:"url"`
	Icon   string `yaml:"icon"`
	Note   string `yaml:"note"`
}

// Page は、テンプレートに渡すデータ。
type Page struct {
	Site    Site
	Profile Profile
	Links   Links
}

// loadPage は、dataDir の YAML を読み込んで検査する。
func loadPage(dataDir string) (Page, error) {
	var page Page
	files := []struct {
		name string
		dest any
	}{
		{"site.yaml", &page.Site},
		{"profile.yaml", &page.Profile},
		{"links.yaml", &page.Links},
	}
	for _, f := range files {
		if err := loadYAML(filepath.Join(dataDir, f.name), f.dest); err != nil {
			return Page{}, err
		}
	}
	if err := page.validate(); err != nil {
		return Page{}, err
	}
	return page, nil
}

// loadYAML は、path の YAML を dest に読み込む。知らないキーはエラーにする。
func loadYAML(path string, dest any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("データを開けない: %w", err)
	}
	defer f.Close()

	loader, err := yaml.NewLoader(f, yaml.WithKnownFields())
	if err != nil {
		return fmt.Errorf("%s を読み込めない: %w", path, err)
	}
	if err := loader.Load(dest); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s を読み込めない: %w", path, err)
	}
	return nil
}

// validate は、すべてのリンクに URL があることを確かめる。
func (p Page) validate() error {
	links := p.Profile.Social
	for _, s := range p.Links.Sections {
		for _, g := range s.Groups {
			links = append(links[:len(links):len(links)], g.Links...)
		}
	}
	for _, l := range links {
		if l.URL == "" {
			return fmt.Errorf("url が空のリンクがある: %q", l.Label)
		}
	}
	return nil
}
