# Alur dan status — luma-backend-projek

## Alur awal usaha

1. **Register** Owner (`akun-register`) → user `type_user = owner` + company **pusat** dengan `company_code`.
2. Owner membuat **Role Pengguna** (`role-pengguna`) dan **Kategori** produk (`master-flex-params`).
3. Owner menambah **Cabang** (`cabang-kelola`), opsional dengan akun **pengelola cabang**.
4. Owner menambah **Karyawan** (`karyawan-kelola`), memilih role dan cabang yang boleh dikelola, opsional dengan akses login.
5. Owner mengisi **Produk** (`produk-kelola`), lalu **Promo** (`promo-kelola`).
6. Owner menghubungkan **Midtrans** (`midtrans-hubungkan`) lalu mengaktifkan **Metode Pembayaran** non-tunai.
7. Berjualan di **Kasir** (`transaksi-kasir`) dan mencatat belanja di **Inventory** (`inventori-stok-masuk`).
8. Owner bertanya ke **Chat AI** (`chat-ai`) atau menyambungkan AI miliknya lewat **Luma MCP** (`luma-mcp-sambungan`).
9. Aplikasi lain yang butuh data usaha dihubungkan Owner lewat **API integrasi** di Profil (`api-integrasi`).
9. Pemasaran: **AI Connect** → **Akun Sosial Media** → **Brief & Aset** → **Konten** atau **Jadwal Tayang**.

## Status per entitas

