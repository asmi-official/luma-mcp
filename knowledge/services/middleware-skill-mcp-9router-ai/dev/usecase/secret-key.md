# Secret key user (msk_) — middleware-skill-mcp-9router-ai

## Ringkas

User membuat secret key di halaman **Profil** web Middleware AI untuk dipakai aplikasi lain (mis. ditempel di AI Connect
Luma). Key berawalan `msk_`, ditampilkan **sekali** saat dibuat; yang disimpan hanya hash SHA-256 + `prefix`. Aplikasi
yang memakai key ini bertindak sebagai pemilik key (role selalu `user`).

## Untuk user

Halaman **Profil** → kartu API key: buat key (beri nama, mis. "Luma"), salin saat itu juga, hapus key yang tidak dipakai.
Maksimal 10 key. Key yang dihapus langsung berhenti bekerja (aplikasi yang memakainya mendapat 401; Luma menampilkan
"Secret key middleware ditolak").

## Pemicu

| Aksi | API | Akses |
|---|---|---|
| Daftar | `GET /api/api-keys` | token login saja (`loginOnly`) |
| Buat (`{"name"}`) | `POST /api/api-keys` | token login saja |
| Hapus | `DELETE /api/api-keys/{id}` | token login saja |

Sumber: `internal/services/apikey/*`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Dipanggil dengan key, bukan token login | `Secret key hanya bisa dikelola dari halaman Profil di web middleware` | 403 |
| 2 | Nama kosong | `Nama key wajib diisi` | 400 |
| 3 | Sudah 10 key | `Maksimal 10 secret key; hapus key yang tidak dipakai dulu` | 400 |
| 4 | Key tidak ada | `Secret key tidak ditemukan` | 404 |
| 5 | Gangguan | `Gagal membuat secret key` / `Gagal mengambil secret key` / `Gagal menghapus secret key` | 500 |

## Data yang dicek

`m_api_keys` (`user_id`, `name`, `prefix`, hash key, `last_used_at`).

```relasi
Profil | memanggil | POST /api/api-keys
Secret key user | diatur di | Profil
luma-backend-projek/usecase/ai-connect | membutuhkan | Secret key user
Maksimal 10 secret key; hapus key yang tidak dipakai dulu | ditolak bila | Aturan: maksimal 10 secret key per user
```
