package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Emil-02/skill-spruce/internal/compare"
	"github.com/Emil-02/skill-spruce/internal/config"
	"github.com/Emil-02/skill-spruce/internal/fix"
	"github.com/Emil-02/skill-spruce/internal/gitref"
	"github.com/Emil-02/skill-spruce/internal/report"
	"github.com/Emil-02/skill-spruce/internal/rules"
	"github.com/Emil-02/skill-spruce/internal/scan"
	"github.com/Emil-02/skill-spruce/internal/score"
	"github.com/Emil-02/skill-spruce/internal/udiff"
)

var version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "check":
		os.Exit(runCheck(os.Args[2:], os.Stdout, os.Stderr))
	case "fix":
		os.Exit(runFix(os.Args[2:], os.Stdout, os.Stderr))
	case "diff":
		os.Exit(runDiff(os.Args[2:], os.Stdout, os.Stderr))
	case "rules":
		for _, r := range rules.All() {
			fmt.Printf("%-16s %-3d %-8s %s\n", r.ID(), r.Weight(), r.Severity(), r.Title())
		}
	case "version":
		fmt.Println("skill-spruce", version)
	case "help", "-h", "--help":
		usage(os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, "skill-spruce: perintah tidak dikenal:", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
}

// flags menampung definisi flag satu perintah. Flag boleh diletakkan sebelum
// atau sesudah argumen posisi.
type flags struct {
	values map[string]*string
	bools  map[string]*bool
}

func (f flags) parse(args []string) ([]string, error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if p, ok := f.values[a]; ok {
			if i+1 >= len(args) {
				return nil, fmt.Errorf("nilai untuk %s tidak ada", a)
			}
			i++
			*p = args[i]
			continue
		}
		if p, ok := f.bools[a]; ok {
			*p = true
			continue
		}
		if len(a) > 1 && a[0] == '-' {
			return nil, fmt.Errorf("opsi tidak dikenal: %s", a)
		}
		pos = append(pos, a)
	}
	return pos, nil
}

// configFlags adalah opsi konfigurasi yang dipakai bersama oleh check, fix, dan diff.
type configFlags struct {
	path     string
	none     bool
	failOn   string
	minScore string
}

func (c *configFlags) register(f flags) {
	f.values["--config"] = &c.path
	f.bools["--no-config"] = &c.none
	f.values["--fail-on"] = &c.failOn
	f.values["--min-score"] = &c.minScore
}

// load memuat konfigurasi (file eksplisit, file di dir, atau bawaan), menerapkan
// flag yang menimpanya, lalu mengembalikan aturan aktif.
func (c configFlags) load(dir string) (config.Config, []rules.Rule, error) {
	cfg := config.Default()
	if c.path != "" && c.none {
		return cfg, nil, fmt.Errorf("--config dan --no-config tidak bisa dipakai bersamaan")
	}
	path := c.path
	if path == "" && !c.none {
		path = config.Find(dir)
	}
	if path != "" {
		loaded, err := config.Load(path)
		if err != nil {
			return cfg, nil, err
		}
		cfg = loaded
	}
	if c.failOn != "" {
		sev, ok := config.ParseSeverity(c.failOn)
		if !ok {
			return cfg, nil, fmt.Errorf("--fail-on tidak valid: %s", c.failOn)
		}
		cfg.FailOn = sev
	}
	if c.minScore != "" {
		v, err := strconv.Atoi(c.minScore)
		if err != nil || v < 0 || v > 100 {
			return cfg, nil, fmt.Errorf("--min-score harus bilangan 0 sampai 100")
		}
		cfg.MinScore = v
	}
	active, err := rules.Active(cfg)
	if err != nil {
		if cfg.Source != "" {
			err = fmt.Errorf("%s: %w", cfg.Source, err)
		}
		return cfg, nil, err
	}
	return cfg, active, nil
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	var (
		format = "text"
		output string
		ci     bool
		cf     configFlags
	)
	f := flags{values: map[string]*string{"--format": &format, "-o": &output, "--output": &output}, bools: map[string]*bool{"--ci": &ci}}
	cf.register(f)
	pos, err := f.parse(args)
	if err != nil {
		return fail(stderr, err)
	}
	if len(pos) > 1 {
		return fail(stderr, fmt.Errorf("argumen tidak dikenal: %s", pos[1]))
	}
	path := "."
	if len(pos) == 1 {
		path = pos[0]
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return fail(stderr, err)
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return fail(stderr, fmt.Errorf("bukan direktori: %s", path))
	}

	cfg, active, err := cf.load(root)
	if err != nil {
		return fail(stderr, err)
	}
	docs, err := scan.Find(root, cfg)
	if err != nil {
		return fail(stderr, err)
	}
	rep := score.Evaluate(docs, active)

	out := stdout
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			return fail(stderr, err)
		}
		defer f.Close()
		out = f
	}
	payload := report.Payload{Root: root, Report: rep, Config: relTo(root, cfg.Source), Disabled: cfg.Disable, MinScore: cfg.MinScore}
	if err := report.Render(out, payload, format); err != nil {
		return fail(stderr, err)
	}
	if !ci {
		return 0
	}
	code := 0
	if score.Breached(rep.Results, cfg.FailOn) {
		fmt.Fprintf(stderr, "skill-spruce: ada temuan gagal dengan severity %s atau lebih tinggi\n", cfg.FailOn)
		code = 1
	}
	if cfg.MinScore > 0 && rep.Score < cfg.MinScore {
		fmt.Fprintf(stderr, "skill-spruce: skor %d di bawah min_score %d\n", rep.Score, cfg.MinScore)
		code = 1
	}
	return code
}

