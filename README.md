# luma-mcp

Server MCP yang membuat AI memahami sistem Luma (Luma CRM dan Middleware AI: API, usecase, validasi, alur, aturan
bisnis, database) tanpa membuka repo tiap service, dan membaca datanya lewat semantic layer (Cube), read only. Ini versi Go dari **samb-dev-mcp**: arsitektur, format pengetahuan, dan tool-nya
mengikuti project itu. Bedanya, pengetahuan diindeks ke PostgreSQL dan tidak ditanam di binary.

Rancangan: [Rancangan MCP Knowledge Server](https://docs.google.com/document/d/16_nXz4siTxXs2DugG4EF2Jg7PUZDV91ra09LEVhbw4I/edit).

## Dua audiens, satu server

| | User bisnis (admin sales, finance, gudang; QA/PO di DEV/UAT) | Developer / tim IT |
|---|---|---|
| Lewat | UI web → BE asisten (MCP client) → MCP ini dengan **API key user** | Claude Code/Desktop → MCP ini dengan **API key developer** |
| API key (header `X-Api-Key`) | `MCP_USER_API_KEY` | `MCP_DEVELOPER_API_KEYS`, satu per developer (`nama:key`) |
| Environment | **Dikunci** oleh header `X-App-Env` dari BE; tanpa header, ditolak | **Bebas**: parameter `env` di tiap tool, plus `compare_envs` |
| Data (modul `data`) | Env app-nya (dari `X-Luma-Context`; tanpa itu prod), hanya usahanya sendiri: header `X-Owner-Id` (= `owner_id`, id akun Owner); tanpa header, ditolak. Cube Middleware AI tidak terlihat | Semua env yang punya database, semua usaha, plus Middleware AI dan `show_sql` |
| Jawaban | Bahasa layar (menu, tombol, label status), tanpa kode/tabel/endpoint | Detail teknis: curl, field persis, file sumber |

API key di header `X-Api-Key` yang menentukan audiens, bukan parameter (header `Authorization` tidak dipakai). User tidak pernah melihat parameter `env` di skema tool-nya.
Lewat stdio (satu client di mesin ini), audiensnya `MCP_AUDIENCE` (bawaan `developer`).

## Cara kerja

```
knowledge/  ──luma-index──▶  PostgreSQL  ◀──  luma-mcp (stdio / HTTP /mcp)  ◀──  klien AI
 (git, PR)                   kb_snapshot: seluruh pengetahuan  → dimuat ke memori: graph relasi, route, pola error
                             kb_sections: per heading, full-text bahasa Indonesia → search_service_docs
```

- Pengetahuan ditulis di [knowledge/](knowledge/) (format: [knowledge/README.md](knowledge/README.md)) dan direview lewat PR.
- `luma-index` membaca semuanya lalu mengganti indeks dalam satu transaksi dan menaikkan versinya.
- `luma-mcp` mengecek versi indeks paling lama tiap 30 detik dan memuat ulang **tanpa restart**.
- Setiap pemanggilan tool dicatat ke stderr sebagai JSON: audiens, nama developer, env, owner, tool, argumen (disamarkan), durasi, dan gagal/tidak.

## Arsitektur

### Saat berjalan

```
 BE asisten (X-Api-Key user,        Claude Code / Desktop
 X-App-Env, X-Owner-Id)             (X-Api-Key developer)
          │                                 │
          └──────────────┬──────────────────┘
                         ▼
   luma-mcp  /mcp ── apikey (X-Api-Key → audiens) ── server (satu server MCP per request) ── audit log
                         │
          ┌──────────────┴───────────────┐
          ▼                              ▼
  modul service-context            modul data
  (pengetahuan)                    (data, read only)
          │                              │  token HS256 per panggilan: env, audience, owner_id
          ▼                              ▼
  PostgreSQL luma_mcp              Cube (semantic/cube.js: filter owner_id untuk user)
  indeks pengetahuan                     │  sesi read only
  (dibangun luma-index                   ▼
   dari knowledge/)                PostgreSQL luma, middleware_skill_ai
```

Di Docker: `index` (sekali jalan, membangun indeks) → `mcp`, lalu `cube` dan `cubestore`
([docker-compose.yml](docker-compose.yml)).

### Folder

```
luma-mcp/
├── cmd/                          satu folder per program
│   ├── luma-mcp/                 server MCP (stdio atau HTTP /mcp)
│   ├── luma-index/               cek knowledge/ + semantic/cubes, bangun ulang indeks PostgreSQL
│   ├── luma-routes/              tulis knowledge/proxy/<env>/<app>/<service>.json dari kode backend
│   └── luma-knowledge/           job pembaruan pengetahuan (status, update)
│
├── internal/
│   ├── core/                     dipakai semua: Env, Audience, RequestContext (EnvFor, OwnerID), Module, ToolError
│   ├── config/                   pengaturan server dari .env; config.String / config.Int untuk modul
│   ├── apikey/                   header X-Api-Key → audiens (user / developer)
│   ├── server/                   rakit server MCP per pemanggil dari modul yang aktif (MCP_MODULES)
│   ├── audit/ redact/            log tiap pemanggilan tool, rahasia dan data pribadi disamarkan
│   ├── tool/                     cara semua modul mendaftarkan tool: skema per audiens, read only, error, hasil JSON
│   ├── modules/                  daftar modul (modules.go: All) + test aturan untuk semua modul
│   │   ├── servicecontext/       tool pengetahuan: catalog, search, graph (explore, trace_path), routes,
│   │   │                         explain_response, compare_envs; source.go memuat ulang indeks tanpa restart
│   │   └── data/                 tool data lewat Cube
│   │       ├── module.go         modul, instruksi, pendaftaran tool
│   │       ├── settings.go       CUBE_API_URL, CUBE_API_SECRET, DATA_MAX_ROWS
│   │       ├── cube.go           client Cube + token per panggilan
│   │       ├── model.go          data_model
│   │       ├── recipes.go        query siap pakai di daftar data_model
│   │       └── query.go          data_query
│   ├── knowledge/                format knowledge/: loader, blok relasi, glosarium, pembagian per heading
│   ├── store/                    PostgreSQL: migrasi, indeks (kb_snapshot, kb_sections), pencarian full-text
│   ├── semantic/                 cek model Cube (aturan di semantic/README.md)
│   ├── routes/                   ekstraksi route Express (regex) dan Gin (AST Go)
│   ├── knowledgejob/             rencana per env (prod → uat → dev), jalankan Claude Code headless, kembalikan bila gagal
│   ├── repos/                    clone repo sumber (LUMA_REPOS_DIR)
│   └── testkit/                  basis pengetahuan contoh untuk test (dibuat di folder sementara)
│
├── knowledge/                    pengetahuan, sumber kebenaran (Markdown di git, direview lewat PR)
│   ├── platform/                 peta sistem, glosarium, kontak bantuan (semua env)
│   ├── proxy/<env>/<app>/        route per sistem (luma, middleware-ai), satu file per service
│   │                             (dibuat luma-routes, jangan ditulis tangan)
│   ├── services/<service>/       service.json + <env>/ (ringkasan, alur, database, katalog error, usecase/)
│   └── ui/<app>/                 ui.json + <env>/ (menu dan area layar per aplikasi web)
│
├── semantic/                     semantic layer (Cube Core)
│   ├── cube.js                   aturan akses: env, audiens, filter owner_id, batas baris, sesi read only
│   ├── cubes/<env>/<service>/    model per env (dev, uat, prod), satu file per area
│   ├── readonly-role.sql         user database SELECT saja untuk Cube
│   └── Dockerfile, .env.example  image Cube, database per env
│
├── prompts/                      instruksi penulis pengetahuan untuk job (dipakai luma-knowledge)
├── deploy/                       compose untuk VPS (image dari GHCR) + cara deploy
├── .github/workflows/ci-cd.yml   test setiap push/PR; main → build image → deploy ke VPS
├── Dockerfile                    image luma-mcp + luma-index + knowledge/
├── docker-compose.yml            index → mcp, cube, cubestore (build lokal)
└── .env.example                  pengaturan server (salin ke .env; .env tidak pernah di-commit)
```

### Arah ketergantungan

```
cmd/*  →  server, modules  →  modules/<nama>  →  tool, core, config
                                   └→  knowledge, store (sesuai kebutuhan)
```

- `core` dan `tool` tidak mengimpor modul mana pun; modul tidak saling mengimpor. Yang dibagi antar modul lewat
  `modules.Deps` (mis. indeks pengetahuan untuk menunjuk dokumen terkait).
- Pengaturan sebuah modul tinggal di modulnya (`settings.go`), bukan di `config`.
- `knowledge/` dan `semantic/cubes/` sama-sama per env dan sama-sama dicek sebelum dipakai (`luma-index -check`).

## Integrasi: Luma BE → Middleware AI → luma-mcp

```
Owner ─▶ Luma BE ──/v1 + X-Luma-Context──▶ Middleware AI ──tools/call + X-Luma-Context──▶ luma-mcp ──▶ Cube / pengetahuan
         (otoritas: tahu owner_id, env)     (klien: meneruskan apa adanya)                (cek tanda tangan)
```

- Luma BE membuat token HS256 per request: `iss` `luma-backend`, `aud` `luma-mcp`, `owner_id`, `env`, `email`, `iat`,
  `exp` (maks. 10 menit), ditandatangani `LUMA_CONTEXT_SECRET` yang sama dengan luma-mcp.
- Middleware AI hanya meneruskan header itu ke server MCP `luma` (`forward_headers` di `mcp.json`); ia tidak bisa
  membuat atau mengubahnya, jadi tidak ada user yang bisa meminta data bisnis lain.
- Skill Middleware `analis-bisnis-luma` (sumbernya di [skills/analis-bisnis-luma/](skills/analis-bisnis-luma/)): cara
  AI menjawab pertanyaan bisnis dari data (`data_model` → `data_query` → insight → saran menu). Diunggah ke Middleware
  sebagai zip (`<folder>/SKILL.md`, `SHORT.md`) lewat halaman Skill atau `POST /api/skills/upload`.
- Luma BE: `POST /api/ai-analyst/chat` (Owner saja) dan halaman "Analis AI" di web Luma (Luma AI → Analis AI).
- luma-mcp dengan `LUMA_CONTEXT_SECRET` terisi: usaha dan env user hanya dari token; `X-Owner-Id`/`X-App-Env` diabaikan.
  Token yang salah ditolak 401; tanpa token, daftar tool tetap bisa dibaca tetapi tool menolak data dan pengetahuan.

## Modul `service-context`

| Tool | Fungsi |
|---|---|
| `list_services` | Dokumen platform dan UI, setiap service dengan ringkasan dan dokumennya, dan upstream proxy yang belum punya pengetahuan (user: versi ringkas) |
| `read_platform_doc`, `read_ui_doc`, `read_service_doc` | Satu dokumen utuh |
| `search_service_docs` | Bagian dokumen (per heading) yang paling relevan. Yang mencocokkan paling banyak kata didahulukan, lalu ranking full-text. Sinonim glosarium ikut dicari ("PO customer" menemukan CPO) |
| `explore` | Satu hal dan semua yang terkait, per jenis relasi (alur, berisi, menyatakan, mirip), dengan dokumen sumbernya |
| `trace_path` | Jalur termurah dari satu hal ke hal lain lewat relasi |
| `trace_route` | Dari URL/path yang dipanggil UI: grup proxy, service tujuan, path di sana, permission, layar yang memanggil, dan baris usecase-nya |
| `list_routes` | Daftar API per service, per upstream, atau yang memuat kata tertentu |
| `explain_response` | Respons/pesan error yang ditempel: dicocokkan ke pesan yang dikutip dokumen (termasuk `%s`/`%d` yang terisi), katalog error lebih dulu |
| `compare_envs` | **Developer saja.** Beda dokumen sebuah service antara dua env (catatan rilis untuk QA/PO) |

Ada juga prompt `jelaskan_error` (argumen `respons` dan `url`).

## Modul `data` (semantic layer)

AI tidak pernah menulis SQL dan server ini tidak memegang credential database bisnis. Datanya lewat
[semantic/](semantic/) (Cube Core): cube = entitas bisnis dengan measure (jumlah, total), dimensi (status dengan label
layar, nama, tanggal), dan segment (filter siap pakai).

| Tool | Fungsi |
|---|---|
| `data_model` | Daftar cube (ringkas, untuk pengguna juga `ready_queries`: query siap pakai untuk pertanyaan yang sering muncul), atau sampai 5 `cubes` sekaligus lengkap dengan member dan artinya, plus dokumen pengetahuan yang terkait |
| `data_query` | Query dengan member `cube.member`: measure, dimensi, filter, segment, time dimension, `ungrouped`; developer juga `show_sql` |

Aturan akses ditegakkan dua kali, di server ini (env dan `X-Owner-Id` dari token, bukan dari AI) dan di
[semantic/cube.js](semantic/cube.js) (token HS256 per panggilan berisi `env`, `audience`, `owner_id`):

- user: env app-nya, setiap cube yang disentuh difilter `owner_id`, maks. 500 baris, cube `middleware_*` ditolak;
- developer: env bebas (env tanpa database ditolak), semua usaha, maks. 5000 baris;
- setiap sesi database `default_transaction_read_only=on`; tetap pakai user SELECT saja
  ([semantic/readonly-role.sql](semantic/readonly-role.sql));
- kolom rahasia (password, token, key, secret) tidak pernah dijadikan member; baris yang di-soft-delete tidak dihitung.

Model: `semantic/cubes/<env>/<service>/*.yml`, per env seperti `knowledge/` (ditulis untuk prod, disalin ke uat dan dev
selama kodenya sama). Aturannya di [semantic/README.md](semantic/README.md) dan dicek otomatis oleh
`go run ./cmd/luma-index -check` dan `go test ./...`.

## Menjalankan

Butuh Go 1.25+ dan PostgreSQL 13+ (config full-text `indonesian`).

```sh
cp .env.example .env                    # isi LUMA_DATABASE_URL
go run ./cmd/luma-index -check          # baca dan cek knowledge/ dan semantic/cubes, tanpa database
go run ./cmd/luma-index                 # migrasi + bangun ulang indeks
go run ./cmd/luma-mcp                   # stdio, sebagai MCP_AUDIENCE
go run ./cmd/luma-mcp -transport http   # HTTP di LUMA_HTTP_ADDR/mcp; wajib MCP_USER_API_KEY dan/atau MCP_DEVELOPER_API_KEYS
```

Dengan Docker (server, indeks, Cube, Cube Store):

```sh
cp .env.example .env                       # LUMA_DATABASE_URL, API key MCP, CUBE_API_SECRET
cp semantic/.env.example semantic/.env     # database Luma dan Middleware AI per env, CUBEJS_API_SECRET (= CUBE_API_SECRET)
docker compose up -d --build               # index membangun ulang indeks dari knowledge/ di image, lalu mcp jalan
```

Deploy ke VPS otomatis lewat GitHub Actions setiap push ke `main` (test → build image ke GHCR → deploy SSH); detailnya
di [deploy/README.md](deploy/README.md).

`mcp` terbuka di `127.0.0.1:8090/mcp` (ubah `MCP_BIND`/`MCP_PORT`; pasang HTTPS di depannya sebelum dibuka lebih
luas). Cube tidak dipublikasikan ke luar; hanya `mcp` yang memanggilnya.

Memasang di Claude Code:

```sh
go build -o bin/luma-mcp.exe ./cmd/luma-mcp
claude mcp add luma -- D:/Projects/luma-mcp/bin/luma-mcp.exe                  # stdio
claude mcp add --transport http luma https://<host>/mcp --header "X-Api-Key: <API key developer>"
```

BE asisten memanggil `/mcp` dengan `X-Api-Key: <MCP_USER_API_KEY>`, `X-App-Env: dev|uat|prod`, dan
`X-Owner-Id` (owner_id usaha user yang login).

## Memperbarui pengetahuan (job)

Dokumen ditulis dari kode keempat repo oleh **Claude Code headless** (`claude -p`), mengikuti
[prompts/knowledge-service.md](prompts/knowledge-service.md) dan [prompts/knowledge-ui.md](prompts/knowledge-ui.md).
Per service/aplikasi dan per env (urutan prod → uat → dev):

| Keadaan | Yang dilakukan |
|---|---|
| `source_commits.<env>` = commit yang dijalankan env | tidak ada (gratis) |
| Commit env sudah bergerak | update dari diff (hanya dokumen yang terdampak) |
| Env belum punya dokumen, env sebelumnya commit-nya sama | disalin, tanpa AI |
| Env belum punya dokumen, commit-nya beda | disalin lalu diupdate dari diff |
| Belum ada dokumen sama sekali | tulis penuh (dibatasi `KNOWLEDGE_MAX_FULL`) |

Run yang gagal dikembalikan seperti semula (tulis penuh yang terhenti disimpan dan dilanjutkan run berikutnya). Setelah
itu route dibuat ulang (`luma-routes`) dan basis pengetahuan dicek. Laporan tiap run ada di `logs/knowledge/<tanggal>/`
(termasuk bagian **Temuan** keamanan, yang tidak pernah ditulis ke `knowledge/`).

```sh
go run ./cmd/luma-knowledge status                 # mana yang tertinggal dari branch-nya
go run ./cmd/luma-knowledge update -dry-run        # apa yang akan dijalankan
go run ./cmd/luma-knowledge update                 # jalankan (tulis file); review dengan git diff
go run ./cmd/luma-knowledge update ui/luma -env prod   # satu target, satu env
go run ./cmd/luma-knowledge update -index          # ... lalu bangun ulang indeks (live tanpa review)
go run ./cmd/luma-knowledge update -pr             # ... lalu commit ke branch baru + pull request (butuh origin & gh)
```

Saat ini keempat repo memakai `main` untuk dev, uat, dan prod, jadi job menulis prod lalu menyalinnya ke uat dan dev.
Setelah ada branch/tag rilis, ubah `environments` di `service.json` / `ui.json`.

Pengaturan model, router (mis. 9Router), timeout, dan budget di [.env.example](.env.example). Untuk menjalankan tiap
malam, daftarkan `go run ./cmd/luma-knowledge update` ke cron atau Task Scheduler dari folder repo ini.

## Menambah modul

1. Package baru `internal/modules/<nama>/` yang memenuhi `core.Module`: `Name`, `Title`, `Instructions` per audiens,
   dan `Register`, yang mendaftarkan tiap tool dengan `tool.Add` (struct input + handler; sematkan `tool.EnvArg` bila
   tool menjawab per env).
2. Pengaturannya dibaca di package itu (`LoadSettings()`), dan ditulis di `.env.example`.
3. Satu baris di `modules.All` ([internal/modules/modules.go](internal/modules/modules.go)).
4. `go test ./...`: test modul memastikan semua tool read only dan skema user tidak punya `env`.

Env dan usaha seorang user selalu dari `core.RequestContext` (API key dan header), tidak pernah dari argumen tool.

## Test

```sh
go test ./...                                         # unit test, termasuk tool lewat client MCP per audiens
LUMA_TEST_DATABASE_URL=postgres://... go test ./...   # + integrasi Postgres (MENGGANTI isi indeks di database itu)
```

## Tahapan

1. **Inti (selesai):** pola user/developer, per env, modul `service-context` lengkap.
2. **Isi pengetahuan (selesai):** Luma CRM dan Middleware AI (lihat [knowledge/README.md](knowledge/README.md)).
3. **Modul `data` (selesai):** Cube read only, user difilter usahanya; dibungkus Docker.
4. Modul `k8s`, `logs`, `work` mengikuti samb-dev-mcp.
5. Login Keycloak per orang (sekarang API key statis di header X-Api-Key).
