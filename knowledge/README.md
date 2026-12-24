# knowledge/

Pengetahuan yang dilayani modul `service-context`. Formatnya sama dengan samb-dev-mcp. Setelah apa pun di folder
ini berubah, jalankan `go run ./cmd/luma-index` supaya indeks di PostgreSQL dibangun ulang. Server yang sedang jalan
memuat versi baru dalam 30 detik, tanpa restart.

Sumber kode (dev = branch `main`; uat dan prod = tag rilis `v*` terbaru, diatur di `environments`):

| Folder | Repo |
|---|---|
| `services/luma-backend-projek` | https://github.com/asmi-official/luma-backend-projek |
| `services/middleware-skill-mcp-9router-ai` | https://github.com/Bauagg/middleware-skill-mcp-9router-ai |
| `ui/luma` | https://github.com/asmi-official/luma-frondend-projek |
| `ui/middleware-ai` | https://github.com/Bauagg/middleware-skill-mcp-9router-ai-fe |

```
knowledge/
├── platform/          peta sistem, glosarium (05-glosarium), kontak-bantuan (sama untuk semua env)
├── proxy/
│   └── <env>/              dev, uat, prod
│       └── <app>/          sistem: luma, middleware-ai (dari "app" di service.json)
│           └── <service>.json  route satu backend: path, pemeriksaan akses. Dibuat script:
│                               go run ./cmd/luma-routes (jangan ditulis tangan)
├── ui/
│   └── <app>/              satu folder per aplikasi web (luma, middleware-ai)
│       ├── ui.json         judul, repo, path, environments, areas dan source_commits per env
│       └── <env>/          00-menu.md + satu file per area menu
└── services/
    └── <service>/          nama folder = nama repo service
        ├── service.json    judul, app, repo, environments, schemas, upstreams, source_commits per env
        └── <env>/          dev, uat, prod: dokumen kode yang berjalan di env itu
            ├── 01-ringkasan.md, 02-alur.md, 03-database.md, 04-katalog-error.md
            └── usecase/<area>-<aksi>.md
```

Cek sebelum membuat PR (tanpa database):

```
go run ./cmd/luma-index -check
```

## service.json

```json
{
  "title": "Sales order (CPO, SO, DO)",
  "repo": "https://github.com/<org>/service-sales-order.git",
  "environments": { "dev": { "branch": "master" }, "uat": { "branch": "uat" }, "prod": { "tag": "*" } },
  "schemas": ["service_sales_order", "service_masters"],
  "upstreams": ["service-sales-order"],
  "source_commits": { "dev": "656325cb...", "uat": null, "prod": null }
}
```

| Kunci | Arti |
|---|---|
| `title` | Nama singkat di `list_services` |
| `app` | Sistem tempat service ini (mis. `luma`, `middleware-ai`): route-nya ditulis ke `proxy/<env>/<app>/`. Beberapa service boleh satu `app`; kosong = nama service-nya |
| `repo` | URL repo service |
| `environments` | Per env (`dev`, `uat`, `prod`): `{"branch": ...}`, `{"tag": "<glob>"}`, atau `{"release": true}`; `null` bila tidak di-deploy; `review` bila perlu dicek orang |
| `schemas` | Schema database yang dimiliki (pertama) atau dibaca |
| `upstreams` | Host yang diteruskan service-proxy ke service ini, untuk menghubungkan API ke service |
| `source_commits` | Per env, commit asal dokumen di `<env>/` |
| `routes` | Opsional, untuk `luma-routes`: `checks` = pemeriksaan global yang berlaku ke semua route (mis. `auth`), `public` = pengecualian `"METHOD /path"` (method `*` = semua, akhiran `*` = sisa path) → pemeriksaan pengganti (`""` = tidak ada), `source` = letaknya di kode |

## Menjaga tetap benar

- `go run ./cmd/luma-knowledge status`: dokumen mana yang tertinggal dari branch env-nya.
- `go run ./cmd/luma-knowledge update`: memperbarui yang tertinggal dari diff (Claude Code headless, mengikuti
  `prompts/`), menyalin antar env yang commit-nya sama, membuat ulang route.
- Dokumen hasil AI direview sebelum dipakai (git diff atau pull request `-pr`), terutama Validasi, Aturan bisnis, dan
  Catatan / belum jelas.
- `ui.json` wajib punya `environments` (branch yang dijalankan tiap env), sama seperti `service.json`.

## Route (`proxy/<env>/<app>/<service>.json`)

Satu file per env per service, di folder sistemnya (`app` di `service.json`): `proxy/prod/luma/luma-backend-projek.json`,
`proxy/prod/middleware-ai/middleware-skill-mcp-9router-ai.json`. Backend baru yang masih bagian Luma cukup diberi
`"app": "luma"` dan route-nya ikut masuk `proxy/<env>/luma/`. Server menggabungkan semua file sebuah env; hasil
`trace_route` dan `list_routes` menyebut `app`-nya.

