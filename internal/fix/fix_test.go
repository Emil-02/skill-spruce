package fix

import (
	"context"
	"strings"
	"testing"

	"github.com/Emil-02/skill-spruce/internal/rules"
	"github.com/Emil-02/skill-spruce/internal/scan"
)

var all = Enabled{Frontmatter: true, Description: true}

// passes memeriksa bahwa hasil perbaikan lolos aturan frontmatter dan description.
func passes(t *testing.T, text string) {
	t.Helper()
	fmLines, body, ok := split(strings.ReplaceAll(strings.TrimPrefix(text, "\uFEFF"), "\r\n", "\n"))
	if !ok {
		t.Fatalf("hasil tidak punya frontmatter:\n%s", text)
	}
	doc := scan.Document{Kind: "skill", Frontmatter: strings.Join(fmLines, "\n"), Body: body}
	for _, r := range []rules.Rule{rules.Frontmatter{}, rules.Description{}} {
		if res := r.Run(context.Background(), doc); res.Status != "pass" {
			t.Fatalf("%T masih %s (%s) setelah perbaikan:\n%s", r, res.Status, res.Message, text)
		}
	}
	if again := Propose(text, "x", all); again.After != text {
		t.Fatalf("perbaikan tidak idempoten:\n%s\n---\n%s", text, again.After)
	}
}

func TestAddsFrontmatter(t *testing.T) {
	body := "# Rilis Aplikasi\n\nMembantu menyiapkan catatan rilis dan menaikkan versi aplikasi.\n\n## Aturan\n\n- Jangan push otomatis.\n"
	res := Propose(body, "rilis-app", all)
	want := "---\nname: rilis-app\ndescription: >\n" +
		"  Membantu menyiapkan catatan rilis dan menaikkan versi aplikasi. Gunakan\n" +
		"  skill ini saat bekerja dengan rilis Aplikasi.\n---\n" + body
	if res.After != want {
		t.Fatalf("hasil:\n%s\ningin:\n%s", res.After, want)
	}
	if len(res.Notes) != 2 || !strings.Contains(res.Notes[0], "name: rilis-app") {
		t.Fatalf("catatan = %v", res.Notes)
	}
	passes(t, res.After)
}

func TestReplacesPlaceholderKeepsOtherFields(t *testing.T) {
	in := "---\nname: demo\ndescription: Replace with description of the skill\nlicense: MIT\n---\n# Demo\n\nMerapikan impor Go di seluruh proyek tanpa mengubah logika.\n"
	res := Propose(in, "demo", all)
	if !strings.Contains(res.After, "license: MIT\n---\n# Demo") || strings.Contains(res.After, "Replace with") {
		t.Fatalf("hasil:\n%s", res.After)
	}
	if !strings.Contains(res.After, "Merapikan impor Go di seluruh proyek tanpa mengubah logika.") {
		t.Fatalf("paragraf pertama tidak dipakai:\n%s", res.After)
	}
	if res.Notes[0] != "mengganti description placeholder" {
		t.Fatalf("catatan = %v", res.Notes)
	}
	passes(t, res.After)
}

func TestAddsMissingNameOnly(t *testing.T) {
	in := "---\ndescription: Gunakan skill ini saat menulis migrasi database PostgreSQL.\n---\nisi\n"
	res := Propose(in, "migrasi", all)
	want := "---\nname: migrasi\ndescription: Gunakan skill ini saat menulis migrasi database PostgreSQL.\n---\nisi\n"
	if res.After != want {
		t.Fatalf("hasil:\n%s", res.After)
	}
	passes(t, res.After)
}

func TestFillsEmptyNameAndAddsDescriptionAfterName(t *testing.T) {
	in := "---\nname:\nlicense: MIT\n---\n# Lint CSS\n\nMemeriksa gaya CSS sesuai panduan tim.\n"
	res := Propose(in, "lint-css", all)
	if !strings.HasPrefix(res.After, "---\nname: lint-css\ndescription:") || !strings.Contains(res.After, "license: MIT\n---") {
		t.Fatalf("hasil:\n%s", res.After)
	}
	passes(t, res.After)
}

