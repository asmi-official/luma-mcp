# Akun AI: Gemini, ChatGPT, API kompatibel OpenAI — middleware-skill-mcp-9router-ai

## Ringkas

User menghubungkan akun AI miliknya sendiri agar kuotanya dipakai untuk **gambar** (tool `generate_image`), **video**
(tool `generate_video`, Gemini Veo), **musik** instrumental (Gemini Lyria), dan **menjawab chat** saat 9Router user
habis atau error. Layanan (**provider**) disediakan admin, masing-masing dengan **driver**: `Gemini`, `ChatGPT`,
`API kompatibel OpenAI` (alamat API + model chat/gambar). Akun Gemini/ChatGPT dihubungkan dengan **login di browser
jarak jauh** (layar noVNC); akun API dengan API key. Rahasia akun (cookie, API key) disimpan terenkripsi
(`MCP_TOKEN_KEY`); tanpa kunci itu fitur mati.

Akun dipakai bergantian menurut prioritas provider lalu akun; akun yang limitnya habis dilewati sementara
(**cooldown**: chat 1 jam, gambar 1 jam, video 12 jam, musik 12 jam; terblokir 15 menit). Akun milik seorang user tidak
pernah dipakai untuk user lain.

Status akun: `unchecked` (belum dicek), `ok` (sesi berlaku), `needs_login` (sesi/key tidak berlaku: login ulang),
`error` (gagal dicek karena jaringan/provider). Status login browser: `waiting` → `saving` → `saved` / `failed`.

## Untuk user

Halaman **Akun AI** (`/ai-accounts`) web Middleware AI: per provider, daftar akun dengan status dan jumlah pemakaian
(chat, gambar, video, musik). Tambah akun lewat **LoginDialog** (layar login provider muncul di jendela, login seperti
biasa, akun tersimpan otomatis) atau **AccountDialog** (API key). Aksi: cek sesi, aktif/nonaktif, reset limit, hapus.
Admin mengelola provider (**ProviderDialog**). Video hasil buatan tampil di **Galeri Video** (`/video-gallery`).

Dari Luma, hal yang sama dilakukan di menu **AI Connect** (Luma meneruskan ke endpoint ini).

- "browser login sedang dipakai user lain; coba lagi beberapa menit lagi": hanya satu sesi login browser sekaligus.
- "sesi login tidak ditemukan atau kedaluwarsa: mulai login lagi".
- "fitur akun AI belum aktif: isi MCP_TOKEN_KEY di .env": hubungi admin.
- "belum ada akun AI yang bisa membuat video: tambahkan akun Gemini di menu Akun AI, atau tunggu limitnya pulih".
- "limit video akun Gemini habis, coba lagi nanti" (12 jam), sama untuk musik.
- Status **needs_login**: login ulang akun itu.

## Pemicu

| Aksi | API | Akses |
|---|---|---|
| Daftar driver | `GET /api/ai/drivers` | user |
| Provider: daftar / tambah / ubah / hapus | `GET`/`POST /api/ai/providers`, `PATCH`/`DELETE /api/ai/providers/{id}` | daftar: user; ubah: admin |
| Login browser: tersedia? / mulai / status / selesai / batal | `GET`/`POST /api/ai/login`, `GET /api/ai/login/{id}`, `POST /api/ai/login/{id}/finish`, `DELETE /api/ai/login/{id}` | user |
| Layar login (WebSocket noVNC, `?ticket=`) | `GET /api/ai/login/vnc` | tiket sekali pakai |
| Akun: daftar / tambah / ubah / hapus | `GET`/`POST /api/ai/accounts`, `PATCH`/`DELETE /api/ai/accounts/{id}` | user (pemilik) |
| Cek sesi / reset limit | `POST /api/ai/accounts/{id}/check`, `/reset-cooldown` | user |
| Galeri video | `GET /api/videos`, `GET /api/videos/{id}`, file `GET /videos/{file}` (publik) | user |
| Video dari aplikasi lain | `POST /v1/videos/generations` | auth + 9Router user |
| Musik dari aplikasi lain | `POST /v1/music/generations` | auth + 9Router user |

