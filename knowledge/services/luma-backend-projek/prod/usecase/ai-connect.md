# AI Connect: sambungkan Luma AI ke Middleware AI — luma-backend-projek

## Ringkas

Fitur AI Luma (penulis konten, gambar, video pemasaran) berjalan lewat **Middleware AI**
(`middleware-skill-mcp-9router-ai`). Setiap usaha punya satu **secret key** middleware (`msk_...`), disimpan terenkripsi
di `ai_connector_credentials`:

- **automatic**: dibuat Luma sendiri. Saat AI Connect pertama dibuka, Luma mendaftarkan akun middleware dengan email
  Owner dan password acak, lalu membuat secret key bernama `Luma`.
- **own**: Owner menempel secret key dari akun web Middleware AI miliknya, sehingga akun AI di Luma sama dengan di web
  middleware.

Google Gemini dihubungkan dengan login di layar browser jarak jauh yang dijalankan middleware; Luma hanya meneruskan.
ChatGPT (API OpenAI) dan Claude (API Anthropic) dihubungkan dengan **API key** milik usaha: key dites dulu, lalu disimpan
terenkripsi (AES-256-GCM) di database middleware dan tidak pernah dikirim balik. Tidak ada salinan akun AI di database Luma: daftar akun selalu dibaca dari middleware.

## Untuk user

Menu **Luma AI → AI Connect** (`/luma-ai/ai-connect`): "Hubungkan akun AI supaya Luma AI bisa menulis teks serta membuat
gambar dan video promosi untuk bisnismu." Kartu per layanan AI menunjukkan kemampuan (**Teks**, **Gambar**, **Video**)
dan status akun (**Terhubung**, **Belum dicek**, **Perlu login ulang**, **Bermasalah**, **Nonaktif**, **Belum
terhubung**). Aksi akun: hubungkan (login di layar yang muncul), **Cek Sesi**, **Login Ulang**, aktif/nonaktif,
**Putuskan**. Opsi **Akun Middleware AI dipakai**: tempel secret key `msk_...` dari halaman Profil web Middleware AI;
**Kembali ke akun Luma** untuk berhenti memakainya.

- Hanya **Owner** yang bisa membuka AI Connect.
- **ChatGPT dan Claude**: klik **Hubungkan**, buat API key di situs penyedianya, tempel, lalu **Simpan Key**. Mengganti key:
  **Ganti Key**. Status **Key ditolak** berarti key salah atau sudah dihapus. ChatGPT bisa teks dan gambar, Claude hanya
  teks. Biayanya ditagih penyedianya, terpisah dari langganan ChatGPT Plus/Pro atau Claude Pro/Max.
- Urutan pemakaian: Gemini dulu, lalu ChatGPT, lalu Claude. Bila satu layanan macet atau limit, layanan lain yang terhubung
  mengambil alih.
- Akun AI yang terhubung dipakai lebih dulu untuk **Chat AI** dan **Insight** Dashboard. Tanpa akun sendiri, AI bawaan Luma hanya
  jatah coba: 20 jawaban Chat AI dan 20 insight per usaha. Memutus lalu menyambung lagi tidak mengisi ulang jatahnya.
- "Luma AI belum disambungkan": server Luma belum diisi alamat middleware (`MIDDLEWARE_BASE_URL`). Hubungi admin Luma.
- "Email sudah punya akun Middleware AI": email Owner sudah terdaftar di web Middleware AI, jadi akun otomatis tidak bisa
  dibuat. Buka web Middleware AI → Profil, buat secret key, tempel di AI Connect.
- "Secret key middleware ditolak": key sudah dihapus di web middleware. Buat key baru di Profil web middleware dan
  tempel lagi.
- "AI belum terhubung" saat memakai fitur AI (karyawan): Owner perlu membuka AI Connect sekali.
- "Middleware AI tidak merespons" / "Tidak dapat terhubung ke middleware AI": server middleware sedang bermasalah;
  coba lagi atau hubungi Tim IT.