func runFix(args []string, stdout, stderr io.Writer) int {
	var (
		dryRun, write bool
		cf            configFlags
	)
	f := flags{values: map[string]*string{}, bools: map[string]*bool{"--dry-run": &dryRun, "--write": &write}}
	f.values["--config"] = &cf.path
	f.bools["--no-config"] = &cf.none
	pos, err := f.parse(args)
	if err != nil {
		return fail(stderr, err)
	}
	if dryRun && write {
		return fail(stderr, fmt.Errorf("--dry-run dan --write tidak bisa dipakai bersamaan"))
	}
	if len(pos) > 1 {
		return fail(stderr, fmt.Errorf("argumen tidak dikenal: %s", pos[1]))
	}
	path := "."
	if len(pos) == 1 {
		path = pos[0]
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return fail(stderr, err)
	}
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		root = filepath.Dir(root)
	}
	cfg, _, err := cf.load(root)
	if err != nil {
		return fail(stderr, err)
	}
	root, docs, err := scan.Load(path, cfg)
	if err != nil {
		return fail(stderr, err)
	}
	en := fix.Enabled{Frontmatter: !cfg.Disabled("frontmatter"), Description: !cfg.Disabled("description")}

	changed, skills := 0, 0
	for _, doc := range docs {
		if doc.Kind != "skill" {
			continue
		}
		skills++
		full := filepath.Join(root, filepath.FromSlash(doc.Path))
		raw, err := os.ReadFile(full)
		if err != nil {
			return fail(stderr, err)
		}
		dirName := filepath.Base(filepath.Dir(full))
		res := fix.Propose(string(raw), dirName, en)
		for _, m := range res.Manual {
			fmt.Fprintf(stderr, "%s: %s\n", doc.Path, m)
		}
		if res.After == string(raw) {
			continue
		}
		changed++
		if write {
			info, err := os.Stat(full)
			if err != nil {
				return fail(stderr, err)
			}
			if err := os.WriteFile(full, []byte(res.After), info.Mode().Perm()); err != nil {
				return fail(stderr, err)
			}
			fmt.Fprintf(stdout, "diperbarui: %s\n", doc.Path)
			for _, n := range res.Notes {
				fmt.Fprintf(stdout, "  - %s\n", n)
			}
			continue
		}
		for _, n := range res.Notes {
			fmt.Fprintf(stdout, "# %s: %s\n", doc.Path, n)
		}
		fmt.Fprint(stdout, udiff.Unified("a/"+doc.Path, "b/"+doc.Path, string(raw), res.After, 3))
	}

	switch {
	case skills == 0:
		fmt.Fprintln(stderr, "skill-spruce: tidak ada SKILL.md yang bisa diperbaiki")
	case changed == 0:
		fmt.Fprintln(stderr, "skill-spruce: tidak ada usulan perbaikan untuk frontmatter dan description")
	case write:
		fmt.Fprintf(stderr, "skill-spruce: %d file diperbarui; periksa hasilnya dengan git diff\n", changed)
	default:
		fmt.Fprintf(stderr, "skill-spruce: %d file punya usulan perbaikan (belum ada file yang diubah). Periksa kalimat yang diusulkan, lalu jalankan ulang dengan --write untuk menerapkan.\n", changed)
	}
	return 0
}