Sumber: `internal/services/aiaccount/*` (`service.go`, `login.go`, `driver_*.go`, `api_video.go`, `api_music.go`).

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | `MCP_TOKEN_KEY` kosong | `fitur akun AI belum aktif: isi MCP_TOKEN_KEY di .env (openssl rand -hex 32)` | 400 |
| 2 | Provider: nama / alamat / model | `nama provider wajib diisi` / `alamat API wajib diisi, diawali http:// atau https:// (mis. https://api.openai.com/v1)` / `isi model chat dan/atau model gambar (mis. gpt-4o-mini, gpt-image-1)` / `alamat login harus diawali http:// atau https://` | 400 |
| 3 | Hapus provider bawaan | `provider bawaan tidak bisa dihapus; matikan saja bila tidak dipakai` | 400 |
| 4 | Provider tidak ada | `provider tidak ditemukan` | 404 |
| 5 | Akun tanpa provider / API key | `pilih provider` / `API key wajib diisi` | 400 |
| 6 | Browser login dipakai | `browser login sedang dipakai user lain; coba lagi beberapa menit lagi` | 409 |
| 7 | Login sudah disimpan | `login ini sedang/sudah disimpan` | 409 |
| 8 | Sesi login hilang | `sesi login tidak ditemukan atau kedaluwarsa: mulai login lagi` | 404 |
| 9 | Tiket layar salah | `tiket layar login tidak berlaku: mulai login lagi` | 403 |
| 10 | Tanpa identitas | `identitas user tidak ada` | 401 |
| 11 | Video tidak ada | `video tidak ditemukan` | 404 |
| 12 | `/v1/videos`, `/v1/music`: prompt kosong | `field prompt wajib diisi` | 400 |
| 13 | Tidak ada akun yang bisa | `belum ada akun AI yang bisa membuat video: tambahkan akun Gemini di menu Akun AI, atau tunggu limitnya pulih` (`no_video_account`); idem musik (`no_music_account`) | 4xx |
| 14 | Limit habis | `limit video akun Gemini habis, coba lagi nanti` / `limit musik akun Gemini habis, coba lagi nanti` (`usage_limit`) | 429 |
| 15 | Fitur mati | `akun AI middleware tidak aktif, video tidak bisa dibuat` / `... musik tidak bisa dibuat` | 4xx |
| 16 | Gagal membuat | `gagal membuat video: <detail>` / `gagal membuat musik: <detail>` | 5xx |
| 17 | Video lain masih dibuat | video lain sedang dibuat (satu video sekaligus per user) | 409 |

## Data yang dicek

`m_ai_providers` (`driver`, `name`, `enabled`, `priority`, `login_url`, `base_url`, `chat_model`, `image_model`),
`m_ai_accounts` (`user_id`, `provider_id`, `name`, `enabled`, `priority`, `status`, `last_error`, `*_cooldown_until`,
`chats`, `images`, `videos`, `musics`, `last_used_at`, `last_checked_at`), `t_generated_videos`.

```relasi
Akun AI | membuka | /ai-accounts
Galeri Video | membuka | /video-gallery
Akun AI | memanggil | POST /api/ai/login
Akun AI | berisi | Provider AI
Provider AI | berisi | Akun AI user
Gemini | sama dengan | Google Gemini
Akun AI user | menghasilkan | Video
Akun AI user | menghasilkan | Musik
Akun AI user | menghasilkan | Gambar
POST /v1/chat/completions | membutuhkan | Akun AI user
luma-backend-projek/usecase/ai-connect | memanggil | POST /api/ai/login
browser login sedang dipakai user lain; coba lagi beberapa menit lagi | ditolak bila | Aturan: satu sesi login browser sekaligus
belum ada akun AI yang bisa membuat video: tambahkan akun Gemini di menu Akun AI, atau tunggu limitnya pulih | ditolak bila | Aturan: video butuh akun Gemini aktif tanpa cooldown
Aturan: video butuh akun Gemini aktif tanpa cooldown | diatur di | Akun AI
fitur akun AI belum aktif: isi MCP_TOKEN_KEY di .env (openssl rand -hex 32) | ditangani oleh | Tim IT
```