| Entitas | Kolom | Nilai | Perpindahan |
|---|---|---|---|
| `promos` | `status` | `Aktif`, `Terjadwal`, `Nonaktif`, `Selesai` | awal dari periode; worker: `Terjadwal`→`Aktif`, `Aktif`↔`Terjadwal` (jam), `Aktif`→`Selesai`; toggle ↔ `Nonaktif`; `Selesai` tidak bisa diubah |
| `inventories` | (dihitung) | Baru, Dipakai, Habis | dari `stock` dan `remaining_stock`; urutan pakai dari yang masuk lebih dulu |
| `transactions` | `status` | `pending`, `paid`, `partial`, `cancelled`, `refunded` | Tunai langsung `paid`; QRIS/VA/E-Wallet `pending` → `paid` / `cancelled` menurut Midtrans; `partial` = DP atau pelunasan SO lewat Midtrans, bukan penjualan dan tidak tampil di Riwayat; `paid` → `refunded` lewat Batalkan Transaksi, atau otomatis saat seluruh Sales Order dikembalikan lewat Return (`return_order_id`) |
| `cashier_shifts` | `closed_at` | kosong = buka, terisi = ditutup | Buka Kasir → Tutup Kasir (`tutup-kasir`) |
| `sales_orders` | `status` | `waiting`, `confirmed`, `paid`, `sent`, `rejected`, `cancelled` | `waiting` → `confirmed` (Terima, atau langsung saat dibuat admin) / `rejected`; `confirmed` → `paid` = boleh dikerjakan (lunas, DP sudah cukup, atau Tempo disetujui customer) / `cancelled`; lunas = `paid_at` terisi, bisa sebelum atau sesudah `sent`; `paid` → `sent` (semua barangnya di DO yang `received`); selama `paid`, layar menampilkan **Dikirim Sebagian**, **Dalam Pengiriman**, atau **Menunggu Return** menurut DO-nya, tanpa nilai baru di kolom ini; semua barangnya dikembalikan lewat Return dan uangnya sudah ditransfer → `cancelled` |
| `delivery_orders` | `status` | `shipping`, `checking`, `received`, `cancelled` | `shipping` → `checking` (foto dari customer, hanya jasa angkut) / `received` (foto dari penjual) / `cancelled` (Batalkan DO, wajib alasan); `checking` → `received` / `shipping` (fotonya ditolak). Diterima kurang tetap `received`; sisanya dikirim dengan DO baru |
| `return_orders` | `status` | `proposed`, `revising`, `open`, `done`, `cancelled` | `proposed` → `open` (disetujui customer atau supplier, resmi) / `revising` (Minta Diubah) → `proposed` lagi (Ubah Jumlah); `open` → `done` (semua barang penggantinya diterima customer, atau uang kembali beserta bukti transfernya disimpan; ke supplier: semua pengganti datang) / `cancelled` (Batalkan Return, wajib alasan) |
| `purchase_orders` | `status` | `ordered`, `partial`, `received`, `cancelled` | `ordered` → `partial`/`received` (Terima Barang) / `cancelled` (Batalkan PO, sebelum ada yang datang); `partial` → `received` (semua datang, atau Sisanya Tidak Dikirim). Pembayaran terpisah: `paid_amount` bertambah tiap pembayaran, `paid_at` terisi saat lunas, lalu dicek supplier di `purchase_payments`; persetujuan supplier terpisah: `approved_at`, tidak menahan barang datang |
| `purchase_payments` | dari kolom waktunya | menunggu dicek, diterima (`received_at`), belum diterima (`denied_at`), dibatalkan (`cancelled_at`) | menunggu → diterima (supplier, atau otomatis 3 hari sejak `sent_at` pertama; otomatis = `received_by` kosong) / belum diterima; belum diterima → menunggu (Kirim Bukti Lagi, tanpa penutupan otomatis) / dibatalkan |
| `trade_promos` | `status` | `draft`, `waiting_owner`, `proposed`, `revising`, `active`, `stopped`, `cancelled` | ditanggung supplier: `proposed` → `active` (Saya Setuju) / `revising` (Minta Diubah) → `proposed` lagi; ditanggung sendiri: langsung `active`, atau `waiting_owner` → `active` (Izinkan) kalau dibuat karyawan; `active` → `stopped` (penjual atau supplier); yang belum resmi → `cancelled`. Selesai karena tanggal tidak mengubah `status` |
| `supplier_agreements` | `status` | `draft`, `proposed`, `revising`, `active`, `stopped`, `cancelled` | `draft` → `proposed` → `active` (Saya Setuju) / `revising` (Minta Diubah) → `proposed` lagi; `active` → `stopped` (Hentikan Kesepakatan); yang belum resmi → `cancelled`. Selesai karena tanggal tidak mengubah `status` |
| `debit_notes` | `status` | `proposed`, `revising`, `open`, `paid`, `cancelled` | `proposed` → `open` (supplier setuju, resmi) / `revising` → `proposed` lagi / `cancelled`; `open` → `paid` saat penjual menyetujui penggantian yang menutup sisanya |
| `credit_notes` | `status` | `review`, `proposed`, `revising`, `transfer`, `balance`, `done`, `cancelled` | dibuat karyawan `review` → `proposed` (Izinkan & Kirim); dibuat Owner langsung `proposed`; `proposed` → `revising` (Minta Diubah) → `proposed`/`review` lagi; Saya Setuju → `transfer` (ada yang ditransfer) / `balance` (ada saldo) / `done`; `transfer` → `done` (Catat Transfer); batal hanya sebelum disetujui |
| `debit_note_payments` | `status` | `waiting`, `accepted`, `rejected` | `waiting` → `accepted` (Setuju) / `rejected` (Tidak Sesuai). Paling banyak satu yang `waiting` per debit note |
| `productions` | `status` | `running`, `done`, `cancelled` | `running` → `done` (Produksi Selesai, hasilnya masuk stok produk) / `cancelled` (Batalkan Produksi, wajib alasan, bahannya kembali) |
| `feedbacks` | `status` | `submitted`, `reviewing`, `in_progress`, `resolved`, `rejected` | diubah tim Luma langsung |
| `purchases` | `status` | `Draft`, `Selesai`, `Void` | `Draft`→`Selesai`/`Void`; hanya `Draft` yang bisa diubah |
| `karyawans` | `active` | true/false | akses login; dicek saat login |
| `payment_methods` | `active` | true/false | non-tunai butuh Midtrans `is_connected` |
| `payment_gateways` | `environment` + `is_active` | `sandbox`/`production` | mode yang dipakai untuk pembayaran baru; paling banyak satu per usaha |
| `payment_gateways` | `is_connected` | true/false | true setelah Server Key lolos uji |
| `ai_connector_credentials` | `source`, `is_connected` | `own`/`automatic` | key ditolak → `is_connected = false` (own) atau diperbarui sendiri (automatic) |
| `marketing_social_accounts` | `status` | `connected`, `expired`, `error` | tes/perpanjang berhasil → `connected`; token habis atau cek gagal → `expired` |
| `marketing_contents` | `status` | `queued`, `generating`, `draft`, `approved`, `rejected`, `failed` | lihat `pemasaran-konten-ai` |
| `marketing_content_scenes` | `status` | `pending`, `generating`, `done`, `failed` | adegan video; yang gagal dibuat lagi lewat Lanjutkan |
| `marketing_publications` | `status` | `pending`, `publishing`, `published`, `failed`, `skipped`, `cancelled`, `manual` | lihat `pemasaran-jadwal-dan-tayang` |
| `marketing_schedules` | `is_active` | true/false | aktif harus punya jam tayang yang akan datang |

