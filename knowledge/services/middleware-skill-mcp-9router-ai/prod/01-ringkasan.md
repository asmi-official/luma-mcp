# Ringkasan — middleware-skill-mcp-9router-ai

**Middleware AI**: server Go (Gin, GORM + PostgreSQL `middleware_skill_ai`, Redis, zap) yang berdiri di depan **9Router
milik user** dan terlihat persis seperti 9Router (API format OpenAI). Setiap chat dibekali **skill** yang cocok,
**context pack**, dan **catatan memori**, lalu bisa memakai **tool**: MCP (Canva dan server lain, termasuk MCP yang
dipasang dari GitHub di container terpisah), pembuat gambar/video/musik (akun AI user), pencarian web, buat skill, dan
impor skill dari GitHub. Middleware **tidak menjawab sendiri**; model di 9Router (atau akun AI user sebagai cadangan)
yang menjawab. Dokumentasi tim ada di `docs/` repo.

Dipakai oleh: **web Middleware AI** (`middleware-skill-mcp-9router-ai-fe`) dan **Luma** (`luma-backend-projek`, lewat AI
Connect dengan secret key usaha).

## Konsep penting

- **Identitas**: token login (web), secret key user `msk_...` (aplikasi milik satu user, mis. Luma), atau key aplikasi
  `API_KEYS` + `X-User-Id` (user harus sudah terdaftar). Lihat `usecase/akses-dan-akun`.
- **Role**: `admin` melihat semua user; `user` hanya miliknya. Skill selalu global; server MCP dan MCP GitHub dari admin
  juga global.
- **9Router milik user**: setiap `/v1/*` wajib `X-Router-URL` + `X-Router-Key`; chat wajib `model`. Biaya masuk ke akun
  9Router user. Middleware tidak punya key 9Router sendiri.
- **Gagal terbuka**: sisipan (skill, memori, tool) hanya bonus; bila gagal, request tetap diteruskan. Yang wajib saat
  start: PostgreSQL, Redis, (embedding bila diaktifkan).
- **Format respons** `/api/*`: `{status, message, data[, meta]}`; gagal `{status:"fail", message, errors}`. `/v1/*`:
  format error OpenAI `{"error":{"message","type"}}`.

## Daftar usecase

| Usecase | Pemicu | Isi |
|---|---|---|
| `usecase/akses-dan-akun` | `/api/auth/*`, middleware `Auth` | Register, login, token, cara masuk, role |
| `usecase/secret-key` | `/api/api-keys` | Secret key `msk_` untuk aplikasi lain |
| `usecase/chat-proxy` | `/v1/chat/completions`, `/v1/*` | Chat dibekali skill/memori/tool, diteruskan ke 9Router |
| `usecase/skill-kelola` | `/api/skills*` | Upload, daftar, hapus, ekspor, uji skill |
| `usecase/memori-context-pack-dan-catatan` | `/api/context-packs`, `/api/memory-notes` | Context pack dan catatan memori |
| `usecase/mcp-koneksi` | `/api/mcp/*` | Server MCP, login OAuth, tool |
| `usecase/mcp-pasang-dari-github` | `/api/mcp/installs*` | MCP dari repo GitHub di container |
| `usecase/akun-ai` | `/api/ai/*`, `/api/videos`, `/v1/videos/generations`, `/v1/music/generations` | Akun Gemini/ChatGPT/API, login browser, video, musik |
| `usecase/gambar` | `/api/images`, `/images/{file}`, `/v1/images/*` | Gambar dan Galeri Gambar |
| `usecase/log-eval-dan-pencarian-web` | `/api/usage-logs*`, `/api/evals/*`, `/api/web-search` | Log token, eval skill, SearXNG |

## Ketergantungan

| Layanan | Untuk | Konfigurasi |
|---|---|---|
| PostgreSQL (13+) | user, key, memori, log, eval, MCP, akun AI, galeri | `DB_*` |
| Redis | cache seleksi skill, skill aktif per percakapan, state login MCP | `REDIS_ADDR` (wajib) |
| 9Router milik user | semua jawaban model | header `X-Router-URL`, `X-Router-Key` |
| Docker API | container MCP dari GitHub | `MCP_DOCKER_HOST` |
| SearXNG | pencarian web | `WEB_SEARCH_URL` |
| Gemini / ChatGPT / API OpenAI | akun AI user | provider di `m_ai_providers` |
| Layanan embedding (opsional) | seleksi skill berbasis kemiripan | `EMBEDDING_MODEL`, `EMBEDDING_BASE_URL` |

```relasi
middleware-skill-mcp-9router-ai | diteruskan ke | 9Router
middleware-skill-mcp-9router-ai | memanggil | Server MCP
middleware-skill-mcp-9router-ai | memanggil | SearXNG
middleware-skill-mcp-9router-ai | membaca dari | Skill
luma-backend-projek | memanggil | middleware-skill-mcp-9router-ai
middleware-skill-mcp-9router-ai | berisi | middleware-skill-mcp-9router-ai/usecase/chat-proxy
middleware-skill-mcp-9router-ai | berisi | middleware-skill-mcp-9router-ai/usecase/akun-ai
Middleware AI | sama dengan | middleware-skill-ai
```
