package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Site は、サイト全体の情報。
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
	Heading        string    `yaml:"heading"`
	Description    string    `yaml:"description"`
	ArchiveHeading string    `yaml:"archive_heading"`
	Sections       []Section `yaml:"sections"`
}

// HasArchived は、過去の掲載内容があるかを返す。
func (l Links) HasArchived() bool {
	return slices.ContainsFunc(l.Sections, func(s Section) bool { return s.Archived })
}

// Portfolio は、ポートフォリオの内容。
type Portfolio struct {
	Heading       string `yaml:"heading"`
	Description   string `yaml:"description"`
	RepoLinkLabel string `yaml:"repo_link_label"`
	SiteLinkLabel string `yaml:"site_link_label"`
	Items         []Work `yaml:"items"`
}

// Work は、ポートフォリオに載せる1つのリポジトリ。
type Work struct {
	Repo        string `yaml:"repo"`
	Name        string `yaml:"name"`
	Icon        string `yaml:"icon"`
	Language    string `yaml:"language"`
	Description string `yaml:"description"`
	Site        string `yaml:"site"`
}

// DisplayName は、表示する名前を返す。Name がなければ、リポジトリ名にする。
func (w Work) DisplayName() string {
	if w.Name != "" {
		return w.Name
	}
	_, name, _ := strings.Cut(w.Repo, "/")
	return name
}

// RepoURL は、GitHub のリポジトリの URL を返す。
func (w Work) RepoURL() string {
	return "https://github.com/" + w.Repo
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
	Site      Site
	Profile   Profile
	Links     Links
	Portfolio Portfolio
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
		{"portfolio.yaml", &page.Portfolio},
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

// validate は、リンクの URL と repo の形を検査し、エラーにファイル名を付ける。
func (p Page) validate() error {
	if err := validateLinks(p.Profile.Social); err != nil {
		return fmt.Errorf("profile.yaml: %w", err)
	}
	for _, s := range p.Links.Sections {
		for _, g := range s.Groups {
			if err := validateLinks(g.Links); err != nil {
				return fmt.Errorf("links.yaml: %w", err)
			}
		}
	}
	if err := p.Portfolio.validate(); err != nil {
		return fmt.Errorf("portfolio.yaml: %w", err)
	}
	return nil
}

// validateLinks は、すべてのリンクに URL があるかを検査する。
func validateLinks(links []Link) error {
	for _, l := range links {
		if l.URL == "" {
			return fmt.Errorf("url が空のリンクがある: %q", l.Label)
		}
	}
	return nil
}

// validate は、すべての repo が owner/name の形かを検査する。
func (p Portfolio) validate() error {
	for _, w := range p.Items {
		owner, name, _ := strings.Cut(w.Repo, "/")
		if owner == "" || name == "" || strings.Contains(name, "/") {
			return fmt.Errorf("repo が owner/name の形でない: %q", w.Repo)
		}
	}
	return nil
}
