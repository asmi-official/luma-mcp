# Katalog error — middleware-skill-mcp-9router-ai

## Cara membaca respons error

`/api/*`:
```json
{"status":"fail","message":"Validasi gagal","errors":[{"field":"id","message":"id harus UUID"}]}
```
`/v1/*` (format OpenAI):
```json
{"error":{"message":"alamat 9Router milik user tidak ada (header X-Router-URL)","type":"invalid_request_error"}}
```
HTTP: 400 input/status tidak boleh, 401 tanpa kredensial / key / token salah, 403 tidak berhak, 404 tidak ada, 409 ganda,
413 body terlalu besar, 429 limit akun AI, 500 server, 502 9Router tidak terjangkau, 503 gangguan sementara, 504 timeout.

## Daftar error

| Pesan persis | HTTP | Usecase | Artinya | Yang bisa dilakukan user |
|---|---|---|---|---|
| `butuh Authorization: Bearer <access_token> (login), secret key dari halaman Profil, atau header X-API-Key` | 401 | `akses-dan-akun` | Tanpa kredensial | Login, atau kirim key |
| `secret key tidak dikenal atau sudah dihapus: buat key baru di halaman Profil web middleware` | 401 | `akses-dan-akun` | Key `msk_` sudah dihapus | Buat key baru di Profil, tempel ulang (Luma: AI Connect) |
| `access token tidak valid atau kedaluwarsa, perbarui lewat /api/auth/refresh` | 401 | `akses-dan-akun` | Sesi habis | Web memperbarui otomatis; bila gagal, login |
| `user di header X-User-Id belum terdaftar di middleware: daftar dulu di web middleware AI, lalu kirim id akun atau email-nya` | 403 | `akses-dan-akun` | User aplikasi pihak ketiga belum daftar | Daftar di web Middleware AI |
| `gagal mengecek secret key, coba lagi sebentar` | 503 | `akses-dan-akun` | Database sibuk | Coba lagi |
| `Email sudah terdaftar` | 409 | `akses-dan-akun` | Email sudah punya akun | Login |
| `Email atau password salah` | 401 | `akses-dan-akun` | Login salah | Ulangi |
| `Refresh token tidak valid atau kedaluwarsa` | 401 | `akses-dan-akun` | Sesi panjang habis | Login ulang |
| `Hanya admin yang boleh mengakses ini` | 403 | `akses-dan-akun` | Halaman/aksi admin | Minta admin |
| `Secret key hanya bisa dikelola dari halaman Profil di web middleware` | 403 | `secret-key` | Kelola key dengan key | Buka Profil web middleware |
| `Maksimal 10 secret key; hapus key yang tidak dipakai dulu` | 400 | `secret-key` | Sudah 10 key | Hapus key lama |
| `alamat 9Router milik user tidak ada (header X-Router-URL)` | 400 | `chat-proxy` | Pengaturan 9Router kosong | Isi alamat 9Router |
| `alamat 9Router mengarah ke jaringan internal (%s), ditolak` | 502 | `chat-proxy` | Alamat lokal/IP privat | Pakai alamat publik 9Router |
| `9Router tidak dapat dihubungi: %s` | 502 | `chat-proxy` | 9Router mati/alamat salah | Cek alamat dan 9Router |
| `body request terlalu besar` | 413 | `chat-proxy` | Lebih dari 20 MB | Kecilkan lampiran |
| `body bukan JSON yang valid` | 400 | `chat-proxy` | Body rusak | Perbaiki request |
| `Skill sudah ada` | 409 | `skill-kelola` | Nama skill sudah ada | Centang timpa (skill milikmu) |
| `Tidak boleh mengganti skill milik user lain` | 403 | `skill-kelola` | Skill orang lain | Pakai nama lain |
| `Kamu hanya bisa menghapus skill milikmu sendiri` | 403 | `skill-kelola` | Skill orang lain | Minta admin |
| `SKILL.md tidak ditemukan` | 400 | `skill-kelola` | Zip tanpa SKILL.md | Perbaiki zip |
| `Frontmatter SKILL.md tidak valid` | 400 | `skill-kelola` | Header YAML salah | Perbaiki `name`/`description` |
| `Zip berisi path yang tidak aman` | 400 | `skill-kelola` | Zip mencurigakan | Buat ulang zip |
| `Skill tidak ditemukan` | 404 | `skill-kelola`, `log-eval-dan-pencarian-web` | Skill tidak ada | Muat ulang |
| `Context pack tidak ditemukan` | 404 | `memori-context-pack-dan-catatan` | Dihapus | Muat ulang |
| `Catatan memori tidak ditemukan` | 404 | `memori-context-pack-dan-catatan` | Dihapus | Muat ulang |
| `Tidak ada field yang diubah` | 400 | `memori-context-pack-dan-catatan` | Koreksi kosong | Ubah isian |
| `pendaftaran klien OAuth tidak ditemukan, ulangi dari /connect` | 400 | `mcp-koneksi` | Login MCP terputus | Ulangi login |
| `MCP_TOKEN_KEY belum diisi` | 500 | `mcp-koneksi` | Server belum dikonfigurasi | Hubungi admin |
| `Pasang MCP dari GitHub belum diaktifkan: MCP_DOCKER_HOST kosong` | 400 | `mcp-pasang-dari-github` | Fitur mati | Hubungi admin |
| `pemasangan ini belum disetujui admin` | 400 | `mcp-pasang-dari-github` | Menunggu persetujuan | Tunggu admin |
| `repo belum dianalisis: jalankan analyze dulu` | 400 | `mcp-pasang-dari-github` | Langkah terlewat | Analisis dulu |
| `Hanya admin yang bisa menyetujui pemasangan MCP` | 403 | `mcp-pasang-dari-github` | Bukan admin | Minta admin |
| `Pemasangan MCP tidak ditemukan` | 404 | `mcp-pasang-dari-github` | Dihapus | Muat ulang |
| `fitur akun AI belum aktif: isi MCP_TOKEN_KEY di .env (openssl rand -hex 32)` | 400 | `akun-ai` | Fitur mati | Hubungi admin |
| `browser login sedang dipakai user lain; coba lagi beberapa menit lagi` | 409 | `akun-ai` | Layar login dipakai | Tunggu beberapa menit |
| `sesi login tidak ditemukan atau kedaluwarsa: mulai login lagi` | 404 | `akun-ai` | Login terlalu lama | Mulai login lagi |
| `tiket layar login tidak berlaku: mulai login lagi` | 403 | `akun-ai` | Tiket sekali pakai habis | Mulai login lagi |
| `provider bawaan tidak bisa dihapus; matikan saja bila tidak dipakai` | 400 | `akun-ai` | Provider bawaan | Nonaktifkan |
| `belum ada akun AI yang bisa membuat video: tambahkan akun Gemini di menu Akun AI, atau tunggu limitnya pulih` | 4xx | `akun-ai` | Tidak ada akun Gemini siap | Tambah/login akun Gemini |
| `limit video akun Gemini habis, coba lagi nanti` | 429 | `akun-ai` | Kuota habis | Tunggu ±12 jam atau tambah akun |
| `limit musik akun Gemini habis, coba lagi nanti` | 429 | `akun-ai` | Kuota habis | Tunggu atau tambah akun |
| `gagal membuat video: %s` | 5xx | `akun-ai` | Gemini gagal | Coba lagi |
| `Gambar tidak ditemukan` | 404 | `gambar` | Dihapus | Muat ulang |
| `Key 9Router wajib` | 401 | `log-eval-dan-pencarian-web` | Eval tanpa key | Isi key 9Router |
| `Pertanyaan uji belum ada` | 400 | `log-eval-dan-pencarian-web` | Skill tanpa EVAL.yaml | Tambah EVAL.yaml |
| `Eval tidak ditemukan` | 404 | `log-eval-dan-pencarian-web` | Dihapus | Muat ulang |
| `Validasi gagal` | 400 | semua | Isian salah (mis. `:id` bukan UUID) | Lihat pesan per kolom |

```relasi
9Router tidak dapat dihubungi: %s | ditangani oleh | Pemilik 9Router
MCP_TOKEN_KEY belum diisi | ditangani oleh | Tim IT
Pasang MCP dari GitHub belum diaktifkan: MCP_DOCKER_HOST kosong | ditangani oleh | Tim IT
```
