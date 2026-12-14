package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

var rank = map[Severity]int{
	SeverityLow: 1, SeverityMedium: 2, SeverityHigh: 3, SeverityCritical: 4,
}

func ParseSeverity(s string) (Severity, bool) {
	v := Severity(s)
	_, ok := rank[v]
	return v, ok
}

func (s Severity) Rank() int { return rank[s] }

// FileNames adalah nama file konfigurasi yang dicari di akar direktori, sesuai urutan.
var FileNames = []string{".skillspruce.yml", ".skillspruce.yaml"}

type Config struct {
	FailOn Severity
	// MinScore 0 berarti tidak ada ambang skor.
	MinScore int
	Disable  []string
	Weights  map[string]int
	// Source adalah path file konfigurasi yang dimuat, kosong bila memakai bawaan.
	Source string
}

func Default() Config {
	return Config{FailOn: SeverityHigh, Weights: map[string]int{}}
}

func (c Config) Disabled(id string) bool {
	for _, d := range c.Disable {
		if d == id {
			return true
		}
	}
	return false
}

// Find mengembalikan path file konfigurasi di dir, atau "" bila tidak ada.
func Find(dir string) string {
	for _, name := range FileNames {
		p := filepath.Join(dir, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg, err := Parse(data)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	cfg.Source = path
	return cfg, nil
}

// Parse membaca subset YAML yang dipakai .skillspruce.yml:
//
//	fail_on: high
//	min_score: 80
//	disable: [agent-coverage]   # atau daftar "- id" di baris berikutnya
//	weights:
//	  description: 25
func Parse(data []byte) (Config, error) {
	cfg := Default()
	seen := map[string]bool{}
	block := ""
	for i, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		n := i + 1
		line := stripComment(raw)
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.Contains(line[:len(line)-len(strings.TrimLeft(line, " \t"))], "\t") {
			return cfg, lineErr(n, "gunakan spasi, bukan tab, untuk indentasi")
		}
		indented := line[0] == ' '
		text := strings.TrimSpace(line)

		if indented {
			switch block {
			case "disable":
				if !strings.HasPrefix(text, "- ") && text != "-" {
					return cfg, lineErr(n, "isi disable harus berupa daftar \"- id-aturan\"")
				}
				id := unquote(strings.TrimSpace(strings.TrimPrefix(text, "-")))
				if id == "" {
					return cfg, lineErr(n, "id aturan kosong")
				}
				cfg.Disable = append(cfg.Disable, id)
			case "weights":
				key, val, ok := splitKey(text)
				if !ok || val == "" {
					return cfg, lineErr(n, "isi weights harus berupa \"id-aturan: bobot\"")
				}
				w, err := strconv.Atoi(val)
				if err != nil {
					return cfg, lineErr(n, fmt.Sprintf("bobot %s harus bilangan bulat", key))
				}
				if _, dup := cfg.Weights[key]; dup {
					return cfg, lineErr(n, "bobot ganda untuk "+key)
				}
				cfg.Weights[key] = w
			default:
				return cfg, lineErr(n, "indentasi tidak terduga")
			}
			continue
		}

		key, val, ok := splitKey(text)
		if !ok {
			return cfg, lineErr(n, "format harus \"kunci: nilai\"")
		}
		if seen[key] {
			return cfg, lineErr(n, "kunci ganda: "+key)
		}
		seen[key] = true
		block = ""
		switch key {
		case "fail_on":
			sev, ok := ParseSeverity(val)
			if !ok {
				return cfg, lineErr(n, "fail_on harus low, medium, high, atau critical")
			}
			cfg.FailOn = sev
		case "min_score":
			v, err := strconv.Atoi(val)
			if err != nil || v < 0 || v > 100 {
				return cfg, lineErr(n, "min_score harus bilangan 0 sampai 100")
			}
			cfg.MinScore = v
		case "disable":
			switch {
			case val == "":
				block = "disable"
			case strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]"):
				for _, item := range strings.Split(val[1:len(val)-1], ",") {
					if id := unquote(strings.TrimSpace(item)); id != "" {
						cfg.Disable = append(cfg.Disable, id)
					}
				}
			default:
				return cfg, lineErr(n, "disable harus berupa daftar, misalnya [agent-coverage]")
			}
		case "weights":
			if val != "" {
				return cfg, lineErr(n, "weights ditulis per baris di bawahnya, misalnya \"  description: 25\"")
			}
			block = "weights"
		default:
			return cfg, lineErr(n, "kunci tidak dikenal: "+key+" (yang didukung: fail_on, min_score, disable, weights)")
		}
	}
	return cfg, nil
}

// Validate memeriksa id aturan dan bobot terhadap daftar aturan yang dikenal.
func (c Config) Validate(known []string) error {
	ok := map[string]bool{}
	for _, id := range known {
		ok[id] = true
	}
	var errs []string
	for _, id := range c.Disable {
		if !ok[id] {
			errs = append(errs, "disable: aturan tidak dikenal: "+id)
		}
	}
	keys := make([]string, 0, len(c.Weights))
	for k := range c.Weights {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, id := range keys {
		w := c.Weights[id]
		switch {
		case !ok[id]:
			errs = append(errs, "weights: aturan tidak dikenal: "+id)
		case w < 1 || w > 100:
			errs = append(errs, fmt.Sprintf("weights: bobot %s harus 1 sampai 100 (pakai disable untuk mematikan)", id))
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func lineErr(n int, msg string) error {
	return fmt.Errorf("baris %d: %s", n, msg)
}

func splitKey(text string) (string, string, bool) {
	i := strings.Index(text, ":")
	if i <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(text[:i]), unquote(strings.TrimSpace(text[i+1:])), true
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

// stripComment menghapus komentar "#" yang berada di awal baris atau didahului spasi.
func stripComment(line string) string {
	for i := 0; i < len(line); i++ {
		if line[i] == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
			return strings.TrimRight(line[:i], " \t")
		}
	}
	return strings.TrimRight(line, " \t")
}
