# deploy/

Deploy ke VPS lewat GitHub Actions ([.github/workflows/ci-cd.yml](../.github/workflows/ci-cd.yml)):

1. **test** (setiap push dan PR): `gofmt`, `go vet`, `go test`, `luma-index -check` (knowledge + model Cube),
   sintaks `cube.js`.
2. **images** (push ke `main`): build `ghcr.io/asmi-official/luma-mcp` dan `ghcr.io/asmi-official/luma-mcp-cube`,
   tag `main` dan commit-nya.
3. **deploy** (setelah images): salin [docker-compose.yml](docker-compose.yml) ke `/opt/luma-mcp` di VPS, tarik image
   commit itu, `docker compose up -d`, lalu tunggu `/health` sehat (gagal → log ditampilkan, job merah).

luma-mcp hanya memakai branch `main`: ini server MCP, bukan aplikasi yang punya env sendiri. Env dev/uat/prod ada di
dalam datanya (pengetahuan per env, database per env di Cube).

## Di VPS

```
/opt/luma-mcp/
├── docker-compose.yml   disalin workflow dari deploy/docker-compose.yml (jangan diubah di VPS)
├── .env                 pengaturan server (chmod 600)
└── cube.env             database untuk Cube (chmod 600)
```

`.env` (kunci yang dipakai; contoh lengkap di [.env.example](../.env.example)):

| Kunci | Isi |
|---|---|
| `LUMA_DATABASE_URL` | indeks pengetahuan, `postgres://...@postgres-dev:5432/luma_mcp?sslmode=disable` (lewat network `data-net`) |
| `MCP_USER_API_KEY` | key BE asisten (Luma, Middleware AI) |
| `MCP_DEVELOPER_API_KEYS` | `nama:key`, dipisah koma |
| `CUBE_API_SECRET` | sama dengan `CUBEJS_API_SECRET` di `cube.env` |
| `IMAGE_TAG` | ditulis workflow saat deploy (commit yang berjalan); jangan diubah tangan |

`cube.env` (contoh lengkap di [semantic/.env.example](../semantic/.env.example)): `CUBEJS_DB_*_DEV` dan
`CUBEJS_DS_MIDDLEWARE_*_DEV` ke `postgres-dev:5432`, `CUBEJS_*_PROD` ke `postgres:5432` (Postgres prod, juga di
`data-net`), `CUBEJS_API_SECRET`. Per 22-12-2026 database `luma` dan `middleware_skill_ai` belum ada di Postgres prod:
query prod menjawab `database "luma" does not exist` sampai backend-nya membuatnya, lalu langsung terbaca tanpa
mengubah apa pun. Setelah mengubah `cube.env`: `docker compose up -d --force-recreate cube`.

Perintah manual di `/opt/luma-mcp`:

```sh
docker compose ps
docker compose logs -f mcp          # atau cube, index
docker compose up -d                # jalankan lagi image yang terakhir di-deploy (IMAGE_TAG di .env)
curl -s http://127.0.0.1:8090/health
```

## Secret GitHub

| Secret | Isi |
|---|---|
| `VPS_HOST` | IP VPS |
| `VPS_USER` | user SSH |
| `VPS_SSH_KEY` | private key deploy (ed25519, khusus workflow ini; public key-nya di `authorized_keys` VPS) |
| `VPS_KNOWN_HOSTS` | host key VPS, supaya SSH tidak menerima host lain |

Image ditarik dengan token run itu sendiri (`GITHUB_TOKEN`), lalu `docker logout`: VPS tidak menyimpan token GitHub.
