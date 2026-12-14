package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Emil-02/skill-spruce/internal/compare"
)

// RenderDiff menulis hasil perbandingan dua versi dalam format text atau json.
func RenderDiff(w io.Writer, r compare.Result, format string) error {
	switch format {
	case "text":
		return renderDiffText(w, r)
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	default:
		return fmt.Errorf("format tidak dikenal untuk diff: %s (pakai text atau json)", format)
	}
}

func renderDiffText(w io.Writer, r compare.Result) error {
	var b strings.Builder
	line := strings.Repeat("─", 56) + "\n"
	fmt.Fprintf(&b, "skill-spruce diff\n  lama: %s (%d file)\n  baru: %s (%d file)\n", r.Old.Label, r.Old.Files, r.New.Label, r.New.Files)
	b.WriteString(line)
	fmt.Fprintf(&b, "Skor: %d (%s) → %d (%s)  %s\n", r.Old.Score, r.Old.Grade, r.New.Score, r.New.Grade, delta(r.Delta))

	if len(r.Rules) > 0 {
		b.WriteString("\nAturan yang berubah:\n")
		for _, c := range r.Rules {
			mark := "✓"
			if c.Worse {
				mark = "✗"
			}
			fmt.Fprintf(&b, "  %s %-16s %s → %s\n", mark, c.ID, c.Old, c.New)
			if c.Worse && c.Message != "" {
				fmt.Fprintf(&b, "      %s: %s\n", c.File, c.Message)
			}
		}
	}
	if len(r.Files) > 0 {
		b.WriteString("\nFile:\n")
		width := 0
		for _, f := range r.Files {
			width = max(width, len(f.Path))
		}
		for _, f := range r.Files {
			switch {
			case f.Old == nil:
				fmt.Fprintf(&b, "  + %-*s    – → %3d  baru\n", width, f.Path, *f.New)
			case f.New == nil:
				fmt.Fprintf(&b, "  - %-*s  %3d → –    dihapus\n", width, f.Path, *f.Old)
			default:
				fmt.Fprintf(&b, "    %-*s  %3d → %3d  %s\n", width, f.Path, *f.Old, *f.New, delta(*f.New-*f.Old))
			}
		}
	}
	b.WriteString(line)
	switch {
	case r.Regression:
		b.WriteString("Hasil: kualitas turun (regresi)\n")
	case r.Delta > 0 || len(r.Rules) > 0 || len(r.Files) > 0:
		b.WriteString("Hasil: tidak ada regresi\n")
	default:
		b.WriteString("Hasil: tidak ada perubahan\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func delta(d int) string {
	switch {
	case d > 0:
		return fmt.Sprintf("▲ +%d", d)
	case d < 0:
		return fmt.Sprintf("▼ %d", d)
	}
	return "= 0"
}