## Pemicu

| Aksi | API Luma | Diteruskan ke Middleware AI |
|---|---|---|
| Status + daftar layanan & akun | `GET /api/ai-connector` | `GET /api/ai/providers`, `GET /api/ai/accounts`, `GET /api/ai/login` |
| Pakai secret key sendiri | `PUT /api/ai-connector/middleware-key` | uji `GET /api/ai/providers` |
| Kembali ke akun Luma | `DELETE /api/ai-connector/middleware-key` | `POST /api/auth/login` + `POST /api/api-keys` |
| Mulai login akun AI | `POST /api/ai-connector/login` | `POST /api/ai/login` |
| Pantau login | `GET /api/ai-connector/login/{id}` | `GET /api/ai/login/{id}` |
| Batalkan login | `DELETE /api/ai-connector/login/{id}` | `DELETE /api/ai/login/{id}` |
| Simpan / ganti API key (ChatGPT, Claude) | `PUT /api/ai-connector/api-key` | `POST /api/ai/accounts` atau `PATCH /api/ai/accounts/{id}` |
| Cek sesi akun | `POST /api/ai-connector/accounts/{id}/check` | `POST /api/ai/accounts/{id}/check` |
| Aktif/nonaktif akun | `PATCH /api/ai-connector/accounts/{id}` | `PATCH /api/ai/accounts/{id}` |
| Putuskan akun | `DELETE /api/ai-connector/accounts/{id}` | `DELETE /api/ai/accounts/{id}` |
| Layar login (WebSocket noVNC) | `/api/ai-connector/login/vnc?ticket=...` | layar login middleware |

Semua butuh login Owner. Luma memanggil middleware dengan header `X-API-Key: <secret key usaha>`
(`clients/middleware-ai.ts`). Sumber: `ai-connector/service.ts`, `ai-connector/vnc-proxy.ts`.

## Alur

1. Requester harus Owner. Bila `MIDDLEWARE_BASE_URL` kosong → status `configured: false`.
2. Ambil secret key usaha; belum ada → buat akun middleware otomatis (satu proses per usaha sekaligus).
3. Key otomatis yang ditolak middleware diperbarui sendiri (login dengan email + password tersimpan, buat key baru,
   simpan, ulangi sekali).
4. Status: gabungkan layanan dan akun dari middleware. Email Owner sudah punya akun middleware → status
   `existing_account_email` (minta key). Key `own` ditolak → `connected: false` + `last_error`.
5. Simpan key `own`: harus diawali `msk_`; disimpan lalu diuji dalam transaksi yang sama; ditolak → batal (key lama
   tetap). Data akun otomatis tetap disimpan agar bisa kembali.
6. Login akun AI: middleware mengembalikan `vnc_path` bertiket; Luma menggantinya ke alamat proxy Luma. Frontend memantau
   sampai state `saved`.
