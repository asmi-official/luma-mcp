# Gambar: tool generate_image, /v1/images, Galeri Gambar — middleware-skill-mcp-9router-ai

## Ringkas

Saat pesan chat meminta gambar ("buatkan gambar ..."), model diberi tool bawaan `generate_image`; middleware membuat
gambarnya, menyimpannya di `IMAGE_PATH`, mencatat di `t_generated_images`, dan jawaban berisi
`![alt](BASE_URL/images/<file>)`. Aplikasi lain juga bisa memanggil `POST /v1/images/generations` dan
`POST /v1/images/edits` (gambar dengan bahan, mis. foto produk & logo dari Luma); hasilnya ikut tersimpan di Galeri.
Sumber gambar: **akun AI user** lebih dulu (model `akun-ai`), lalu model gambar akun 9Router user (`GET /v1/models/image`).

## Untuk user

Halaman **Galeri Gambar** (`/gallery`): semua gambar yang pernah dibuat (terbaru dulu), cari di prompt/keterangan,
detail (prompt, model, ukuran, waktu).

- Model gambar ChatGPT (`cx/gpt-image-*`) butuh akun ChatGPT Plus/Pro di 9Router; akun Free ditolak 403
  ("ChatGPT Free plans are not supported").
- `ag/gemini-3.1-flash-image` gratis tapi sering 503 "No capacity available".
- Link gambar dibuka tanpa login (nama file acak).

## Pemicu

| Aksi | API |
|---|---|
| File gambar | `GET /images/{file}` (publik) |
| Daftar (`q`, paginasi) | `GET /api/images` |
| Detail | `GET /api/images/{id}` |
| Buat dari teks | `POST /v1/images/generations` |
| Buat dengan bahan gambar | `POST /v1/images/edits` |

Sumber: `internal/services/imagegen/*`, `internal/clients/images.go`, `internal/clients/image_edit.go`,
`internal/services/proxy/controller.go`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Query/`:id` salah | `Validasi gagal` | 400 |
| 2 | Gambar tidak ada | `Gambar tidak ditemukan` | 404 |
| 3 | Gangguan | `Gagal mengambil daftar gambar` | 500 |

## Data yang dicek

`t_generated_images` (`user_id`, `url`, `file_name`, `prompt`, `revised_prompt`, `alt`, `model`, `mime`, `size_bytes`,
`latency_ms`, `created_at`).

```relasi
Galeri Gambar | membuka | /gallery
POST /v1/chat/completions | memanggil | generate_image
generate_image | menghasilkan | Gambar
POST /v1/images/edits | menghasilkan | Gambar
luma-backend-projek/usecase/pemasaran-konten-ai | memanggil | POST /v1/images/edits
luma-backend-projek/usecase/pemasaran-konten-ai | memanggil | POST /v1/videos/generations
```
