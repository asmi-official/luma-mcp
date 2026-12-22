# Skill: upload, daftar, hapus, ekspor, uji kecocokan — middleware-skill-mcp-9router-ai

## Ringkas

**Skill** adalah folder berisi `SKILL.md` (frontmatter `name`, `description`, `keywords` + isi panduan), opsional
`SHORT.md` (versi ringkas untuk model dengan budget kecil) dan `EVAL.yaml` (soal uji). Folder `skills/` (diatur
`PATH_FILE_UPLOAD`) adalah satu-satunya sumber; tidak ada tabel skill. Skill **global**: berlaku untuk semua user.
Index pencarian dibangun ulang saat upload, saat file berubah di disk (`SKILL_WATCH_INTERVAL`), dan saat start.

## Untuk user

Halaman **Skills** web Middleware AI: daftar skill (nama, deskripsi, file, ada `SHORT.md`, ukuran, milik siapa),
**SkillUploadDialog** (upload zip, opsi timpa), pratinjau isi skill seperti yang disisipkan, dan **SkillMatchTester**
(ketik pesan → skill mana yang terpilih dan skornya). Skill juga bisa dibuat atau diimpor dari GitHub lewat chat.

- "Skill sudah ada": pakai opsi timpa (`overwrite=true`), hanya untuk skill milikmu (admin: semua).
- "Kamu hanya bisa menghapus skill milikmu sendiri": skill milik user lain atau skill lama tanpa pemilik hanya bisa
  dihapus admin.
- Skill dihapus dipindah ke `skills/.trash/`, bukan hilang permanen.

## Pemicu

| Aksi | API | Akses |
|---|---|---|
| Daftar | `GET /api/skills` | auth |
| Upload zip (form `file`, `overwrite`) | `POST /api/skills/upload` | auth; pengunggah jadi pemilik |
| Hapus | `DELETE /api/skills/{name}` | identitas user; admin semua, user miliknya |
| Ekspor zip (`names=a,b`) | `GET /api/skills/export` | auth |
| Uji kecocokan (`q`, `limit`, `fallback`, `model`) | `GET /api/skills/match` | auth |
| Pratinjau (`model`, `budget`) | `GET /api/skills/preview/{name}` | auth |

Sumber: `internal/services/skillstore/*`, `internal/services/skillindex/*`, `internal/services/skillfallback/*`.

## Aturan

- `name`: huruf kecil/angka dipisah `-`/`_`, maks. 64, menjadi nama folder. `description` wajib, maks. 1024 (yang
  dicocokkan dengan pesan user). `keywords` membantu bila deskripsi berbahasa Inggris.
- Zip diperiksa: tanpa symlink, tanpa path tidak aman, ukuran dan jumlah file dibatasi, satu nama skill sekali.
- Pemilihan: BM25 atas nama/deskripsi/keywords (atau embedding bila `EMBEDDING_MODEL` diisi), ambang `SKILL_MIN_SCORE`;
  skor ambigu bisa diputuskan pemilih cadangan (model chat user). Hasil seleksi dan skill aktif per percakapan di-cache
  Redis.
- Isi skill dibersihkan dan disesuaikan budget token model (`SKILL_BUDGETS`): penuh, `SHORT.md`, atau dipotong.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Upload gagal dibaca | `Gagal membaca upload` | 400 |
| 2 | Zip rusak / tidak valid | `File zip rusak` / `File zip tidak valid` | 400 |
| 3 | Zip tidak aman | `Zip berisi symlink` / `Zip berisi path yang tidak aman` / `Zip berisi file ganda` | 400 |
| 4 | Zip terlalu besar | `Isi zip terlalu besar` / `Isi zip terlalu banyak` / `File di dalam zip terlalu besar` | 400 |
| 5 | Isi skill | `SKILL.md tidak ditemukan` / `Frontmatter SKILL.md tidak valid` / `Nama skill tidak valid` / `Nama skill ganda di dalam zip` / `Deskripsi skill wajib diisi` / `Deskripsi skill terlalu panjang` | 400 |
| 6 | Sudah ada tanpa timpa | `Skill sudah ada` | 409 |
| 7 | Timpa skill orang lain | `Tidak boleh mengganti skill milik user lain` | 403 |
| 8 | Hapus skill orang lain | `Kamu hanya bisa menghapus skill milikmu sendiri` | 403 |
| 9 | Skill tidak ada | `Skill tidak ditemukan` | 404 |
| 10 | Gangguan | `Gagal memproses skill` / `Gagal menyiapkan skill` | 500 |
| 11 | Query salah | `Validasi gagal` | 400 |

## Data yang dicek

Folder `skills/<nama>/` (`SKILL.md`, `SHORT.md`, `EVAL.yaml`), `skills/.trash/`, Redis (cache seleksi).

```relasi
Skills | membuka | /skills
Skills | memanggil | POST /api/skills/upload
Skill | berisi | SHORT.md
Skill | berisi | EVAL.yaml
POST /v1/chat/completions | membaca dari | Skill
Skill sudah ada | ditolak bila | Aturan: skill dengan nama sama butuh overwrite oleh pemiliknya
Skill | dibedakan dengan | Context pack
Eval skill | membaca dari | EVAL.yaml
```
