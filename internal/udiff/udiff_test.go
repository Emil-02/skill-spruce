package udiff

import (
	"strings"
	"testing"
)

func TestUnifiedSame(t *testing.T) {
	if got := Unified("a", "b", "x\n", "x\n", 3); got != "" {
		t.Fatalf("teks sama harus kosong: %q", got)
	}
}

func TestUnifiedInsertAtTop(t *testing.T) {
	got := Unified("a/SKILL.md", "b/SKILL.md", "# Judul\nisi\n", "---\nname: demo\n---\n# Judul\nisi\n", 3)
	want := `--- a/SKILL.md
+++ b/SKILL.md
@@ -1,2 +1,5 @@
+---
+name: demo
+---
 # Judul
 isi
`
	if got != want {
		t.Fatalf("diff:\n%s", got)
	}
}

func TestUnifiedSeparateHunks(t *testing.T) {
	var a, b []string
	for i := 1; i <= 20; i++ {
		a = append(a, "baris")
		b = append(b, "baris")
	}
	a[1], b[1] = "lama-1", "baru-1"
	a[17], b[17] = "lama-2", "baru-2"
	got := Unified("a", "b", strings.Join(a, "\n")+"\n", strings.Join(b, "\n")+"\n", 3)
	if strings.Count(got, "@@ -") != 2 {
		t.Fatalf("harus dua hunk:\n%s", got)
	}
	for _, want := range []string{"@@ -1,5 +1,5 @@", "-lama-1", "+baru-1", "@@ -15,6 +15,6 @@", "-lama-2", "+baru-2"} {
		if !strings.Contains(got, want) {
			t.Fatalf("tidak ada %q:\n%s", want, got)
		}
	}
}

func TestUnifiedMergesCloseChanges(t *testing.T) {
	a := "1\n2\n3\n4\n5\n6\n7\n8\n"
	b := "1\nX\n3\n4\n5\n6\nY\n8\n"
	got := Unified("a", "b", a, b, 3)
	if strings.Count(got, "@@ -") != 1 || !strings.Contains(got, "@@ -1,8 +1,8 @@") {
		t.Fatalf("perubahan berdekatan harus satu hunk:\n%s", got)
	}
}
