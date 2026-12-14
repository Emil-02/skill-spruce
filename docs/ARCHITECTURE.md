# Arsitektur

`skill-spruce` adalah satu binary Go tanpa dependensi eksternal. Ia membaca file dan menulis laporan; satu-satunya perintah yang mengubah file adalah `fix --write`.

```
cmd/skill-spruce   → CLI: check, fix, diff, rules, version
internal/scan      → cari file SKILL.md / AGENTS.md / GEMINI.md / .cursor/rules/*.mdc, baca field frontmatter
internal/rules     → tujuh aturan + interface Rule, penerapan konfigurasi (Active)
internal/score     → agregasi bobot, grade, pembatasan skor kritis
internal/report    → formatter text / json / sarif / badge
internal/config    → parser .skillspruce.yml (subset YAML, tanpa dependensi)
internal/fix       → usulan perbaikan frontmatter dan description
internal/udiff     → unified diff untuk menampilkan usulan
internal/compare   → perbandingan dua versi: skor, aturan, dan file yang berubah
internal/gitref    → ambil file skill dari ref git untuk diff --base
```

## Kontrak aturan

```go
type Rule interface {
    ID() string
    Weight() int
    Severity() config.Severity
    Run(ctx context.Context, doc scan.Document) Result
}
```

Aturan baru tinggal mengimplementasikan interface ini dan didaftarkan di `rules.All()`. Tidak perlu mengubah pemindai maupun pelapor.

## Dokumen yang dipindai

`scan.Document` berisi `Path` (relatif), `Frontmatter`, dan `Body`. Frontmatter dipisahkan dari isi dengan delimiter `---` pada awal file.

## Perhitungan skor

- `pass` → dapat bobot penuh
- `warn` → dapat setengah bobot
- `fail` → dapat nol
- `skip` → tidak dihitung dalam total

`skor = round(earned / total × 100)`. Jika ada `fail` dengan severity `critical`, skor dibatasi maksimal 40.

## Keamanan

Tidak ada jaringan dan tidak ada eksekusi perintah dari konten skill. Satu-satunya program luar yang dijalankan adalah `git` untuk `diff --base`, dengan argumen tetap tanpa shell; ref yang diawali `-` ditolak dan entri arsip di luar folder sementara dilewati. File hanya ditulis oleh `fix --write`, dan hanya bagian frontmatter `SKILL.md` yang diubah. File yang mengandung pola berbahaya hanya dilaporkan, bukan dijalankan.
