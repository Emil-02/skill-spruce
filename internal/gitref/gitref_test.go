package gitref

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractSkipsUnsafeAndUnwantedEntries(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	add := func(name, body string, typ byte) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: typ}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add("skills/a/SKILL.md", "isi", tar.TypeReg)
	add("../keluar/SKILL.md", "jahat", tar.TypeReg)
	add("/abs/SKILL.md", "jahat", tar.TypeReg)
	add("README.md", "bukan skill", tar.TypeReg)
	add("besar/SKILL.md", strings.Repeat("x", maxFile+1), tar.TypeReg)
	if err := tw.WriteHeader(&tar.Header{Name: "link/SKILL.md", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink}); err != nil {
		t.Fatal(err)
	}
	tw.Close()

	dst := t.TempDir()
	keep := func(name string) bool { return strings.HasSuffix(name, "SKILL.md") }
	if err := extract(&buf, dst, keep); err != nil {
		t.Fatal(err)
	}
	var got []string
	filepath.WalkDir(filepath.Dir(dst), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasPrefix(p, dst) {
			rel, _ := filepath.Rel(dst, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	if len(got) != 1 || got[0] != "skills/a/SKILL.md" {
		t.Fatalf("file yang diekstrak = %v", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dst), "keluar")); err == nil {
		t.Fatal("entri ../ ditulis di luar tujuan")
	}
}

func TestExportRejectsOptionLikeRef(t *testing.T) {
	if _, _, err := Export(".", "--output=/tmp/x", func(string) bool { return true }); err == nil {
		t.Fatal("ref berawalan - harus ditolak")
	}
}
