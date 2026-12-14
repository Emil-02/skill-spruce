package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Emil-02/skill-spruce/internal/compare"
	"github.com/Emil-02/skill-spruce/internal/rules"
	"github.com/Emil-02/skill-spruce/internal/score"
)

func sample() Payload {
	return Payload{
		Root: "/tmp/demo",
		Report: score.Report{
			Score: 88, Grade: "A", Files: []string{"SKILL.md"},
			Results: []rules.Result{{
				ID: "description", Title: "Deskripsi spesifik", Status: "warn",
				Message: "deskripsi terlalu umum", File: "SKILL.md",
			}},
		},
	}
}

func TestRender(t *testing.T) {
	for _, format := range []string{"text", "json", "sarif", "badge"} {
		var buf bytes.Buffer
		if err := Render(&buf, sample(), format); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if buf.Len() == 0 {
			t.Fatalf("%s kosong", format)
		}
		if format == "json" || format == "sarif" {
			var v any
			if err := json.Unmarshal(buf.Bytes(), &v); err != nil {
				t.Fatalf("%s bukan JSON: %v", format, err)
			}
		}
		if format == "badge" && !strings.Contains(buf.String(), "<svg") {
			t.Fatal("bukan SVG")
		}
	}
}

func TestUnknown(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, sample(), "xml"); err == nil {
		t.Fatal("format asing harus error")
	}
}

func TestRenderDiff(t *testing.T) {
	o, n := 100, 60
	r := compare.Result{
		Old:        compare.Side{Label: "main", Score: 100, Grade: "A+", Files: 1},
		New:        compare.Side{Label: "working tree", Score: 60, Grade: "C", Files: 2},
		Delta:      -40,
		Rules:      []compare.RuleChange{{ID: "description", Old: "pass", New: "fail", Worse: true, File: "SKILL.md", Message: "deskripsi masih placeholder"}},
		Files:      []compare.FileChange{{Path: "SKILL.md", Old: &o, New: &n}, {Path: "baru/SKILL.md", New: &n}},
		Regression: true,
	}
	var buf bytes.Buffer
	if err := RenderDiff(&buf, r, "text"); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"Skor: 100 (A+) → 60 (C)  ▼ -40", "✗ description      pass → fail", "SKILL.md: deskripsi masih placeholder", "+ baru/SKILL.md", "baru", "kualitas turun (regresi)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("tidak ada %q:\n%s", want, out)
		}
	}
	buf.Reset()
	if err := RenderDiff(&buf, r, "json"); err != nil {
		t.Fatal(err)
	}
	var back compare.Result
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil || back.Delta != -40 || !back.Regression || back.Files[1].Old != nil {
		t.Fatalf("json: %v %+v", err, back)
	}
	if err := RenderDiff(&buf, r, "sarif"); err == nil {
		t.Fatal("format tidak didukung harus galat")
	}
}
