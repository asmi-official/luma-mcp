# semantic/

Semantic layer (Cube Core) di antara AI dan database bisnis. Satu-satunya client-nya modul `data` di luma-mcp; AI
tidak pernah menulis SQL dan tidak memegang credential database.

```
semantic/
├── cube.js              aturan akses (dijalankan Cube untuk setiap query)
├── cubes/
│   └── <env>/           dev, uat, prod: model yang berlaku di env itu
│       └── <service>/   nama folder = nama service di knowledge/services
│           └── *.yml    cube per area (mis. pembelian.yml)
├── readonly-role.sql    user database SELECT saja, untuk Cube
├── Dockerfile           image Cube berisi cube.js dan cubes/
└── .env.example         database per env (salin ke .env, jangan di-commit)
```

Seperti `knowledge/`, model ditulis untuk prod, lalu disalin ke uat dan dev selama env itu menjalankan kode yang sama.
Bila struktur database sebuah env berbeda (kolom baru belum rilis), ubah hanya folder env itu.

## Aturan akses (cube.js)

Token per panggilan dari luma-mcp membawa `env`, `audience`, dan untuk user `owner_id`:

| | User (web app Luma) | Developer |
|---|---|---|
| Env | env app-nya, dari `X-Luma-Context` yang ditandatangani backend Luma (tanpa itu: prod) | dev, uat, prod (env tanpa database ditolak) |
| Usaha | setiap cube yang disentuh difilter `owner_id` = `X-Owner-Id` | semua |
| Cube `middleware_*` | ditolak | boleh |
| Baris | maks. 500 | maks. 5000 |

Setiap sesi database dibuka `default_transaction_read_only=on`.

## Aturan model

Dicek otomatis (`go run ./cmd/luma-index -check`, `go test ./internal/semantic`); model yang melanggar tidak lolos:

1. Setiap cube punya `meta.service` = nama folder service-nya, dan `sql` atau `sql_table`.
2. Tepat satu dimensi `primary_key: true` (biasanya `id`, `public: true`).
3. Cube yang boleh dibaca user punya dimensi **`owner_id`** (usaha); untuk tabel anak tanpa kolom itu, ambil dari
   induknya dengan subquery, mis. `(SELECT c.owner_id FROM public.marketing_contents c WHERE c.id = {CUBE}.content_id)`.
4. Data yang tidak per usaha (database lain, mis. Middleware AI per akun) hanya untuk developer: nama `middleware_*`,
   `data_source: middleware`, `meta.developer_only: true`. Awalan baru: tambahkan di `DEVELOPER_ONLY` (cube.js) dan
   `developerOnlyPrefixes` (internal/semantic).
5. Join hanya ke cube yang ada di env yang sama dan dari data source yang sama.
6. Kolom rahasia (password, key, token, secret, hash, cookie, `*_enc`) tidak pernah dijadikan member.

Kebiasaan menulis (tidak dicek, tapi diikuti):

- Tabel dengan soft delete: `sql: SELECT * FROM public.<tabel> WHERE deleted_at IS NULL`.
- `title` dan `description` dalam bahasa Indonesia, memakai istilah layar; label status sama dengan yang tampil di UI
  (dimensi `case`), mis. `draft` → `Perlu Ditinjau`.
- `meta.topics`: kata yang dipakai pemilik usaha untuk isi cube itu ("untung", "uang keluar", "ekspansi"). Tampil di daftar
  cube, supaya AI menemukan data yang tepat walau istilah user berbeda dari nama cube.
- Nama dari master (flex_params) dijadikan dimensi lewat subquery (`products.category_name`), bukan join, karena baris
  master bawaan tidak punya `owner_id`.
- Kolom `date` sebagai time dimension: `sql: "{CUBE}.purchase_date::timestamp"`.
- Segment untuk filter yang sering ditanya (`purchases.draft`, `marketing_contents.perlu_ditinjau`).
- Dimensi `created_by` (email pembuat) supaya "data saya" bisa difilter.

## Menjalankan

Lewat `docker compose` di root repo (lihat README utama). `semantic/.env` berisi database per env:
`CUBEJS_DB_*_<ENV>` (Luma) dan `CUBEJS_DS_MIDDLEWARE_*_<ENV>` (Middleware AI), plus `CUBEJS_API_SECRET` yang sama
dengan `CUBE_API_SECRET` di `.env`.

## Data penjualan

`sales-order.yml` (`sales_orders`, `sales_order_items`, `delivery_orders`, `delivery_order_items`), `return.yml` (`return_orders`, `return_order_items`), `purchase-order.yml` (`purchase_orders`, `purchase_order_items`, `purchase_returns`, `purchase_return_items`), `produksi.yml` (`productions`, `material_uses`), `promo-supplier.yml` (`trade_promos`, `trade_promo_usages`, `supplier_agreements`, `debit_notes`), `penjualan.yml` (`transactions`, `transaction_items`, dan `product_pairs`) dan `tutup-kasir.yml` (`cashier_shifts`) baru ada di `dev`,
karena tabelnya belum dirilis ke prod. Saat backend yang menyimpan transaksi dirilis, salin semua file itu ke folder env-nya. Measure uang hanya menghitung transaksi
Lunas. Bila asal transaksi lain ditambah (marketplace), bedakan lewat `transactions.source_name`.
