# Alur dan status — middleware-skill-mcp-9router-ai

## Alur satu chat

| Langkah | Yang terjadi | Kode |
|---|---|---|
| 1 | Body dibaca (maks. 20 MB); `stream` kosong diisi `false` | `services/proxy/controller.go` |
| 2 | Pesan user terakhir jadi bahan pencarian | `services/proxy/service.go` (`Prepare`) |
| 2b | Sapaan atau terima kasih saja: langsung ke langkah 8 tanpa skill, catatan, atau tool | `proxy/smalltalk.go` |
| 3 | Pilih skill: cache Redis → BM25/embedding → pemilih cadangan bila ambigu | `skillindex`, `skillcache`, `skillfallback` |
| 4 | Timbang dengan skill aktif percakapan (`X-Conversation-Id`) | `skillindex.Choose` |
| 5 | Siapkan isi skill sesuai budget token model | `skillstore` (`Render`) |
| 6 | Ambil context pack aktif dan catatan yang cocok | `contextpack`, `memorynote` |
| 7 | Sisipkan skill → context pack → catatan di awal pesan system | `injectSystem` |
| 7b | Tambahkan tool (MCP, gambar, video, web search, skill) yang cocok | `mcp` (`Select`), sumber tool |
| 8 | Teruskan ke 9Router; dengan tool, putaran panggil-tool sampai jawaban akhir | `clients/9router.go`, `proxy` |
| 8b | 9Router user habis/error atau modelnya tidak tersedia: akun AI user menjawab (bila ada), tetap dengan tool | `aiaccount` (`Chat`), `proxy/fallback_tools.go` |
| 9 | Catat token ke `t_usage_logs` di latar belakang | `usagelog` |
| 10 | Pesan berisi kabar hasil → ekstrak catatan memori usulan | `memorynote` (`Observe`) |

## Status

| Entitas | Nilai | Perpindahan |
|---|---|---|
| Catatan memori `t_memory_notes.status` | `proposed`, `active`, `corrected`, `rejected`, `deleted` | ekstraksi → `proposed`; confirm → `active`; koreksi → `corrected`; reject → `rejected`; hapus → `deleted`; kedaluwarsa 90 hari setelah dikonfirmasi |
| Server MCP `state` | `connecting`, `connected`, `needs_login`, `error`, `disabled` | login OAuth → `connected`; ditolak 401/403 → `needs_login` |
| MCP dari GitHub | `pending_review`, `approved`, `starting`, `running`, `failed`, `rejected`, `stopped` | ajukan (user) → `pending_review`; setujui → `approved` → (data rahasia lengkap) `starting` → `running`; gagal → `failed`; tolak → `rejected`; henti → `stopped` |
| Akun AI `m_ai_accounts.status` | `unchecked`, `ok`, `needs_login`, `error` | dicek saat dibuat/diubah/cek sesi; sesi dijaga hidup oleh `Start` |
| Login browser akun AI | `waiting`, `saving`, `saved`, `failed` | user login di layar → terdeteksi → disimpan |
| Cooldown akun AI | `chat/image/video/music_cooldown_until` | limit habis → dilewati 1 jam (chat, gambar) / 12 jam (video, musik); terblokir 15 menit; reset manual |

## Proses latar belakang

| Proses | Tugas |
|---|---|
| Watcher skill | muat ulang index bila file skill berubah (`SKILL_WATCH_INTERVAL`, bawaan 5 detik) |
| MCP `Run` | ambil ulang daftar tool tiap `MCP_REFRESH_INTERVAL` (30 menit) |
| MCP install `Run` | menjalankan/menjaga container MCP dari GitHub |
| Akun AI `Start` | menjaga sesi akun AI tetap hidup |
| Usage log | menulis log dalam batch; sisa ditulis saat server berhenti |
| Ekstraksi memori | maks. `MEMORY_EXTRACT_CONCURRENCY` sekaligus |

## Integrasi dengan Luma

Luma (`luma-backend-projek`) memanggil middleware dengan `X-API-Key: <secret key usaha>`:
- akun otomatis: `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/api-keys`;
- AI Connect: `/api/ai/providers`, `/api/ai/accounts`, `/api/ai/login*`;
- konten pemasaran: `/v1/chat/completions`, `/v1/images/generations`, `/v1/images/edits`, `/v1/videos/generations`
  (dengan `X-Router-URL`/`X-Router-Key` dari konfigurasi 9Router Luma);
- Chat AI: `/v1/chat/completions` dengan header `X-Luma-Context`, yang diteruskan apa adanya ke server MCP `luma` (luma-mcp).

```relasi
POST /v1/chat/completions | lalu | Log pemakaian
luma-backend-projek/usecase/chat-ai | memanggil | POST /v1/chat/completions
Server MCP needs_login | lalu | Server MCP connected
luma-backend-projek/usecase/ai-connect | memanggil | POST /api/api-keys
luma-backend-projek/usecase/ai-connect | memanggil | GET /api/ai/accounts
```