func TestAddsTriggerToBlockDescription(t *testing.T) {
	in := "---\nname: demo\ndescription: >\n  Merapikan berkas konfigurasi YAML\n  di repositori.\nlicense: MIT\n---\n# Konfigurasi YAML\n"
	res := Propose(in, "demo", all)
	if !strings.Contains(res.After, "Merapikan berkas konfigurasi YAML di repositori. Gunakan skill ini saat\n  bekerja dengan konfigurasi YAML.\nlicense: MIT") {
		t.Fatalf("hasil:\n%s", res.After)
	}
	if res.Notes[0] != "menambahkan kalimat pemicu ke description" {
		t.Fatalf("catatan = %v", res.Notes)
	}
	passes(t, res.After)
}

func TestGoodSkillUnchanged(t *testing.T) {
	in := "---\nname: demo\ndescription: Gunakan skill ini saat commit atau deploy untuk menjaga keamanan kode.\n---\nisi\n"
	res := Propose(in, "demo", all)
	if res.After != in || len(res.Notes) != 0 || len(res.Manual) != 0 {
		t.Fatalf("skill baik tidak boleh diubah: %+v", res)
	}
}

func TestPreservesCRLFAndBOM(t *testing.T) {
	in := "\uFEFF# Demo\r\n\r\nMembuat ringkasan perubahan untuk pull request.\r\n"
	res := Propose(in, "demo", all)
	if !strings.HasPrefix(res.After, "\uFEFF---\r\nname: demo\r\n") || strings.Contains(strings.ReplaceAll(res.After, "\r\n", ""), "\n") {
		t.Fatalf("CRLF/BOM tidak dipertahankan: %q", res.After)
	}
	passes(t, res.After)
}

func TestRespectsDisabledRules(t *testing.T) {
	in := "---\ndescription: pendek\n---\n# Demo\n\nMenyusun changelog dari commit konvensional.\n"
	onlyFM := Propose(in, "demo", Enabled{Frontmatter: true})
	if onlyFM.After != "---\nname: demo\ndescription: pendek\n---\n# Demo\n\nMenyusun changelog dari commit konvensional.\n" {
		t.Fatalf("description dimatikan tetapi tetap diubah:\n%s", onlyFM.After)
	}
	onlyDesc := Propose(in, "demo", Enabled{Description: true})
	if strings.Contains(onlyDesc.After, "name:") || !strings.Contains(onlyDesc.After, "Menyusun changelog") {
		t.Fatalf("frontmatter dimatikan tetapi name ditambah:\n%s", onlyDesc.After)
	}
	if none := Propose(in, "demo", Enabled{}); none.After != in {
		t.Fatal("semua dimatikan harus tanpa perubahan")
	}
}

func TestReportsManualWhenNothingToAdd(t *testing.T) {
	in := "---\nname: demo\ndescription: Gunakan saat rilis.\n---\n- langkah satu\n"
	res := Propose(in, "demo", all)
	if res.After != in || len(res.Manual) != 1 {
		t.Fatalf("harus diminta menulis manual: %+v", res)
	}
}

func TestEnglishTrigger(t *testing.T) {
	in := "# Release notes\n\nThis skill drafts release notes from the merged pull requests and the commit log.\n"
	res := Propose(in, "release-notes", all)
	if !strings.Contains(res.After, "Use this skill when working on release notes.") {
		t.Fatalf("hasil:\n%s", res.After)
	}
	passes(t, res.After)
}

func TestDescriptionLines(t *testing.T) {
	if got := descriptionLines("Gunakan saat rilis aplikasi web."); len(got) != 1 {
		t.Fatalf("deskripsi pendek harus satu baris: %v", got)
	}
	if got := descriptionLines("Catatan: gunakan saat rilis."); got[0] != "description: >" {
		t.Fatalf("deskripsi dengan ': ' harus block scalar: %v", got)
	}
	long := strings.Repeat("kata ", 40)
	for _, l := range descriptionLines(long)[1:] {
		if len(l) > 78 || !strings.HasPrefix(l, "  ") {
			t.Fatalf("baris block scalar salah: %q", l)
		}
	}
	if v, _ := scan.FieldValue(strings.Join(descriptionLines("Catatan: a # b"), "\n"), "description"); v != "Catatan: a # b" {
		t.Fatalf("nilai terbaca ulang = %q", v)
	}
}