func runDiff(args []string, stdout, stderr io.Writer) int {
	var (
		format = "text"
		base   string
		ci     bool
		cf     configFlags
	)
	f := flags{values: map[string]*string{"--format": &format, "--base": &base}, bools: map[string]*bool{"--ci": &ci}}
	f.values["--config"] = &cf.path
	f.bools["--no-config"] = &cf.none
	pos, err := f.parse(args)
	if err != nil {
		return fail(stderr, err)
	}

	var oldPath, newPath, oldLabel string
	switch {
	case base != "" && len(pos) <= 1:
		newPath = "."
		if len(pos) == 1 {
			newPath = pos[0]
		}
		exported, cleanup, err := gitref.Export(newPath, base, scan.IsSkillFile)
		if err != nil {
			return fail(stderr, err)
		}
		defer cleanup()
		oldPath, oldLabel = exported, base
		if filepath.Clean(newPath) != "." {
			oldLabel += ":" + filepath.ToSlash(newPath)
		}
	case base == "" && len(pos) == 2:
		oldPath, newPath, oldLabel = pos[0], pos[1], pos[0]
	default:
		return fail(stderr, fmt.Errorf("pakai \"diff LAMA BARU\" atau \"diff --base REF [path]\""))
	}

	newAbs, err := filepath.Abs(newPath)
	if err != nil {
		return fail(stderr, err)
	}
	cfgDir := newAbs
	if info, err := os.Stat(newAbs); err != nil {
		return fail(stderr, err)
	} else if !info.IsDir() {
		cfgDir = filepath.Dir(newAbs)
	}
	cfg, active, err := cf.load(cfgDir)
	if err != nil {
		return fail(stderr, err)
	}

	_, newDocs, err := scan.Load(newPath, cfg)
	if err != nil {
		return fail(stderr, err)
	}
	var oldDocs []scan.Document
	if _, statErr := os.Stat(oldPath); statErr == nil || base == "" {
		if _, oldDocs, err = scan.Load(oldPath, cfg); err != nil {
			return fail(stderr, err)
		}
	}
	// Dua file tunggal dibandingkan satu sama lain walau namanya berbeda.
	if len(oldDocs) == 1 && len(newDocs) == 1 && isFile(oldPath) && isFile(newPath) {
		oldDocs[0].Path = newDocs[0].Path
	}

	newLabel := newPath
	if base != "" {
		newLabel = "working tree"
		if filepath.Clean(newPath) != "." {
			newLabel += ":" + filepath.ToSlash(newPath)
		}
	}
	res := compare.Compare(oldLabel, oldDocs, newLabel, newDocs, active)
	if err := report.RenderDiff(stdout, res, format); err != nil {
		return fail(stderr, err)
	}
	if ci && res.Regression {
		fmt.Fprintln(stderr, "skill-spruce: kualitas skill turun dibanding versi lama")
		return 1
	}
	return 0
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func relTo(root, path string) string {
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if rel, err := filepath.Rel(root, abs); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return path
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "skill-spruce:", err)
	return 2
}

func usage(w io.Writer) {
	fmt.Fprint(w, `skill-spruce — audit kualitas skill untuk AI coding agent

Pemakaian:
  skill-spruce check [path] [opsi]
  skill-spruce fix [path] [--dry-run | --write]
  skill-spruce diff LAMA BARU [opsi]
  skill-spruce diff --base REF [path] [opsi]
  skill-spruce rules
  skill-spruce version

Opsi check:
  --format text|json|sarif|badge      format keluaran (default: text)
  -o, --output FILE                   tulis ke file
  --ci                                keluar kode 1 bila ada temuan di atas ambang
  --fail-on low|medium|high|critical  ambang severity untuk --ci (default: high)
  --min-score N                       --ci juga gagal bila skor di bawah N

Opsi fix:
  --dry-run                           tampilkan usulan sebagai diff tanpa mengubah file (bawaan)
  --write                             terapkan usulan ke file
  fix hanya menyentuh frontmatter (name, description) SKILL.md.

Opsi diff:
  --base REF                          bandingkan path di ref git (mis. origin/main) dengan working tree
  --format text|json                  format keluaran (default: text)
  --ci                                keluar kode 1 bila kualitas turun
  LAMA dan BARU boleh berupa folder atau file skill.

Konfigurasi:
  --config FILE                       pakai file konfigurasi tertentu
  --no-config                         abaikan .skillspruce.yml
  Tanpa opsi di atas, .skillspruce.yml di akar path dipakai bila ada.
  Flag --fail-on dan --min-score menimpa nilai di file.

Contoh:
  skill-spruce check .
  skill-spruce check --format badge -o badge.svg .
  skill-spruce check --ci --fail-on high --min-score 80 .
  skill-spruce fix . > usulan.patch
  skill-spruce fix --write skills/rilis/SKILL.md
  skill-spruce diff --base origin/main --ci .
`)
}
