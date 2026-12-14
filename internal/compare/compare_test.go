package compare

import (
	"testing"

	"github.com/Emil-02/skill-spruce/internal/rules"
	"github.com/Emil-02/skill-spruce/internal/scan"
)

func skill(path, desc string) scan.Document {
	return scan.Document{
		Path: path, Kind: "skill",
		Frontmatter: "name: demo\ndescription: " + desc,
		Body:        "Jangan mencetak secret.\nJangan auto-push.\nMendukung OpenCode dan Claude Code.",
	}
}

const good = "Gunakan skill ini saat commit atau deploy untuk menjaga keamanan kode."

func TestRegressionDetected(t *testing.T) {
	old := []scan.Document{skill("a/SKILL.md", good), skill("b/SKILL.md", good)}
	updated := []scan.Document{skill("a/SKILL.md", "Replace with description of the skill and when to use it."), skill("c/SKILL.md", good)}
	r := Compare("lama", old, "baru", updated, rules.All())
	if !r.Regression || r.Delta >= 0 {
		t.Fatalf("harus regresi: %+v", r)
	}
	if len(r.Rules) != 1 || r.Rules[0].ID != "description" || r.Rules[0].Old != "pass" || r.Rules[0].New != "fail" || !r.Rules[0].Worse {
		t.Fatalf("perubahan aturan = %+v", r.Rules)
	}
	if r.Rules[0].File != "a/SKILL.md" || r.Rules[0].Message == "" {
		t.Fatalf("aturan memburuk harus menyebut file dan pesan: %+v", r.Rules[0])
	}
	if len(r.Files) != 3 {
		t.Fatalf("file = %+v", r.Files)
	}
	if f := r.Files[0]; f.Path != "a/SKILL.md" || *f.Old != 100 || *f.New >= 100 {
		t.Fatalf("a = %+v", f)
	}
	if f := r.Files[1]; f.Path != "b/SKILL.md" || f.New != nil {
		t.Fatalf("b harus dihapus: %+v", f)
	}
	if f := r.Files[2]; f.Path != "c/SKILL.md" || f.Old != nil || *f.New != 100 {
		t.Fatalf("c harus baru: %+v", f)
	}
}

func TestImprovementIsNotRegression(t *testing.T) {
	old := []scan.Document{skill("SKILL.md", "pendek")}
	updated := []scan.Document{skill("SKILL.md", good)}
	r := Compare("lama", old, "baru", updated, rules.All())
	if r.Regression || r.Delta <= 0 || len(r.Rules) != 1 || r.Rules[0].Worse {
		t.Fatalf("perbaikan dianggap regresi: %+v", r)
	}
}

func TestPerFileDropIsRegressionEvenIfTotalSame(t *testing.T) {
	bad := skill("b/SKILL.md", "pendek")
	old := []scan.Document{skill("a/SKILL.md", good), bad}
	updated := []scan.Document{skill("a/SKILL.md", "juga pendek"), bad}
	r := Compare("lama", old, "baru", updated, rules.All())
	if r.Delta != 0 || len(r.Rules) != 0 {
		t.Fatalf("skor total dan aturan seharusnya sama: %+v", r)
	}
	if !r.Regression || len(r.Files) != 1 || r.Files[0].Path != "a/SKILL.md" {
		t.Fatalf("penurunan per file harus terdeteksi: %+v", r)
	}
}

func TestIdentical(t *testing.T) {
	docs := []scan.Document{skill("SKILL.md", good)}
	r := Compare("lama", docs, "baru", docs, rules.All())
	if r.Regression || r.Delta != 0 || len(r.Rules) != 0 || len(r.Files) != 0 {
		t.Fatalf("versi sama harus tanpa perubahan: %+v", r)
	}
}
