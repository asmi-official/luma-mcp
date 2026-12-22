# Peta menu web Middleware AI

Aplikasi web (React + Vite + MUI, `middleware-skill-mcp-9router-ai-fe`) untuk mengelola middleware: chat, skill, memori,
integrasi MCP, akun AI, dan pemantauan. Memanggil backend `middleware-skill-mcp-9router-ai` lewat `/api/...`, `/v1/...`,
`/images/...` (dev server mem-proxy ke `VITE_PROXY_TARGET`) dengan `Authorization: Bearer <access_token>`; token
diperbarui lewat `/api/auth/refresh`.

Masuk: `/login` ("Selamat datang kembali — Masuk untuk mengelola skill, memori, dan integrasi middleware kamu.") atau
`/register` ("Buat akun — Daftar untuk mulai memakai middleware dengan 9Router milikmu sendiri."). Menu bertanda admin
hanya tampil untuk role `admin`.

## Menu sidebar

| Menu (label persis) | Induk | URL di browser | Area (file) | Permission | Ringkas |
|---|---|---|---|---|---|
| `Utama` | - | - | utama.md | - | Grup |
| `Dashboard` | `Utama` | `/` | utama.md | login | Status online, skill terpasang, server MCP terhubung, request tercatat, catatan menunggu review |
| `Chat` | `Utama` | `/chat` | utama.md | login | Chat lewat middleware dengan 9Router milik sendiri |
| `Galeri Gambar` | `Utama` | `/gallery` | utama.md | login | Gambar buatan chat / aplikasi |
| `Galeri Video` | `Utama` | `/video-gallery` | utama.md | login | Video buatan akun AI |
| `Pengetahuan` | - | - | pengetahuan.md | - | Grup |
| `Skills` | `Pengetahuan` | `/skills` | pengetahuan.md | login | Skill global |
| `Context Packs` | `Pengetahuan` | `/context-packs` | pengetahuan.md | login | Profil/fakta tetap |
| `Memory Notes` | `Pengetahuan` | `/memory-notes` | pengetahuan.md | login | Catatan pengalaman |
| `Integrasi` | - | - | integrasi.md | - | Grup |
| `MCP` | `Integrasi` | `/mcp` | integrasi.md | login | Server MCP dan tool |
| `MCP dari GitHub` | `Integrasi` | `/mcp-installs` | integrasi.md | login | Pasang repo sebagai MCP |
| `Akun AI` | `Integrasi` | `/ai-accounts` | integrasi.md | login; provider: admin | Akun Gemini/ChatGPT/API |
| `Persetujuan MCP` | `Integrasi` | `/mcp-approvals` | integrasi.md | admin | Setujui/tolak pemasangan MCP |
| `Monitoring` | - | - | monitoring.md | - | Grup |
| `Usage` | `Monitoring` | `/usage` | monitoring.md | login | Log pemakaian token |
| `Evals` | `Monitoring` | `/evals` | monitoring.md | login | Eval skill |
| `Profil` | - | `/profile` | akun.md | login | Data akun dan secret key |

```relasi
Utama | berisi | Chat
Pengetahuan | berisi | Skills
Integrasi | berisi | Akun AI
Integrasi | berisi | Persetujuan MCP
Monitoring | berisi | Usage
Persetujuan MCP | membutuhkan | Admin middleware
```
