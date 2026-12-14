package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseFull(t *testing.T) {
	cfg, err := Parse([]byte(`# konfigurasi skill-spruce
fail_on: critical
min_score: 80   # ambang untuk --ci

disable:
  - agent-coverage
  - "progressive"
weights:
  description: 30
  hard-rules: 5
`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FailOn != SeverityCritical || cfg.MinScore != 80 {
		t.Fatalf("ambang salah: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.Disable, []string{"agent-coverage", "progressive"}) {
		t.Fatalf("disable = %v", cfg.Disable)
	}
	if !reflect.DeepEqual(cfg.Weights, map[string]int{"description": 30, "hard-rules": 5}) {
		t.Fatalf("weights = %v", cfg.Weights)
	}
	if !cfg.Disabled("progressive") || cfg.Disabled("dangerous") {
		t.Fatal("Disabled salah")
	}
}

func TestParseInlineListAndCRLF(t *testing.T) {
	cfg, err := Parse([]byte("disable: [agent-coverage, 'length']\r\nfail_on: low\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Disable, []string{"agent-coverage", "length"}) || cfg.FailOn != SeverityLow {
		t.Fatalf("hasil = %+v", cfg)
	}
}

func TestParseEmptyKeepsDefault(t *testing.T) {
	cfg, err := Parse([]byte("# kosong\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FailOn != SeverityHigh || cfg.MinScore != 0 || len(cfg.Disable) != 0 {
		t.Fatalf("bawaan berubah: %+v", cfg)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"fail_on: berat\n":                  "baris 1: fail_on",
		"min_score: 101\n":                  "min_score",
		"warna: merah\n":                    "kunci tidak dikenal: warna",
		"fail_on: low\nfail_on: high\n":     "baris 2: kunci ganda",
		"weights:\n  description: banyak\n": "baris 2: bobot description",
		"disable:\n  agent-coverage\n":      "baris 2: isi disable",
		"disable:\n\t- agent-coverage\n":    "tab",
		"  description: 10\n":               "baris 1: indentasi",
		"disable: agent-coverage\n":         "daftar",
		"weights:\n  a: 1\n  a: 2\n":        "baris 3: bobot ganda",
		"weights: 10\n":                     "per baris",
		"tanpa titik dua\n":                 "kunci: nilai",
	}
	for input, want := range cases {
		_, err := Parse([]byte(input))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: galat = %v, ingin mengandung %q", input, err, want)
		}
	}
}

func TestValidate(t *testing.T) {
	known := []string{"frontmatter", "description"}
	ok := Config{Disable: []string{"frontmatter"}, Weights: map[string]int{"description": 50}}
	if err := ok.Validate(known); err != nil {
		t.Fatal(err)
	}
	bad := Config{Disable: []string{"typo"}, Weights: map[string]int{"description": 0, "lain": 5}}
	err := bad.Validate(known)
	if err == nil {
		t.Fatal("harus galat")
	}
	for _, want := range []string{"disable: aturan tidak dikenal: typo", "bobot description harus 1 sampai 100", "weights: aturan tidak dikenal: lain"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("galat %q tidak mengandung %q", err, want)
		}
	}
}

func TestFindAndLoad(t *testing.T) {
	dir := t.TempDir()
	if Find(dir) != "" {
		t.Fatal("tidak ada file, Find harus kosong")
	}
	p := filepath.Join(dir, ".skillspruce.yaml")
	if err := os.WriteFile(p, []byte("min_score: 70\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if Find(dir) != p {
		t.Fatalf("Find = %q", Find(dir))
	}
	cfg, err := Load(p)
	if err != nil || cfg.MinScore != 70 || cfg.Source != p {
		t.Fatalf("Load = %+v, %v", cfg, err)
	}
	if err := os.WriteFile(p, []byte("min_score: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), ".skillspruce.yaml: baris 1") {
		t.Fatalf("galat harus menyebut file dan baris: %v", err)
	}
}
