package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodSkill = `---
name: demo
description: Gunakan skill ini saat commit atau deploy untuk menjaga keamanan kode.
---
Jangan pernah mencetak secret mentah.
Jangan auto-push tanpa konfirmasi.
Detail ada di references/rules.md.
Mendukung OpenCode dan Claude Code.
`

// Skill yang hanya menyebut satu agent: agent-coverage mendapat warn.
const oneAgentSkill = `---
name: demo
description: Gunakan skill ini saat commit atau deploy untuk menjaga keamanan kode.
---
Jangan pernah mencetak secret mentah.
Jangan auto-push tanpa konfirmasi.
Khusus untuk Claude Code.
`

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, c := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func run(t *testing.T, fn func([]string, *bytes.Buffer, *bytes.Buffer) int, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := fn(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func check(args []string, out, errOut *bytes.Buffer) int { return runCheck(args, out, errOut) }

func TestCheckUsesConfigFile(t *testing.T) {
	root := writeFiles(t, map[string]string{"SKILL.md": oneAgentSkill})

	code, out, _ := run(t, check, root)
	if code != 0 || !strings.Contains(out, "! agent-coverage") || strings.Contains(out, "Skor: 100/100") {
		t.Fatalf("tanpa konfigurasi: code=%d\n%s", code, out)
	}

	if err := os.WriteFile(filepath.Join(root, ".skillspruce.yml"), []byte("disable: [agent-coverage]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = run(t, check, root)
	if code != 0 || strings.Contains(out, "agent-coverage  ") || !strings.Contains(out, "Skor: 100/100") {
		t.Fatalf("dengan konfigurasi: code=%d\n%s", code, out)
	}
	if !strings.Contains(out, "Konfigurasi: .skillspruce.yml") || !strings.Contains(out, "Aturan dimatikan: agent-coverage") {
		t.Fatalf("laporan harus menyebut konfigurasi:\n%s", out)
	}

	_, out, _ = run(t, check, "--no-config", root)
	if !strings.Contains(out, "! agent-coverage") {
		t.Fatalf("--no-config harus mengabaikan file:\n%s", out)
	}
}

func TestCheckMinScore(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"SKILL.md":         oneAgentSkill,
		".skillspruce.yml": "min_score: 99\n",
	})
	code, out, errOut := run(t, check, "--ci", root)
	if code != 1 || !strings.Contains(errOut, "di bawah min_score 99") || !strings.Contains(out, "Ambang skor: 99 (TIDAK terpenuhi)") {
		t.Fatalf("code=%d\nout=%s\nerr=%s", code, out, errOut)
	}
	code, _, _ = run(t, check, "--ci", "--min-score", "50", root)
	if code != 0 {
		t.Fatalf("--min-score harus menimpa file, code=%d", code)
	}
	code, _, _ = run(t, check, root)
	if code != 0 {
		t.Fatalf("tanpa --ci tidak boleh gagal, code=%d", code)
	}
}

func TestCheckConfigErrors(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"SKILL.md":         goodSkill,
		".skillspruce.yml": "disable: [tidak-ada]\n",
	})
	code, _, errOut := run(t, check, root)
	if code != 2 || !strings.Contains(errOut, "aturan tidak dikenal: tidak-ada") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	code, _, errOut = run(t, check, "--config", filepath.Join(root, "lain.yml"), root)
	if code != 2 || !strings.Contains(errOut, "lain.yml") {
		t.Fatalf("file config hilang: code=%d err=%s", code, errOut)
	}
	code, _, errOut = run(t, check, "--config", "x.yml", "--no-config", root)
	if code != 2 || !strings.Contains(errOut, "bersamaan") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	code, _, errOut = run(t, check, "--warna", root)
	if code != 2 || !strings.Contains(errOut, "opsi tidak dikenal") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
}

func fixCmd(args []string, out, errOut *bytes.Buffer) int { return runFix(args, out, errOut) }

const bareSkill = "# Rilis Aplikasi\n\nMembantu menyiapkan catatan rilis dan menaikkan versi aplikasi.\n"

func TestFixDryRunDoesNotWrite(t *testing.T) {
	root := writeFiles(t, map[string]string{"skills/rilis/SKILL.md": bareSkill, "skills/ok/SKILL.md": goodSkill})
	code, out, errOut := run(t, fixCmd, root)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	if !strings.Contains(out, "--- a/skills/rilis/SKILL.md") || !strings.Contains(out, "+name: rilis") || strings.Contains(out, "skills/ok") {
		t.Fatalf("diff salah:\n%s", out)
	}
	if !strings.Contains(errOut, "1 file punya usulan") {
		t.Fatalf("ringkasan = %s", errOut)
	}
	got, _ := os.ReadFile(filepath.Join(root, "skills/rilis/SKILL.md"))
	if string(got) != bareSkill {
		t.Fatal("dry-run tidak boleh mengubah file")
	}
	code2, out2, _ := run(t, fixCmd, "--dry-run", root)
	if code2 != 0 || out2 != out {
		t.Fatal("--dry-run eksplisit harus sama dengan bawaan")
	}
}

func TestFixWriteThenCheckPasses(t *testing.T) {
	root := writeFiles(t, map[string]string{"skills/rilis/SKILL.md": bareSkill})
	file := filepath.Join(root, "skills/rilis/SKILL.md")
	if err := os.Chmod(file, 0o640); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, fixCmd, "--write", file)
	if code != 0 || !strings.Contains(out, "diperbarui: SKILL.md") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	info, _ := os.Stat(file)
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("izin file berubah: %v", info.Mode().Perm())
	}
	_, report, _ := run(t, check, "--format", "json", root)
	for _, id := range []string{`"id":"frontmatter","title":"Frontmatter valid","status":"pass"`, `"id":"description","title":"Deskripsi spesifik","status":"pass"`} {
		if !strings.Contains(report, id) {
			t.Fatalf("setelah --write, %s belum lolos:\n%s", id, report)
		}
	}
	_, out, errOut = run(t, fixCmd, root)
	if out != "" || !strings.Contains(errOut, "tidak ada usulan") {
		t.Fatalf("jalankan ulang harus tanpa usulan: out=%s err=%s", out, errOut)
	}
}

func TestFixRespectsConfigAndFlags(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"SKILL.md":         "---\ndescription: pendek\n---\n# Demo\n\nMenyusun changelog dari commit.\n",
		".skillspruce.yml": "disable: [description]\n",
	})
	_, out, _ := run(t, fixCmd, root)
	if !strings.Contains(out, "+name: ") || strings.Contains(out, "+description") {
		t.Fatalf("description dimatikan, hanya name yang boleh diusulkan:\n%s", out)
	}
	code, _, errOut := run(t, fixCmd, "--dry-run", "--write", root)
	if code != 2 || !strings.Contains(errOut, "bersamaan") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	empty := writeFiles(t, map[string]string{"AGENTS.md": "# agent\n"})
	_, _, errOut = run(t, fixCmd, empty)
	if !strings.Contains(errOut, "tidak ada SKILL.md") {
		t.Fatalf("err=%s", errOut)
	}
}