## Alur stok

| Kejadian | Stok produk (Diproduksi dulu) | Bahan di Inventory |
|---|---|---|
| Transaksi Kasir atau menu QR lunas | berkurang | berkurang untuk produk **Dibuat saat dipesan** |
| Transaksi itu dibatalkan | kembali kalau masih bisa dijual | kembali kalau pesanannya **Belum dibuat** |
| Sales Order dipesan atau lunas | tidak berubah | tidak berubah |
| Delivery Order terbit, juga barang pengganti return | berkurang | berkurang untuk produk **Dibuat saat dipesan** |
| Delivery Order diterima kurang | yang kembali dan masih bagus kembali | tidak berubah |
| Delivery Order dibatalkan | kembali sebanyak yang kembali ke gudang | kembali kalau barangnya **Belum dibuat** |
| Produksi dimulai / dibatalkan / selesai | tetap / tetap / bertambah sebanyak hasil yang jadi | berkurang / kembali / tetap terpakai |
| Barang dari Purchase Order diterima | tidak berubah | bertambah, tanpa yang ditolak |
| Return barang rusak dari customer | tidak berubah, barang rusak tidak masuk stok | tidak berubah |
| Return **Tidak Bisa Dipenuhi** | tidak berubah, barangnya belum pernah keluar | tidak berubah |
| Return ke supplier disetujui / dibatalkan sesudahnya | tidak berubah | berkurang / kembali |
| Barang pengganti dari debit note disetujui | bertambah sebanyak yang datang baik | bertambah untuk produk **Dibuat saat dipesan** dengan satu macam bahan |

Produk **Dibuat saat dipesan** tidak punya stok sendiri; yang bisa dijual dihitung dari bahannya. Sales Order yang lunas tidak menahan stok.

## Alur pemasaran AI

```
Brief (warna brand wajib) ─┐
Kategori konten ───────────┼─▶ Konten (queued) ─worker─▶ generating ─▶ draft / approved / failed
Akun sosial media ─────────┤                                         │
Referensi Pustaka Aset ────┘                                         ▼
Jadwal tayang ─perencana (2 jam / 24 jam sebelum)─▶ Tayang (pending) ─penerbit─▶ published / manual / failed / skipped
```

- Konten untuk akun **otomatis** diposting tanpa menunggu persetujuan; akun **manual** menunggu konten disetujui lalu
  tayang menjadi `manual` (pemilik mengunggah sendiri, lalu **Tandai Sudah Tayang**).
- Semua panggilan AI memakai secret key usaha ke Middleware AI (`X-API-Key`), endpoint OpenAI-compatible
  `/v1/chat/completions`, `/v1/images/generations`, `/v1/images/edits`, `/v1/videos/generations`, `/v1/music/generations`.

## Worker (berjalan di proses backend)

