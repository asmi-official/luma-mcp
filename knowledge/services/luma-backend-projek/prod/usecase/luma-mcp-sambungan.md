# Luma MCP: menyambungkan AI milik Owner — luma-backend-projek

## Ringkas

Owner menyambungkan AI miliknya sendiri (Claude, ChatGPT, Gemini CLI, Claude Code) ke data usahanya lewat alamat **Luma MCP**.
AI itu selalu lewat backend Luma. Bawaannya hanya bisa **membaca**; Owner boleh mengizinkannya **mengubah** data tertentu, dan
bisa memutusnya kapan saja. Ada dua cara masuk: **login Luma** dan
**x-api-key**.

## Untuk user

Menu **Luma AI → Luma MCP** (`/luma-ai/mcp`), khusus **Owner**.

1. Salin **Alamat Luma MCP**.
2. Ikuti **Cara Menyambungkan** untuk aplikasi AI-mu.
   - **Claude** dan **ChatGPT**: tempel alamatnya sebagai konektor. Halaman izin Luma terbuka; pilih data yang boleh diubah, lalu klik
     **Izinkan**.
   - **Claude Code** dan **Gemini CLI**: klik **Buat x-api-key**, beri nama, pilih izinnya, lalu salin. Key hanya tampil **sekali**.
3. AI yang aktif tampil di **AI yang Tersambung**. **Atur Izin** mengganti izinnya dan **Putuskan** mencabutnya; keduanya
   langsung berlaku.

**Izin.** Semua data bisa dibaca. Per data bisa dipilih **Baca** atau **Baca & ubah**: Produk, Kategori & Satuan, Promo,
Transaksi, Inventory, Pengeluaran, Pemasaran. Metode Pembayaran, Cabang & Dashboard, dan Karyawan hanya bisa dibaca.

**Membuat konten dengan AI sendiri.** Dengan izin Pemasaran **Baca & ubah**, AI itu bisa mendesain gambar postingan, slide, atau
Story sendiri dan menjadwalkannya ke Instagram dan Facebook, tanpa memakai akun AI di AI Connect. Berguna saat akun AI itu gagal
atau limit. Konten itu langsung disetujui dan tayang sesuai jadwalnya, jadi minta AI menunjukkan gambarnya dulu. Hasilnya tampil di
menu Konten.

**Mengerjakan konten yang diminta Luma.** Pilih AI itu di **Dibuat Oleh** pada Buat Konten atau Jadwal Tayang. AI mengambil brief,
topik yang sudah dipakai, momen, hasil postingan sebelumnya, dan gambar contoh gaya, lalu mengirim gambar dan captionnya. Ada dua cara
menyuruhnya, dijelaskan juga di tombol **Buat Konten** pada AI yang tersambung:
- **Dari chat**, untuk semua AI: ketik `/agent-luma-konten`.
- **Dipanggil otomatis**, khusus Claude Pro ke atas: buat tugas terjadwal di Claude dengan pemicu API, lalu tempel **Fire URL** dan
  **Token**-nya. **Matikan** menghentikannya. Bila panggilannya gagal, sebabnya tampil di AI itu dan AI Luma yang membuat kontennya.

AI yang tidak bisa tersambung (misalnya aplikasi Gemini) memakai cara **Manual** di `pemasaran-konten-ai`.

**Mengevaluasi konten dengan AI sendiri.** Semua AI yang tersambung, termasuk yang hanya boleh membaca, bisa diminta mengevaluasi
hasil postingan (misalnya "evaluasi konten Instagram Luma"). AI itu mendapat bahan yang sama persis dengan **Evaluasi AI** milik Luma
(`pemasaran-konten-ai`): per cabang, platform, dan postingan atau Story, postingan 90 hari terakhir yang sudah tayang lebih dari 24 jam
dan punya angka (maksimal 40), diurutkan dari interaksi terbanyak lalu jangkauan, lengkap dengan jangkauan, tayangan, suka, komentar,
dibagikan, dan disimpan. Ia juga mendapat perintah evaluasi yang dipakai AI Luma dan evaluasi terakhir yang ditulis AI Luma, jadi
hasilnya bisa dibandingkan. Perlu minimal 5 postingan terukur per kelompok; sebelum itu AI diberi tahu datanya belum cukup.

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
| Atur Izin (`modules`: `read` / `write` per data) | `PUT /api/mcp-connections/{id}/access` | `updateMcpAccessService` |
| Atur panggilan otomatis (`url`, `token`; `url` kosong = matikan) | `PUT /api/mcp-connections/{id}/callback` | `mcp-connections/callback.ts` `updateCallbackService` |
| Putuskan | `DELETE /api/mcp-connections/{id}` | `deleteMcpConnectionService` |
| Halaman izin: baca / putuskan | `GET` / `POST /api/mcp-connections/authorization` | `mcp-connections/oauth.ts` |
| Pesan dari aplikasi AI | `POST /mcp` | `mcp-connections/public-controller.ts` |
| Login aplikasi AI | `/oauth/register`, `/oauth/authorize`, `/oauth/token`, `/.well-known/*` | `mcp-connections/oauth.ts` |

