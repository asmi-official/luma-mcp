# Pasang MCP dari repo GitHub — middleware-skill-mcp-9router-ai

## Ringkas

User meminta lewat chat "pasangkan repo ini jadi MCP": middleware mengunduh dan **menganalisis** repo, user mengajukan
dengan perintah install/start yang sudah dikonfirmasi, **admin menyetujui** (pengajuan admin langsung disetujui), user
mengisi **data rahasia** lewat form (link bertanda tangan), lalu repo dijalankan di **container Docker terpisah** dan
didaftarkan sebagai server MCP. Pemasangan admin bisa **sharing** (satu container, data rahasia admin, untuk semua user)
atau **tidak sharing** (satu container per user, data rahasia masing-masing).

Status: `pending_review` (menunggu admin) → `approved` (jalan begitu data rahasia lengkap) → `starting` → `running`;
juga `failed`, `rejected`, `stopped`.

## Untuk user

Halaman **MCP dari GitHub** (`/mcp-installs`): daftar pemasangan, status, log, mulai/henti/hapus, isi data rahasia.
Admin: **Persetujuan MCP** (`/mcp-approvals`) untuk setujui/tolak. Lewat chat: tool `install_mcp_from_github`
(`analyze`, `submit`) dan `manage_mcp_install` (`list`, `env_link`, `start`, `stop`, `remove`, admin: `approve`, `reject`).

- "Pasang MCP dari GitHub belum diaktifkan: MCP_DOCKER_HOST kosong" / "... butuh MCP_TOKEN_KEY ...": fitur dimatikan
  di server; hubungi admin.
- "pemasangan ini belum disetujui admin": tunggu persetujuan di Persetujuan MCP.
- "data rahasia belum lengkap": buka link form data rahasia dan isi semua kolom.

## Pemicu

| Aksi | API |
|---|---|
| Analisis (`repo_url`) | `POST /api/mcp/installs/analyze` |
| Ajukan | `POST /api/mcp/installs` (`repo_url`, `name`, `install_command`, `start_command`, `transport`, `http_path`, `env_keys`, `keywords`, `purpose`, `shared` wajib untuk admin) |
| Daftar / detail | `GET /api/mcp/installs?status=`, `GET /api/mcp/installs/{id}` |
| Setujui / tolak (admin) | `POST /api/mcp/installs/{id}/approve`, `/reject` (`reason`) |
| Jalankan / hentikan | `POST /api/mcp/installs/{id}/start`, `/stop` |
| Hapus | `DELETE /api/mcp/installs/{id}` |
| Log (200 baris terakhir) | `GET /api/mcp/installs/{id}/logs` |
| Form data rahasia (link `?u=&exp=&sig=`) | `GET`/`POST /api/mcp/installs/{id}/env` |

Sumber: `internal/services/mcpinstall/*`, `internal/clients/docker.go`, `internal/clients/github.go`.

## Aturan

- Container tanpa hak istimewa, tanpa folder host, memori `MCP_RUNNER_MEMORY_MB` (bawaan 1 GB), CPU dibatasi, maks. 512
  proses, network khusus `middleware_mcp_net`, env middleware tidak ikut; versi dikunci ke commit yang dianalisis.
- Container gagal dihentikan dan log terakhirnya dicatat di `error`; middleware tidak terpengaruh.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Fitur mati | `Pasang MCP dari GitHub belum diaktifkan: MCP_DOCKER_HOST kosong` / `Pasang MCP dari GitHub butuh MCP_TOKEN_KEY (untuk menyimpan data rahasia terenkripsi)` | 400 |
| 2 | Belum dianalisis / hasil rusak | `repo belum dianalisis: jalankan analyze dulu` / `hasil analisis rusak: jalankan analyze lagi` / `arsip repo tidak bisa dibuka: <detail>` | 400 |
| 3 | Isian salah | `nama harus huruf kecil/angka/-/_ (maks 39), mis. dbhub` / `start_command wajib diisi` / `transport harus stdio atau http` / `http_path harus diawali /, mis. /mcp` | 400 |
| 4 | Admin tidak memilih sharing | `admin wajib memilih shared: true = satu server berisi data rahasia admin untuk semua user; ...` | 400 |
| 5 | Status tidak sesuai | `pemasangan ini belum disetujui admin` / `pemasangan ini tidak sedang menunggu persetujuan (status ...)` / `hanya pengajuan yang menunggu persetujuan yang bisa ditolak (status ...)` | 400 |
| 6 | Data rahasia kurang | `data rahasia belum lengkap: ...` / `data rahasia milikmu belum lengkap: ...` | 400 |
| 7 | Bukan admin | `Hanya admin yang bisa menyetujui pemasangan MCP` / `Hanya admin yang bisa menolak pemasangan MCP` | 403 |
| 8 | Bukan pemilik/admin | `Hanya admin atau yang memasang yang bisa menjalankan MCP ini` / `... menghentikan ...` / `... menghapus ...` / `... melihat log MCP ini` | 403 |
| 9 | Tidak ada | `Pemasangan MCP tidak ditemukan` / `container belum dibuat` / `kamu belum memakai MCP` / `kamu belum menjalankan MCP` | 404 |

## Data yang dicek

Nama container memakai awalan `MCP_CONTAINER_PREFIX` (default `mcpx-`); dev dan prod di satu server wajib berbeda.

`m_mcp_installs` (repo, commit, perintah, `status`, `error`, `shared`, pemilik), `m_mcp_install_instances` (container per
user untuk yang tidak sharing).

```relasi
MCP dari GitHub | membuka | /mcp-installs
Persetujuan MCP | membuka | /mcp-approvals
MCP dari GitHub pending_review | lalu | MCP dari GitHub approved
MCP dari GitHub approved | lalu | MCP dari GitHub running
MCP dari GitHub pending_review | lalu | MCP dari GitHub rejected
MCP dari GitHub running | lalu | MCP dari GitHub stopped
pemasangan ini belum disetujui admin | ditolak bila | Aturan: MCP dari GitHub butuh persetujuan admin
Aturan: MCP dari GitHub butuh persetujuan admin | diatur di | Persetujuan MCP
```
