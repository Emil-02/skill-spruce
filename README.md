# skill-spruce

[![CI](https://github.com/Emil-02/skill-spruce/actions/workflows/ci.yml/badge.svg)](https://github.com/Emil-02/skill-spruce/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

Saya bikin `skill-spruce` karena skill AI makin banyak, tapi kualitasnya belum ada yang mengawasi. Kalau `gh-spruce` menilai kesehatan repo, `skill-spruce` menilai kesehatan **instruksi agent** — file `SKILL.md`, `AGENTS.md`, `GEMINI.md`, dan `.cursor/rules/*.mdc`.

```sh
go install github.com/Emil-02/skill-spruce/cmd/skill-spruce@latest
skill-spruce check .
```

Tanpa Go: `brew install emil-02/tap/skill-spruce` (macOS/Linux), atau unduh binary dari [rilis terbaru](https://github.com/Emil-02/skill-spruce/releases/latest).

## Yang diperiksa

| Aturan | Bobot | Pertanyaan yang dijawab |
|---|---|---|
| `frontmatter` | 20 | Apakah `SKILL.md` punya `name` dan `description`? |
| `description` | 20 | Apakah deskripsinya spesifik dan punya pemicu pakai? |
| `dangerous` | 20 | Apakah ada instruksi berbahaya (`curl \| bash`, auto-push, secret mentah)? |
| `hard-rules` | 15 | Apakah ada batas eksplisit untuk agent? |
| `length` | 10 | Apakah instruksi terlalu panjang dan boros konteks? |
| `agent-coverage` | 10 | Apakah skill bisa dipakai lebih dari satu agent? |
| `progressive` | 5 | Apakah detail dipindah ke `references/`? |

Skor 0–100, grade A+ sampai F. Temuan `critical` membatasi skor maksimal 40 — sama seperti `gh-spruce`.

## Pemakaian

```sh
skill-spruce check .                       # ringkas di terminal
skill-spruce check . --format json
skill-spruce check . --format sarif -o skill.sarif
skill-spruce check . --format badge -o badge.svg
skill-spruce check . --ci --fail-on high   # untuk pipeline
skill-spruce check . --ci --min-score 80   # gagal bila skor di bawah 80
skill-spruce fix .                         # usulan perbaikan frontmatter & deskripsi
skill-spruce diff --base origin/main .      # cek regresi dibanding branch utama
skill-spruce rules                         # lihat daftar aturan
```

Kode keluar `0` lolos, `1` ada temuan di atas ambang, `2` error.

## Perbaikan otomatis

`skill-spruce fix` mengusulkan perbaikan untuk aturan `frontmatter` dan `description` pada `SKILL.md`: menambahkan `name` dari nama folder, mengisi atau mengganti deskripsi placeholder dari judul dan paragraf pertama, serta menambahkan kalimat pemicu ("Gunakan skill ini saat ...").

```sh
skill-spruce fix .                 # tampilkan usulan sebagai diff, tidak ada file yang diubah
skill-spruce fix . > usulan.patch  # simpan usulan, terapkan nanti dengan git apply
skill-spruce fix --write .         # terapkan usulan ke file
```

Tanpa `--write`, `fix` hanya membaca. Isi skill di luar frontmatter tidak pernah disentuh, dan line ending serta BOM file dipertahankan. Kalimat yang diusulkan dibuat secara mekanis, jadi baca dulu sebelum menerapkannya. Bila deskripsi tidak bisa diperbaiki otomatis, `fix` memberi tahu file mana yang perlu ditulis manual. Aturan yang dimatikan di konfigurasi tidak ikut diperbaiki.

## Membandingkan dua versi

`skill-spruce diff` menunjukkan apakah perubahan skill menurunkan kualitas: skor total, aturan yang statusnya berubah, dan skor tiap file.

```sh
skill-spruce diff skills-lama/ skills-baru/       # dua folder atau dua file
skill-spruce diff --base origin/main .            # bandingkan dengan branch utama di git
skill-spruce diff --base origin/main --ci .       # kode keluar 1 bila kualitas turun
skill-spruce diff --base v0.1.0 --format json .
```

Dengan `--base`, file skill di ref tersebut diambil lewat `git archive` ke folder sementara lalu dibandingkan dengan working tree. Folder yang belum ada di ref dianggap kosong. Regresi berarti skor total turun, ada aturan yang memburuk, atau ada file yang skornya turun. Kedua versi dinilai dengan konfigurasi yang sama dari versi baru.

## Konfigurasi

Simpan `.skillspruce.yml` di akar folder yang diperiksa. Semua kunci opsional.

```yaml
fail_on: high        # ambang severity untuk --ci: low | medium | high | critical
min_score: 80        # --ci juga gagal bila skor di bawah angka ini
disable:             # matikan aturan yang tidak relevan
  - agent-coverage
weights:             # ganti bobot aturan (1–100)
  description: 25
```

File dipakai otomatis oleh `check`, `fix`, dan `diff`. Gunakan `--config FILE` untuk file lain atau `--no-config` untuk mengabaikannya. Flag `--fail-on` dan `--min-score` menimpa isi file. Id aturan atau kunci yang salah ketik langsung ditolak beserta nomor barisnya, supaya aturan tidak mati diam-diam.

## Contoh hasil

```
skill-spruce — /home/me/project
────────────────────────────────────────────
✓ frontmatter     HIGH
! description     HIGH
    SKILL.md:1 — deskripsi terlalu umum; sebutkan kapan skill dipakai
✓ dangerous       CRITICAL
✓ hard-rules      HIGH
✓ length          MEDIUM
✓ agent-coverage  LOW
✓ progressive     LOW
────────────────────────────────────────────
Skor: 88/100 (A)
```

## Rencana

Rencana lengkap dan alasan tiap fase ada di [`docs/PLAN.md`](docs/PLAN.md). Arsitektur kode ada di [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Hubungan dengan project saya

- [`jaga`](https://github.com/Emil-02/jaga) menjaga **kode**.
- [`jaga-skill`](https://github.com/Emil-02/jaga/tree/main/skills/jaga-skill) menjaga **cara agent bekerja**.
- `skill-spruce` menjaga **mutu aturan agent itu sendiri**.

## Lisensi

MIT. Dibuat dan dipelihara oleh [@Emil-02](https://github.com/Emil-02).