## Alur

1. Aplikasi AI mengirim pesan ke `/mcp` dengan `X-Api-Key` atau token login.
2. Backend mencari sambungannya setiap kali dan memastikan akunnya masih Owner.
3. Tool milik backend (`luma_api_endpoints`, `luma_api_read`, `luma_content_evaluation`, `luma_api_write`, `luma_preview_images`, `luma_post_images`, `luma_content_requests`,
   `luma_submit_content`) dan perintah `/agent-luma-konten` dijawab
   backend dengan memanggil API Luma sesuai izinnya; perubahannya tercatat sebagai `AI: <nama sambungan>`. Pesan lain diteruskan ke
   luma-mcp dengan konteks usaha yang ditandatangani backend.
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
| 9 | Izin tidak valid | `Validasi gagal` + `Data "{data}" tidak dikenal` / `Izin {data} harus read atau write` / `{data} hanya bisa dibaca lewat API` | 400 | `api-keys/access.ts` |
| 10 | AI mengubah data yang belum diizinkan | `Key ini hanya boleh membaca {data}` / `Owner belum memberi izin mengubah data ini. Izinnya diatur di Luma, menu Luma AI > Luma MCP.` | 403 / hasil tool | `api-keys/access.ts`, `mcp-connections/tools.ts` |
| 11 | Gambar SVG dari AI | `Isi SVG tidak ditemukan` / `SVG maksimal 200000 karakter` / `Gambar {url} bukan file di Luma. Pakai file_url dari Pustaka Aset, brief, atau produk.` / `Waktu tayang wajib diisi` | hasil tool | `marketing-contents/svg.ts`, `mcp-connections/tools.ts` |
| 12 | Panggilan otomatis | `Validasi gagal` + `Alamat panggilan tidak cocok. Salin "Fire URL" dari tugas terjadwal di Claude.` / `Token wajib diisi` / `Token tidak valid. Salin lagi dari Claude.` | 400 | `mcp-connections/callback.ts` |
| 13 | AI mengirim hasil konten | `Permintaan konten tidak ditemukan, atau sudah tidak menunggu gambar` / `Konten ini sudah tidak menunggu gambar` / `Konten ini butuh <n> gambar, yang dikirim <n>` / `Caption wajib diisi` / `Tulis topik kontennya dalam 1-2 kalimat` | hasil tool | `marketing-contents/requests.ts`, `result.ts` |

## Respons

`Berhasil mengambil sambungan AI`, `Key berhasil dibuat` (201, `key` utuh hanya di sini), `Izin AI berhasil disimpan`,
`Sambungan berhasil diputuskan`,
`Berhasil mengambil permintaan izin`.

## Data yang dicek

`mcp_connections` (`name`, `type` = `key` / `login`, `key_prefix`, `access`, `last_used_at`, `expires_at`,
`callback_id`, `callback_error`). Rahasianya disimpan sebagai
hash, jadi tidak bisa ditampilkan ulang. Baris `type = api` di tabel yang sama milik `api-integrasi` dan tidak tampil di sini.

```relasi
Luma MCP | membuka | /luma-ai/mcp
Luma MCP — tombol Buat x-api-key | memanggil | POST /api/mcp-connections
Luma MCP — tombol Atur Izin | memanggil | PUT /api/mcp-connections/{id}/access
Luma MCP — tombol Buat Konten | memanggil | PUT /api/mcp-connections/{id}/callback
Luma MCP — tombol Putuskan | memanggil | DELETE /api/mcp-connections/{id}
Luma MCP | membuka | /hubungkan-ai
Luma MCP belum disiapkan di server ini | ditangani oleh | Tim IT
Hanya Owner yang dapat menyambungkan AI ke data usaha | ditolak bila | Aturan: hanya Owner yang menyambungkan AI
Luma MCP | dibedakan dengan | AI Connect
Luma MCP — evaluasi konten | sama dengan | Evaluasi AI
Luma MCP | dibedakan dengan | API integrasi
```
