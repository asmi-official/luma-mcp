# Chat lewat proxy 9Router (/v1/*) — middleware-skill-mcp-9router-ai

## Ringkas

Middleware tampil persis seperti 9Router (format OpenAI). `POST /v1/chat/completions` dibekali **skill** yang cocok,
**context pack**, dan **catatan memori**, plus **tool** (MCP, gambar, video, web search, buat/impor skill) bila pesannya
butuh, lalu diteruskan ke 9Router **milik user** (alamat, key, model dari user). Path `/v1/*` lain diteruskan polos,
kecuali `/v1/images/*`, `/v1/videos/generations`, `/v1/music/generations` yang dibuat dan dicatat middleware
(`gambar`, `akun-ai`). Bila 9Router user habis/error, akun AI user bisa menjawab chat sebagai cadangan.

## Untuk user

Halaman **Chat** web Middleware AI: isi alamat 9Router, key, dan model di **ChatSettings** (disimpan di browser), lalu
chat. Jawaban bisa berisi gambar/video buatan tool.

- "alamat 9Router milik user tidak ada (header X-Router-URL)": isi alamat 9Router di pengaturan chat.
- "alamat 9Router mengarah ke jaringan internal (...), ditolak": alamat lokal/IP privat ditolak kecuali server mengizinkan.
- "9Router tidak dapat dihubungi: ...": cek alamat/9Router.
- Skill apa yang dipakai? Respons membawa header `X-Skill`; jumlah tool MCP di `X-MCP-Tools`.

- Jawaban datang dari akun AI cadangan? Itu terjadi bila 9Router-mu habis kuota, ditolak, error, atau modelnya sedang tidak
  tersedia. Cadangan tidak bisa melihat gambar yang dilampirkan.

## Pemicu

| Aksi | API |
|---|---|
| Chat | `POST /v1/chat/completions` |
| Endpoint 9Router lain (mis. `/v1/models`) | `ANY /v1/{*path}` |

Header: identitas (lihat `akses-dan-akun`), `X-Router-URL` (wajib), `X-Router-Key` (wajib), `X-Conversation-Id`
(disarankan: menjaga skill aktif per percakapan). Body: format OpenAI, `model` wajib. Sumber: `internal/services/proxy/*`,
`internal/clients/9router.go`, `internal/clients/routerurl.go`.

## Alur

1. Body dibaca (maks. 20 MB); `stream` kosong diisi `false`.
2. Pesan yang hanya sapaan atau terima kasih diteruskan tanpa skill, catatan, atau tool, supaya dijawab singkat.
   Selain itu, pesan user terakhir → pilih skill (cache Redis, BM25 atau embedding; ambigu → pemilih cadangan bertanya ke model).
3. Gabungkan dengan skill aktif di percakapan; siapkan isi skill sesuai budget token model (`SHORT.md` / dipotong).
4. Sisipkan **skill → context pack → catatan memori** di awal pesan system.
5. Tambah tool yang cocok (MCP dan tool bawaan); dengan tool, middleware menjalankan putaran panggil-tool sampai ada jawaban
   akhir. Batasnya: `MCP_MAX_STEPS` (12 putaran), `MCP_MAX_TIME` (55 detik), dan `MCP_TOOL_TOTAL_MAX_TOKENS` (80.000 token hasil
   tool); setelah itu model wajib menjawab dengan data yang ada. Hasil tool yang dipotong diberi tanda belum lengkap.
6. Teruskan ke 9Router (stream SSE dialirkan apa adanya); `Authorization`, `X-API-Key`, `X-Router-*`, `X-User-Id` dan `X-AI-Source` tidak
   ikut diteruskan.
7. Catat pemakaian token (`t_usage_logs`); bila pesan berisi kabar hasil, ekstrak catatan memori usulan di latar belakang.

9Router gagal (limit, kuota, key ditolak, error server, model tidak tersedia; termasuk yang dijawab 400/404 oleh provider): akun AI
user menjawab. Tool tetap ditawarkan sebagai teks, dengan hasil maksimal 4.000 token per tool. Request yang memang salah tidak
dialihkan.

Header opsional `X-AI-Source` membalik urutannya (dipakai Luma): `account-first` = akun AI user dulu, 9Router bila akunnya tidak
ada, gagal, atau chat berisi gambar; `account-only` = hanya akun AI user. Respons dari akun AI user membawa `X-AI-Source: account`.

**Gagal terbuka**: file skill hilang, Redis mati, embedding/pemilih cadangan gagal, pencarian catatan lambat → request
tetap jalan tanpa sisipan itu.

## Validasi (format error OpenAI `{"error":{"message","type"}}`)

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Tanpa `X-Router-URL` / bukan http(s) / ada user:pass atau query | `alamat 9Router milik user tidak ada (header X-Router-URL)` atau pesan alamat tidak valid (`invalid_request_error`) | 400 |
| 2 | Tanpa `X-Router-Key` | error bertipe invalid_api_key | 401 |
| 3 | Tanpa `model` | error bertipe invalid_request_error | 400 |
| 4 | Tanpa identitas user (chat) | identitas user wajib | 400 |
| 5 | Alamat ke jaringan internal | `alamat 9Router mengarah ke jaringan internal (<host>), ditolak` | 502 |
| 6 | Body terlalu besar | `body request terlalu besar` | 413 |
| 7 | Body bukan JSON | `body bukan JSON yang valid` | 400 |
| 8 | 9Router tidak terjangkau | `9Router tidak dapat dihubungi: <detail>` | 502 |
| 9 | 9Router terlalu lama menjawab | timeout | 504 |
| 10 | `account-only`, belum ada akun AI | `belum ada akun AI yang terhubung` (`no_ai_account`) | 402 |
| 11 | `account-only`, limit akun AI habis | `limit akun AI sedang habis, coba lagi nanti` (`ai_account_limit`) | 429 |
| 12 | `account-only`, akun AI gagal menjawab | pesan dari akunnya (`ai_account_error`) | 502 |

## Data yang dicek

`t_usage_logs` (lihat `log-pemakaian`), Redis (cache seleksi skill dan skill aktif per percakapan).

```relasi
Chat | membuka | /chat
Chat | memanggil | POST /v1/chat/completions
POST /v1/chat/completions | diteruskan ke | 9Router
POST /v1/chat/completions | membaca dari | Skill
POST /v1/chat/completions | membaca dari | Context pack
POST /v1/chat/completions | membaca dari | Catatan memori
POST /v1/chat/completions | memanggil | Tool MCP
POST /v1/chat/completions | menghasilkan | Log pemakaian
POST /v1/chat/completions | menghasilkan | Catatan memori usulan
alamat 9Router milik user tidak ada (header X-Router-URL) | ditolak bila | Aturan: chat butuh alamat, key, dan model 9Router milik user
Aturan: chat butuh alamat, key, dan model 9Router milik user | diatur di | Pengaturan chat
9Router | sama dengan | Router AI
```
