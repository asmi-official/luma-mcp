# MCP: koneksi ke Canva, Figma, dan server lain — middleware-skill-mcp-9router-ai

## Ringkas

9Router tidak bisa memanggil server MCP, jadi middleware yang menjadi **klien MCP**. Saat pesan chat menyinggung aplikasi
lain, tool MCP yang cocok dipilih (skor kata kunci, maks. `MCP_MAX_TOOLS`) dan dikirim ke model; middleware menjalankan
tool yang diminta model (putaran panggil-tool). Jenis server:

| Jenis | Berlaku untuk | Disimpan di |
|---|---|---|
| Server bawaan (mis. Canva) | semua user, login masing-masing | `mcp.json` (`MCP_CONFIG_PATH`), butuh restart |
| Server `luma` (luma-mcp) | hanya chat yang membawa `X-Luma-Context` (Chat AI di Luma) | `mcp.json`; mati bila `LUMA_MCP_API_KEY` kosong |
| Server dari admin | semua user: login bersama admin (`shared_login: true`) atau login masing-masing | `m_mcp_servers` `global = true` |
| Server tambahan user | hanya user itu | `m_mcp_servers` `global = false` |
| Login/token | per (user, server) | `m_mcp_credentials`, terenkripsi `MCP_TOKEN_KEY` |

Status server (`state`): `connected`, `needs_login` (server menolak 401/403: buka link login), `error`, `connecting`,
`disabled`.

Tool ditawarkan bila skornya cukup, atau pesannya menyebut kata kunci server (akhiran dan salah ketik satu huruf dikenali). Isian
lain di `mcp.json`: `core_tools` (tool pokok yang selalu ikut), `result_max_tokens` (batas hasil satu tool, menggantikan
`MCP_TOOL_RESULT_MAX_TOKENS`), `forward_headers` (header chat yang diteruskan ke server; tanpa header itu tool-nya tidak
ditawarkan).

## Untuk user

Halaman **MCP** (`/mcp`): daftar server dengan status, jumlah tool, tombol login (link bertanda tangan), refresh, putus
login, tambah server (**AddMcpServerDialog**), hapus server milik sendiri. Admin melihat **McpAdminOverview**.
Lewat chat: "mcp apa aja yang udah tersambung?" (`list_connections`), "tolong konekan saya ke canva"
(`connect_service`, link login berlaku 24 jam), "tambahkan MCP notion, url-nya ..." (`add_mcp_server`, URL harus https
dan benar-benar server MCP), "hapus MCP notion" (`remove_mcp_server`, minta konfirmasi).

- Status **needs_login**: buka link login dan masuk ke akun aplikasinya.
- Figma resmi menolak pendaftaran klien, jadi belum bisa dipakai lewat server resminya.
- Server dari admin dengan login bersama: hanya admin yang bisa login/logout (user lain 403).

## Pemicu

| Aksi | API |
|---|---|
| Daftar server + status | `GET /api/mcp/servers` |
| Tambah server (`name`, `url`, `keywords`, `shared_login`) | `POST /api/mcp/servers` |
| Hapus server | `DELETE /api/mcp/servers/{name}` |
| Ambil ulang daftar tool | `POST /api/mcp/servers/{name}/refresh` |
| Putus login | `DELETE /api/mcp/servers/{name}/connection` |
| Daftar tool (`q` = skor per tool) | `GET /api/mcp/tools` |
| Semua user (admin) | `GET /api/mcp/admin/servers` |
| Mulai login OAuth (browser; `?redirect=false` → JSON) | `GET /api/mcp/servers/{name}/connect` (atau link `?u=&sig=`) |
| Balik dari login | `GET /api/mcp/oauth/callback` (publik) |

Sumber: `internal/services/mcp/*`, `internal/clients/mcp.go`, `internal/clients/mcpauth.go`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Input salah | `Validasi gagal` | 400 |
| 2 | Server tidak ada / bukan milikmu | `Server MCP <nama> ...` (tidak ditemukan) | 404 |
| 3 | Tidak berhak (server admin / login bersama) | `Server ...` (dilarang) | 403 |
| 4 | Pendaftaran klien OAuth hilang | `pendaftaran klien OAuth tidak ditemukan, ulangi dari /connect` | 400 |
| 5 | `MCP_TOKEN_KEY` kosong | `MCP_TOKEN_KEY belum diisi` | 500 |
| 6 | Redis gagal menyimpan state login | `Gagal menyimpan state login (Redis): <detail>` | 500 |

## Data yang dicek

`m_mcp_servers` (`user_id`, `name`, `url`, `keywords`, `global`, `shared_login`), `m_mcp_credentials` (per user/server,
terenkripsi), `mcp.json`, Redis (state login OAuth).

```relasi
MCP | membuka | /mcp
MCP | memanggil | GET /api/mcp/servers
POST /v1/chat/completions | memanggil | Tool MCP
Tool MCP | bagian dari | Server MCP
Server MCP needs_login | lalu | Server MCP connected
Server MCP | sama dengan | MCP
Canva | bagian dari | Server MCP
luma-mcp | bagian dari | Server MCP
MCP dari GitHub | menghasilkan | Server MCP
```
