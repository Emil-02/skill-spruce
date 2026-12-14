package scan

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Emil-02/skill-spruce/internal/config"
)

type Document struct {
	Path        string `json:"path"`
	Kind        string `json:"kind"`
	Frontmatter string `json:"frontmatter"`
	Body        string `json:"body"`
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "dist": true, "build": true,
	"vendor": true, "coverage": true, "testdata": true, "examples": true,
}

func Find(root string, cfg config.Config) ([]Document, error) {
	var docs []Document
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			hidden := strings.HasPrefix(d.Name(), ".") && d.Name() != "."
			allowedHidden := d.Name() == ".cursor" || d.Name() == ".opencode" || d.Name() == ".claude" || d.Name() == ".gemini"
			if path != root && (skipDirs[d.Name()] || hidden && !allowedHidden) {
				return filepath.SkipDir
			}
			return nil
		}
		if !IsSkillFile(path) {
			return nil
		}
		doc, ok := read(root, path)
		if ok {
			docs = append(docs, doc)
		}
		return nil
	})
	return docs, err
}

const maxSize = 200 << 10

// read memuat satu file skill. File yang terlalu besar, tidak terbaca, atau
// dibuat otomatis oleh Next.js dilewati.
func read(root, path string) (Document, bool) {
	info, err := os.Stat(path)
	if err != nil || info.Size() > maxSize {
		return Document{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Document{}, false
	}
	text := string(raw)
	if strings.Contains(text, "BEGIN:nextjs-agent-rules") {
		return Document{}, false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}
	kind := "agents"
	if strings.EqualFold(filepath.Base(path), "skill.md") {
		kind = "skill"
	}
	fm, body := splitFrontmatter(text)
	return Document{Path: filepath.ToSlash(rel), Kind: kind, Frontmatter: fm, Body: body}, true
}

// Load memindai direktori, atau memuat satu file bila path menunjuk file.
// root adalah direktori acuan untuk Path relatif di setiap dokumen.
func Load(path string, cfg config.Config) (root string, docs []Document, err error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", nil, err
	}
	if info.IsDir() {
		docs, err := Find(abs, cfg)
		return abs, docs, err
	}
	root = filepath.Dir(abs)
	doc, ok := read(root, abs)
	if !ok {
		return root, nil, fmt.Errorf("tidak dapat membaca %s sebagai file skill", path)
	}
	return root, []Document{doc}, nil
}

// IsSkillFile melaporkan apakah nama file termasuk file instruksi agent yang diaudit.
func IsSkillFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	normalized := "/" + strings.TrimPrefix(filepath.ToSlash(path), "/")
	switch base {
	case "skill.md", "agents.md", "gemini.md", "claude.md":
		return true
	}
	return strings.Contains(normalized, "/.cursor/rules/") && strings.HasSuffix(base, ".mdc")
}

func splitFrontmatter(raw string) (string, string) {
	if !strings.HasPrefix(raw, "---") {
		return "", raw
	}
	lines := strings.Split(raw, "\n")
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != "---" {
		return "", raw
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[1:i], "\n"), strings.Join(lines[i+1:], "\n")
		}
	}
	return "", raw
}
