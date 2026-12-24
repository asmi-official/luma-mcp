# Luma MCP: menyambungkan AI milik Owner — luma-backend-projek

## Ringkas

Owner menyambungkan AI miliknya sendiri (Claude, ChatGPT, Gemini CLI, Claude Code) ke data usahanya lewat alamat **Luma MCP**.
AI itu selalu lewat backend Luma, hanya bisa **membaca**, dan bisa diputus kapan saja. Ada dua cara masuk: **login Luma** dan
**x-api-key**.

## Untuk user

Menu **Luma AI → Luma MCP** (`/luma-ai/mcp`), khusus **Owner**.

1. Salin **Alamat Luma MCP**.
2. Ikuti **Cara Menyambungkan** untuk aplikasi AI-mu.
   - **Claude** dan **ChatGPT**: tempel alamatnya sebagai konektor. Halaman izin Luma terbuka; klik **Izinkan**.
   - **Claude Code** dan **Gemini CLI**: klik **Buat x-api-key**, beri nama, lalu salin. Key hanya tampil **sekali**.
3. AI yang aktif tampil di **AI yang Tersambung**. **Putuskan** langsung berlaku.

- Halaman bilang belum disiapkan: server Luma belum lengkap pengaturannya. Hubungi Tim IT.
- Key hilang atau bocor: **Putuskan** key itu lalu buat yang baru.
- "Permintaan ini sudah kedaluwarsa. Ulangi dari aplikasi AI-mu.": ulangi dari awal di aplikasi AI.
- "Aplikasi AI ini belum terdaftar. Hapus lalu tambahkan lagi sambungannya.": hapus konektor Luma di aplikasi AI, lalu
  tambahkan lagi.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Alamat dan daftar sambungan | `GET /api/mcp-connections` | `mcp-connections/service.ts` `getMcpConnectionsService` |
| Buat x-api-key (`name`) | `POST /api/mcp-connections` | `createMcpKeyService` |
| Putuskan | `DELETE /api/mcp-connections/{id}` | `deleteMcpConnectionService` |
| Halaman izin: baca / putuskan | `GET` / `POST /api/mcp-connections/authorization` | `mcp-connections/oauth.ts` |
| Pesan dari aplikasi AI | `POST /mcp` | `mcp-connections/public-controller.ts` |
| Login aplikasi AI | `/oauth/register`, `/oauth/authorize`, `/oauth/token`, `/.well-known/*` | `mcp-connections/oauth.ts` |

## Alur

1. Aplikasi AI mengirim pesan ke `/mcp` dengan `X-Api-Key` atau token login.
2. Backend mencari sambungannya setiap kali dan memastikan akunnya masih Owner.
3. Pesan diteruskan ke luma-mcp dengan konteks usaha yang ditandatangani backend.
4. Login: aplikasi mendaftar sendiri, halaman `/hubungkan-ai` meminta izin Owner, lalu token diterbitkan. Access token berlaku
   1 jam; refresh token 30 hari dan sekali pakai.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Bukan Owner | `Hanya Owner yang dapat menyambungkan AI ke data usaha` | 403 | `mcp-connections/service.ts` |
| 2 | Nama key | `Validasi gagal` + `Nama key wajib diisi` / `Nama key maksimal 60 karakter` | 400 | idem |
| 3 | Sambungan tidak ada | `Sambungan tidak ditemukan` | 404 | idem |
| 4 | Permintaan izin lewat waktu | `Validasi gagal` + `Permintaan ini sudah kedaluwarsa. Ulangi dari aplikasi AI-mu.` | 400 | `mcp-connections/oauth.ts` |
| 5 | Aplikasi tidak dikenal | `Aplikasi AI ini belum terdaftar. Hapus lalu tambahkan lagi sambungannya.` | 400 | idem |
| 6 | Token login tidak berlaku | `Kode tidak berlaku` / `Refresh token tidak berlaku` / `Kode atau refresh token sudah tidak berlaku` | 400 | idem |
| 7 | Server belum lengkap | `Luma MCP belum disiapkan di server ini` / `Alamat publik HTTPS backend belum diatur` / `FRONTEND_URL belum diatur di server` | 503 | `clients/luma-mcp.ts`, `mcp-connections/*` |
| 8 | luma-mcp tidak bisa dihubungi | `Data Luma sedang tidak bisa dibaca. Coba lagi sebentar lagi.` | 502 | `clients/luma-mcp.ts` |

## Respons

`Berhasil mengambil sambungan AI`, `Key berhasil dibuat` (201, `key` utuh hanya di sini), `Sambungan berhasil diputuskan`,
`Berhasil mengambil permintaan izin`.

## Data yang dicek

`mcp_connections` (`name`, `type` = `key` / `login`, `key_prefix`, `last_used_at`, `expires_at`). Rahasianya disimpan sebagai
hash, jadi tidak bisa ditampilkan ulang. Baris `type = api` di tabel yang sama milik `api-integrasi` dan tidak tampil di sini.

```relasi
Luma MCP | membuka | /luma-ai/mcp
Luma MCP — tombol Buat x-api-key | memanggil | POST /api/mcp-connections
Luma MCP — tombol Putuskan | memanggil | DELETE /api/mcp-connections/{id}
Luma MCP | membuka | /hubungkan-ai
Luma MCP belum disiapkan di server ini | ditangani oleh | Tim IT
Hanya Owner yang dapat menyambungkan AI ke data usaha | ditolak bila | Aturan: hanya Owner yang menyambungkan AI
Luma MCP | dibedakan dengan | AI Connect
Luma MCP | dibedakan dengan | API integrasi
```
