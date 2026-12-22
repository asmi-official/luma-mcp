# Memori: context pack dan catatan memori — middleware-skill-mcp-9router-ai

## Ringkas

| | Context pack | Catatan memori |
|---|---|---|
| Tabel | `m_context_packs` | `t_memory_notes` |
| Isi | Fakta tetap: profil bisnis, istilah, aturan | Pengalaman: "dicoba X, hasilnya Y, pelajarannya Z" |
| Penulis | User/admin lewat web/API | Otomatis dari percakapan (usulan), atau manual |
| Disisipkan | **Selalu** (yang `active`) | Hanya yang **cocok** dengan pesan, maks. 2 (`MEMORY_MAX_NOTES`) |
| Kedaluwarsa | Tidak | 90 hari sejak dikonfirmasi (`MEMORY_NOTE_TTL`) |

Keduanya per user (admin melihat semua). Saat chat, yang disisipkan selalu milik user yang chat.

Status catatan:

| Status | Disisipkan? | Masuk lewat |
|---|---|---|
| `proposed` | tidak | ekstraksi otomatis, menunggu diperiksa |
| `active` | ya | `confirm`, atau catatan manual |
| `corrected` | ya | `PUT` (isi diperbaiki) |
| `rejected` | tidak | `reject` |
| `deleted` | tidak | `DELETE` |

## Untuk user

Halaman **Context Packs** (nama maks. 100 dan unik, isi maks. 20.000 karakter, aktif/nonaktif) dan **Memory Notes**
(daftar per status, setujui, tolak, perbaiki, hapus, dan **MemoryMatchTester** untuk melihat catatan mana yang akan
disisipkan untuk sebuah pesan).

- Catatan usulan muncul sendiri setelah chat yang berisi kabar hasil (berhasil, gagal, omzet, rugi, ...). Periksa dan
  setujui agar dipakai.
- "Tidak ada field yang diubah": kirim minimal satu isian yang berubah.

## Pemicu

| Aksi | API |
|---|---|
| Context pack: daftar / buat / detail / ubah / hapus | `GET`/`POST /api/context-packs`, `GET`/`PUT`/`DELETE /api/context-packs/{id}` |
| Catatan: daftar (`status`, `q`, paginasi) | `GET /api/memory-notes` |
| Catatan: uji kecocokan (`q`) | `GET /api/memory-notes/match` |
| Catatan manual (langsung `active`) | `POST /api/memory-notes` (`topic`, `tried`, `result`, `result_source` `user`/`data`, `lesson`) |
| Catatan: detail / koreksi / hapus | `GET`/`PUT`/`DELETE /api/memory-notes/{id}` |
| Setujui / tolak | `POST /api/memory-notes/{id}/confirm`, `/reject` |

Semua butuh identitas user; `{id}` harus UUID. Sumber: `internal/services/contextpack/*`, `internal/services/memorynote/*`.

## Aturan

- Urutan sisipan: skill → context pack → catatan.
- Ekstraksi otomatis memakai key dan model chat user, di latar belakang; bisa dimatikan `MEMORY_EXTRACT_ENABLED=false`.
- `confirm`: `proposed`/`rejected` → `active`; `reject`: `proposed`/`active`/`corrected` → `rejected`.
- Isi catatan yang sama ditolak (409).

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Field salah / `:id` bukan UUID / perubahan status tidak boleh | `Validasi gagal` | 400 |
| 2 | Context pack tidak ada | `Context pack tidak ditemukan` | 404 |
| 3 | Catatan tidak ada | `Catatan memori tidak ditemukan` | 404 |
| 4 | Koreksi tanpa perubahan | `Tidak ada field yang diubah` | 400 |
| 5 | Nama context pack / isi catatan sama | data ganda | 409 |
| 6 | Gangguan | `Gagal mengambil context pack` / `Gagal mengambil catatan memori` / `Gagal mencari catatan memori` | 500 |

## Data yang dicek

`m_context_packs` (`user_id`, `name`, `content`, `active`), `t_memory_notes` (`user_id`, `topic`, `tried`, `result`,
`result_source`, `lesson`, `status`, kolom pencarian teks).

```relasi
Context Packs | membuka | /context-packs
Memory Notes | membuka | /memory-notes
Catatan memori proposed | lalu | Catatan memori active
Catatan memori proposed | lalu | Catatan memori rejected
Catatan memori active | lalu | Catatan memori corrected
Context pack | dibedakan dengan | Catatan memori
POST /v1/chat/completions | menghasilkan | Catatan memori usulan
Catatan memori usulan | sama dengan | Catatan memori proposed
```
