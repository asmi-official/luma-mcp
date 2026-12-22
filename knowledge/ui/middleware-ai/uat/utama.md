# Utama: Dashboard, Chat, Galeri — web Middleware AI

## Dashboard (`/`)

Kartu status: **Online**/**Offline** (cek kesehatan server), **Skill terpasang**, **Server MCP terhubung**,
**Request tercatat**, **Catatan menunggu review**.

## Chat (`/chat`)

1. Buka pengaturan chat (**ChatSettings**): **Alamat 9Router** ("Alamat API 9Router milikmu, biasanya diakhiri /v1",
   contoh `https://domain-9router/v1`), **Key 9Router** ("Biaya chat masuk ke akun 9Router ini. Disimpan di browser ini
   saja."), **Model** (mis. `AI-Crypro`), **Streaming**, **System prompt** ("Middleware menaruh skill, context pack, dan
   catatan memori di depan prompt ini.").
2. Ketik pesan, **Lampirkan file** (gambar, PDF, Word, Excel, PowerPoint, CSV), **Kirim**; **Hentikan** untuk
   menghentikan jawaban.
3. Jawaban bisa berisi gambar/video buatan tool, link login MCP, atau form data rahasia MCP.

API: `POST /v1/chat/completions` (header `X-Router-URL`, `X-Router-Key`).

## Galeri Gambar (`/gallery`) dan Galeri Video (`/video-gallery`)

Daftar gambar/video yang pernah dibuat (terbaru dulu), detail (prompt, model, ukuran, waktu). API: `GET /api/images`,
`GET /api/images/{id}`, `GET /api/videos`, `GET /api/videos/{id}`; file `/images/{file}`, `/videos/{file}`.

Detail: `middleware-skill-mcp-9router-ai/usecase/chat-proxy`, `.../usecase/gambar`, `.../usecase/akun-ai`.

```relasi
Chat — tombol Kirim | memanggil | POST /v1/chat/completions
Galeri Gambar | memanggil | GET /api/images
Galeri Video | memanggil | GET /api/videos
Pengaturan chat | berisi | Alamat 9Router
Pengaturan chat | berisi | Key 9Router
```