| Worker | Interval | Tugas |
|---|---|---|
| `promo-status` | 5 menit | selaraskan status promo dengan tanggal/jam |
| `social-token-refresh` | 15 menit | perpanjang token sosial media (TikTok 2 jam sebelum habis; IG/FB 7 hari) |
| `marketing-content-generation` | 5 detik | proses antrean konten AI satu per satu; `generating` > 150 menit → gagal |
| `marketing-schedule-planner` | 1 menit | buat konten + tayang untuk jam tayang yang dekat |
| `marketing-publisher` | 30 detik | posting tayang jatuh tempo; `publishing` > 10 menit → gagal |
| `marketing-audience` | 30 menit | baca audiens dan hasil postingan akun Instagram/Facebook yang datanya lebih dari 6 jam |
| pengecek pembayaran transaksi | 1 menit | baca status Midtrans untuk transaksi `pending` |
| `copy-jobs` | 5 menit | Menandai gagal salin produk atau kategori yang terputus karena server dimulai ulang |
| `notifications` | 5 menit | Mengabarkan promo yang berakhir besok dan perubahan status laporan; menghapus notifikasi lebih dari 90 hari |
| `trade-promo` | 15 menit, mulai pukul 09.00 WIB | Mengingatkan batas klaim promo dan penggantian debit note, dan mengirim laporan promo ke supplier tiap Senin |

## Integrasi

- **Middleware AI**: daftar akun otomatis (`/api/auth/register`, `/api/auth/login`, `/api/api-keys`), akun AI
  (`/api/ai/*`), layar login noVNC diproksikan lewat `/api/ai-connector/login/vnc`, generasi `/v1/*`.
- **Midtrans**: uji credential (`GET /v2/<order dummy>/status`; 404 = credential valid), membuat tagihan QRIS/VA/e-wallet,
  menerima callback, dan membaca statusnya. Lunas hanya bila Midtrans mengatakan lunas.
- **luma-mcp**: Chat AI lewat middleware (`X-Luma-Context`), Luma MCP langsung dari backend (`/mcp`).
- **Meta / TikTok**: OAuth, uji token (baca profil), perpanjang token, posting foto/video/Reels.

## Konfigurasi yang mengubah perilaku

| Variabel | Pengaruh |
|---|---|
| `NODE_ENV=development` / `DB_SYNC_ALTER` | auto `sequelize.sync({ alter: true })` saat start (jangan di production) |
| `BASE_URL` | membentuk `file_url` upload |
| `PUBLIC_BASE_URL` / `OAUTH_REDIRECT_BASE_URL` | alamat publik file (Instagram mengambil file sendiri, wajib HTTPS), callback OAuth, callback Midtrans, alamat Luma MCP |
| `ENCRYPTION_KEY` | kunci credential; diganti = credential lama tidak terbaca |
| `MIDDLEWARE_BASE_URL` kosong | AI Connect menampilkan "Luma AI belum disambungkan" |
| `LUMA_CONTEXT_SECRET`, `LUMA_APP_ENV` | wajib untuk Chat AI dan Luma MCP |
| `LUMA_MCP_URL`, `LUMA_MCP_API_KEY`, `FRONTEND_URL` | wajib untuk menu Luma MCP; kosong = "belum disiapkan" |
| `AI_IMAGE_MODEL` | model gambar yang diminta ke middleware |

```relasi
Register | lalu | Cabang
Cabang | lalu | Karyawan
Produk | lalu | Event & Promo
Produk | lalu | Kasir
Produk | lalu | Inventory
Metode Pembayaran | lalu | Kasir
Kasir | lalu | Riwayat Transaksi
Sales Order | lalu | Debit & Credit Note
Purchase Order | lalu | Debit & Credit Note
Order Customer | lalu | Riwayat Transaksi
Midtrans | lalu | Metode Pembayaran
AI Connect | lalu | Akun Sosial Media
Akun Sosial Media | lalu | Brief & Aset
Brief & Aset | lalu | Konten
Konten | lalu | Jadwal Tayang
Jadwal tayang | menghasilkan | Konten pemasaran
Konten pemasaran | lalu | Tayang konten
```
