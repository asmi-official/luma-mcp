# Integrasi: MCP, MCP dari GitHub, Akun AI, Persetujuan MCP — web Middleware AI

## MCP (`/mcp`)

Daftar server: **Bawaan**, **Semua user** (dari admin), **Pribadi**; label **Login bersama**; status **Menghubungkan**,
terhubung, perlu login, **Error**, **Dimatikan**. Tool per server (**Hanya-baca**, **Dikirim** = terpilih untuk pesan
uji). Uji pesan ("mis. bikin poster promo di canva"). **AddMcpServerDialog**: nama, URL, keywords, login bersama
(admin). Admin melihat **McpAdminOverview** (semua user).

API: `GET`/`POST /api/mcp/servers`, `DELETE /api/mcp/servers/{name}`, `POST /api/mcp/servers/{name}/refresh`,
`DELETE /api/mcp/servers/{name}/connection`, `GET /api/mcp/tools`, login `GET /api/mcp/servers/{name}/connect`,
admin `GET /api/mcp/admin/servers`.

## MCP dari GitHub (`/mcp-installs`)

"Pasang repo GitHub sebagai MCP lewat tombol di atas, atau minta lewat chat." **InstallFromGithubDialog** (analisis →
konfirmasi perintah → ajukan), status (**Menunggu persetujuan**, **Disetujui**, **Sedang dijalankan**, **Berjalan**,
**Gagal**, **Dihentikan**, **Ditolak**), log (**InstallLogsDialog**), mulai/henti/hapus, isi data rahasia.

API: `/api/mcp/installs*`.

## Persetujuan MCP (`/mcp-approvals`) — admin

"Pemasangan MCP dari GitHub milik semua user tampil di sini." Tab **Menunggu**, **Ditolak**, **Semua**; setujui atau
tolak (**RejectInstallDialog**, dengan alasan). "Pengajuan yang kamu tolak bisa disetujui ulang dari sini."

API: `POST /api/mcp/installs/{id}/approve`, `POST /api/mcp/installs/{id}/reject`.

## Akun AI (`/ai-accounts`)

Per provider (**Bawaan** atau tambahan admin): akun dengan status, jumlah **Chat dijawab** / **Gambar dibuat** / video /
musik, prioritas (**Naikkan prioritas**, "Coba lebih dulu" / "Coba belakangan"). Tambah akun lewat **LoginDialog**
(login di layar provider) atau **AccountDialog** (API key); cek sesi, reset limit, aktif/nonaktif, **Hapus akun?**.
Admin: **ProviderDialog** (tambah/ubah provider, **Hapus provider?**). Bila kosong: "Belum ada provider AI — Admin
belum menyalakan provider apa pun."

API: `/api/ai/drivers`, `/api/ai/providers*`, `/api/ai/accounts*`, `/api/ai/login*`.

Detail: `middleware-skill-mcp-9router-ai/usecase/mcp-koneksi`, `.../usecase/mcp-pasang-dari-github`,
`.../usecase/akun-ai`.

```relasi
MCP | memanggil | POST /api/mcp/servers
MCP dari GitHub | memanggil | POST /api/mcp/installs/analyze
Persetujuan MCP | memanggil | POST /api/mcp/installs/{id}/approve
Akun AI | memanggil | POST /api/ai/accounts/{id}/check
Akun AI | memanggil | POST /api/ai/accounts/{id}/reset-cooldown
```