Tidak ada service-proxy di sistem ini: `go run ./cmd/luma-routes` meng-clone/fetch setiap repo service (ke
`LUMA_REPOS_DIR`, bawaan `~/.cache/luma-mcp/repos`), membaca branch tiap env, lalu mengekstrak route yang dideklarasikan
kode: Express (`src/index.ts` → `app.use`/`router.use` → `router.<method>`) dan Gin (parser AST Go dari
`router.Register` → grup → `RegisterRoutes`). `scopes` berisi pemeriksaan akses (`login`, `auth`, `user`, `admin`,
`login-token`, ...). `-offline` memakai clone apa adanya.

## Glosarium (`platform/05-glosarium.md`)

Satu baris per istilah. Pencarian menemukan sebuah bagian dokumen lewat sebutan mana pun, dan relasi memperlakukan
semuanya sebagai satu hal. Kolom "Sama dengan" dipisah koma, hanya untuk sebutan yang benar-benar berarti sama.

```
| Istilah | Sama dengan | Arti |
|---|---|---|
| CPO | Customer PO, PO customer | PO dari customer, lalu di-generate menjadi SO |
```

## Relasi (blok ```` ```relasi ````)

Setiap dokumen menulis **hubungan antar-hal** dalam blok ```` ```relasi ````, satu per baris:
`<dari> | <hubungan> | <ke>`. Server menyatukan blok-blok ini (ditambah route proxy, tabel menu `ui/<env>/00-menu.md`,
schema di service.json, dan glosarium) menjadi graph per env, yang ditelusuri tool `explore` dan `trace_path`.

```relasi
CPO | lalu | SO
SO Generation — tombol Submit | memanggil | PUT /api/sales-orders/{sales_order_id}/submit
failed to convert UOM for item %s: %v | ditolak bila | Aturan: konversi UoM item harus ada
Aturan: konversi UoM item harus ada | membutuhkan | Master konversi UoM
Master konversi UoM | ditangani oleh | Tim IT
```

| Jenis | Nama hubungan | Untuk |
|---|---|---|
| alur | `lalu`, `menghasilkan`, `memanggil`, `dipanggil oleh` (dibalik jadi `memanggil`), `diteruskan ke`, `mengirim ke`, `mengirim notifikasi ke`, `membaca dari`, `mengubah status menjadi`, `membuka` | urutan, panggilan, perubahan status |
| berisi | `berisi`, `bagian dari` (dibalik jadi `berisi`), `menyimpan data di` | menu dan layarnya, dokumen dan barisnya, service dan datanya |
| menyatakan | `membutuhkan`, `ditolak bila`, `diatur di`, `ditangani oleh`, `berarti`, `muncul saat`, `dicek oleh` | aturan, syarat, tempat pengaturan, penanggung jawab |
| mirip | `sama dengan`, `mirip`, `dibedakan dengan` | sebutan lain, hal yang sering tertukar |

Nama lain tetap dibaca (sebagai "menyatakan"), tetapi `luma-index` memperingatkannya: tambahkan ke
`internal/knowledge/relations.go` atau ganti namanya.

**Nama hal** harus sama persis di semua dokumen, supaya hubungan dari dokumen yang berbeda tersambung:

| Hal | Ditulis sebagai | Contoh |
|---|---|---|
| Menu | label persis di sidebar | `SO Generation` |
| Tombol | `<menu> — tombol <label>` | `SO Generation — tombol Submit` |
| Layar | URL browser-nya | `/sales/sales-order-generations/edit/{id}` |
| API | `METHOD /api/...` persis seperti `proxy/<env>/<app>/<service>.json` (parameter `{nama}`) | `POST /api/customer-purchase-orders` |
| Service | nama foldernya | `service-sales-order` |
| Usecase | `<service>/usecase/<file>` | `service-sales-order/usecase/so-submit` |
| Dokumen/istilah bisnis | istilah di `platform/05-glosarium.md` | `CPO`, `SO`, `DO`, `Invoice` |
| Status | `<istilah> <status persis>` | `SO DRAFT`, `SO On Hold` |
| Error | pesan persis seperti di kode, dengan `%s`/`%d`/`%v` | `failed to convert UOM for item %s: %v` |
| Aturan | `Aturan: <kalimat pendek>` | `Aturan: SO On Hold tidak bisa di-submit` |
| Data master / pengaturan | `Master <nama>` / `Setting <nama>` | `Master konversi UoM`, `Setting COD customer` |
| Tim | seperti di `platform/kontak-bantuan.md` | `Tim IT` |

Tulis hanya hubungan yang terbukti dari kode (atau dari tim, untuk kontak), sama seperti isi dokumen lainnya.

## Katalog error

`explain_response` mencocokkan respons yang ditempel user ke **setiap pesan yang dikutip** di dokumen service
(dalam backtick atau tanda kutip, minimal 8 karakter), dengan `%s`/`%d`/`%v` dianggap terisi. Baris di
`04-katalog-error.md` didahulukan karena ditulis untuk user. Jadi tulis pesan error **persis** seperti di kode.