7. Fitur AI lain (konten, gambar, video) memakai `withBusinessMiddleware`: tidak wajib Owner; bila usaha belum punya
   key dan peminta bukan Owner → "AI belum terhubung".

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Bukan Owner | `Hanya Owner yang dapat mengatur koneksi AI` | 403 | `ai-connector/service.ts` |
| 2 | Key kosong | `Validasi gagal` + `Secret key wajib diisi` | 400 | idem |
| 3 | Key tidak diawali `msk_` | `Validasi gagal` + `Secret key berawalan msk_, salin dari halaman Profil web middleware` | 400 | idem |
| 4 | Email Owner sudah punya akun middleware | `Email sudah punya akun Middleware AI` (field `api_key`: `Email <email> sudah punya akun di Middleware AI. Pakai secret key dari akun itu.`) | 409 | idem |
| 5 | Kembali ke akun Luma padahal tidak memakai key sendiri | `Secret key milikmu belum dipakai` | 404 | idem |
| 6 | Login tanpa layanan/akun | `Validasi gagal` + `Pilih layanan AI yang akan dihubungkan` (field `provider_id`) | 400 | idem |
| 7 | `enabled` bukan boolean | `Validasi gagal` + `enabled harus true atau false` | 400 | idem |
| 8 | Usaha belum punya key, peminta bukan Owner | `AI belum terhubung` (field `ai_connector`: `Luma AI bisnis ini belum tersambung. Minta Owner membuka menu AI Connect sekali.`) | 400 | idem |
| 9 | Middleware 401 (key ditolak) | `Secret key middleware ditolak` (field `api_key`: `Secret key tidak dikenal atau sudah dihapus di middleware. Buat key baru di halaman Profil web middleware, lalu tempel di AI Connect.`) | 400 | `clients/middleware-ai.ts` |
| 10 | Middleware error 5xx | pesan middleware, atau `Middleware menolak permintaan (HTTP <status>)` | 502 | idem |
| 11 | Middleware error 4xx lain | pesan dan `errors` middleware diteruskan | status middleware | idem |
| 12 | Timeout | `Middleware AI tidak merespons, silakan coba lagi` | 504 | idem |
| 13 | Tidak terjangkau | `Tidak dapat terhubung ke middleware AI, pastikan servernya berjalan` | 502 | idem |
| 14 | `MIDDLEWARE_BASE_URL` kosong (fitur AI) | `Luma AI belum disambungkan ke middleware: isi MIDDLEWARE_BASE_URL di .env` | 500 | idem |
| 15 | Simpan API key tanpa layanan | `Validasi gagal` + `Pilih layanan AI yang akan dihubungkan` (field `provider_id`) | 400 | `ai-connector/service.ts` |
| 16 | API key kosong | `Validasi gagal` + `API key wajib diisi` | 400 | idem |
| 17 | API key lebih dari 1000 karakter | `Validasi gagal` + `API key terlalu panjang, salin ulang dari halaman API keys` | 400 | idem |
| 18 | API key ditolak penyedianya | `API key ditolak <layanan>: pastikan key disalin lengkap dan masih aktif` | 400 | middleware `aiaccount/service.go` |

## Aturan bisnis

- Satu API key per layanan per usaha: key baru mengganti yang lama. Key yang ditolak tidak disimpan.

- 401 dari middleware sengaja diubah menjadi 400, agar frontend Luma tidak mengira sesi login Luma habis.
- Satu usaha satu credential (`own` atau `automatic`); key dan password akun otomatis terenkripsi.
- Owner yang ingin membuka web middleware dengan akun otomatis memakai "lupa password" di sana (password acak tidak
  pernah ditampilkan).

## Data yang dicek

`ai_connector_credentials` (`owner_id`, `source`, `key_prefix`, `trial_chats`, `trial_insights`, `is_connected`, `last_error`, `last_checked_at`,
`account_email`). Akun AI ada di database middleware (`m_ai_accounts`), bukan di Luma.

```relasi
AI Connect | membuka | /luma-ai/ai-connect
Luma AI | berisi | AI Connect
AI Connect | memanggil | GET /api/ai-connector
AI Connect — tombol Putuskan | memanggil | DELETE /api/ai-connector/accounts/{id}
GET /api/ai-connector | diteruskan ke | middleware-skill-mcp-9router-ai
luma-backend-projek | memanggil | middleware-skill-mcp-9router-ai
Secret key middleware | sama dengan | msk key
Secret key middleware | diatur di | AI Connect
Secret key middleware ditolak | ditolak bila | Aturan: secret key usaha harus masih ada di middleware
AI belum terhubung | ditolak bila | Aturan: usaha harus punya secret key middleware
Aturan: usaha harus punya secret key middleware | diatur di | AI Connect
Email sudah punya akun Middleware AI | muncul saat | Email Owner sudah terdaftar di Middleware AI
Konten pemasaran | membutuhkan | AI Connect
```
