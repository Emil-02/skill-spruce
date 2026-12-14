// Package gitref mengekspor file skill dari sebuah ref git ke direktori
// sementara agar bisa dibandingkan dengan working tree.
package gitref

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Export menyalin file skill di path (file atau direktori, relatif ke repo
// tempat path berada) dari ref ke direktori sementara. Kembalian oldPath
// menunjuk salinan path tersebut; bila path belum ada di ref, oldPath tetap
// dikembalikan tetapi tidak ada di disk.
func Export(path, ref string, keep func(string) bool) (oldPath string, cleanup func(), err error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", nil, fmt.Errorf("ref tidak valid: %q", ref)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", nil, err
	}
	dir := abs
	if info, err := os.Stat(abs); err == nil && !info.IsDir() {
		dir = filepath.Dir(abs)
	}
	top, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", nil, fmt.Errorf("%s bukan bagian dari repositori git", path)
	}
	top = strings.TrimSpace(top)
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	if real, err := filepath.EvalSymlinks(top); err == nil {
		top = real
	}
	rel, err := filepath.Rel(top, abs)
	if err != nil || !filepath.IsLocal(rel) && rel != "." {
		return "", nil, fmt.Errorf("%s berada di luar repositori %s", path, top)
	}
	if _, err := git(top, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
		return "", nil, fmt.Errorf("ref tidak ditemukan: %s", ref)
	}

	tmp, err := os.MkdirTemp("", "skill-spruce-base-")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { os.RemoveAll(tmp) }
	oldPath = filepath.Join(tmp, rel)

	relSlash := filepath.ToSlash(rel)
	if relSlash != "." {
		if _, err := git(top, "cat-file", "-e", ref+":"+relSlash); err != nil {
			// Path belum ada di ref: versi lama dianggap tanpa file skill.
			return oldPath, cleanup, nil
		}
	}
	cmd := exec.Command("git", "-C", top, "archive", "--format=tar", ref, "--", relSlash)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("git archive gagal: %s", strings.TrimSpace(stderr.String()))
	}
	if err := extract(bytes.NewReader(out), tmp, keep); err != nil {
		cleanup()
		return "", nil, err
	}
	return oldPath, cleanup, nil
}

const maxFile = 200 << 10

func extract(r io.Reader, dst string, keep func(string) bool) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("arsip git tidak terbaca: %w", err)
		}
		name := filepath.FromSlash(h.Name)
		if h.Typeflag != tar.TypeReg || !filepath.IsLocal(name) || h.Size > maxFile || !keep(h.Name) {
			continue
		}
		full := filepath.Join(dst, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(tr, maxFile))
		if err != nil {
			return err
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			return err
		}
	}
}

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return string(out), err
}
