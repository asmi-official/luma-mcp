# Ringkasan — luma-backend-projek

Backend REST API **Luma CRM**: aplikasi web untuk pemilik usaha kecil (toko, kafe) dan karyawannya. Luma mengelola
usaha (company pusat dan cabang), karyawan dan akses per menu dan cabang, katalog produk, promo, penjualan **Kasir**, stok masuk
barang dan bahan, pengeluaran, metode pembayaran (Midtrans), **Chat AI**, serta **pemasaran berbasis AI**: brief brand, konten gambar/video yang dibuat AI, jadwal
tayang, dan posting otomatis ke Instagram, Facebook, dan TikTok. Fitur AI berjalan lewat **Middleware AI**
(`middleware-skill-mcp-9router-ai`).

Teknologi: Node.js + TypeScript, Express 5, Sequelize 6, PostgreSQL (database `luma`), migrasi Umzug, JWT (access 15 menit,
refresh 7 hari), bcrypt, AES-256-GCM untuk credential, Multer (upload ke disk), Winston, worker latar belakang di proses
yang sama. Semua API di bawah `/api` (port bawaan 4000), file upload di `/files/<nama>`.

## Konsep penting

- **Usaha (owner)**: satu Owner = satu usaha. Semua data punya `owner_id`; tidak pernah dikirim client, selalu diturunkan
  dari token: Owner → dirinya; karyawan/pengelola cabang → `header_id`-nya (id Owner). Data milik usaha lain dijawab
  "tidak ditemukan" (404).
- **Data per cabang**: produk, kategori, promo, stok masuk, transaksi, pengeluaran, dan data pemasaran masing-masing milik satu
  cabang (`company_id`). Owner melihat semua cabang; karyawan hanya cabang yang diberikan (`karyawan_branches`), pengelola cabang
  hanya cabangnya. Data cabang lain dijawab "tidak ditemukan" (404).
- **Akses menu**: karyawan hanya bisa memakai menu di role-nya; dicek server di setiap permintaan (`requireMenu`).
- **Role**: `Owner` (persis, huruf O besar) adalah role khusus. Role lain dibuat Owner di **Role Pengguna**. Asal user
  (`type_user`): `owner` (register), `pengelola_cabang` (form Cabang), `karyawan` (menu Karyawan), `pembeli` (daftar di toko online, tanpa usaha dan tanpa menu).
- **Company pusat dan cabang**: satu tabel `companies`; pusat dibuat saat registrasi, cabang `company_cabang = true`
  menunjuk pusat lewat `header_id`. `company_code` 4 karakter acak dipakai di nomor dokumen.
- **Nomor dokumen**: naming series per usaha + tahun + kode company: produk `PROD/2026/K7QD/0000001`, karyawan
  `EMP/...`, pembelian `PBL/...`, laporan masukan `FB/...`. Sales Order `SO/...`, Delivery Order `DO/...`, return `RT/...`, Purchase Order `PO/...`, produksi `PRD/...`, Surat Promo `PRM/...`, kesepakatan harga `HRG/...`, kesepakatan biaya `BYA/...`, debit note `DN/...`. Transaksi memakai `TRX-...`.
- **Master data serbaguna** `flex_params`: kategori produk, role, menu aplikasi, metode bayar, satuan, asal
  transaksi, bank VA, e-wallet, platform sosial media, kategori konten.
- **Format respons**: sukses `{status:"success", message, data[, meta]}`; gagal `{status:"fail"|"error", message[, errors:[{field, message}]]}`.
- **Daftar**: `page`, `limit` (maks. 100), `sort`, `order`, `filter` (JSON array `{key, operator, value}`, operator
  `equal`, `notEqual`, `like`, `in`, `gt`, `gte`, `lt`, `lte`), dan `search` di beberapa modul.

## Daftar usecase

| Usecase | Pemicu | Isi |
|---|---|---|
| `usecase/akun-register` | `POST /api/users/register` | Daftar Owner + company pusat |
| `usecase/akun-login` | `POST /api/users/login`, `/refresh-token` | Login, token, karyawan nonaktif |
| `usecase/akun-lupa-password` | `/api/password-resets` | Kode OTP lewat email, ganti password |
| `usecase/akun-profil` | `GET`/`PUT /api/users/profile` | Profil dan foto sendiri |
| `usecase/akun-user-karyawan` | `/api/users` (`POST`, `GET`/`DELETE /{id}`) | Endpoint lama user karyawan |
| `usecase/company-kelola` | `/api/companies` | Company pusat |
| `usecase/dashboard` | `/api/dashboard` | Ringkasan penjualan satu periode dan insight AI |
| `usecase/cabang-kelola` | `/api/cabangs` | Cabang + akun pengelola cabang |
| `usecase/karyawan-kelola` | `/api/karyawan` | Karyawan, akses login, reset password |
| `usecase/role-pengguna` | `/api/role-menu-permissions` | Role dan akses menu |
| `usecase/master-flex-params` | `/api/flex-params` | Kategori, menu, role, metode bayar (master) |
| `usecase/kategori-salin-cabang` | `/api/flex-params/categories/copy` | Menyalin kategori ke cabang lain |
| `usecase/produk-kelola` | `/api/products` | Produk, SKU, foto |
| `usecase/produk-salin-cabang` | `/api/products/copy` | Menyalin produk ke cabang lain |
| `usecase/menu-pelanggan` | `/api/customer-menus`, `/api/customer-orders` | Menu, pesanan, dan invoice pelanggan dari QR code, tanpa login |
| `usecase/order-customer` | `/api/transactions/customer-orders`, `/{id}/delivery` | Antrean pesanan menu QR yang belum dikirim, dan history-nya |
| `usecase/toko-online` | `/api/shops`, `/api/buyer-orders` | Toko online partai, akun pembeli, dan pesanannya |
| `usecase/sales-order` | `/api/sales-orders`, `/api/sales-invoices` | Pesanan partai: terima, buat sendiri, tagihan, dan bukti transfer |
| `usecase/delivery-order` | `/api/sales-orders/{id}/deliveries`, `/api/delivery-orders` | Kirim pesanan partai: surat jalan bertahap, daftar DO & POD, dan bukti terima |
| `usecase/cek-dokumen` | `/api/document-checks` | QR di invoice dan surat jalan, dan siapa yang memegang dokumennya |
| `usecase/return-penjualan` | `/api/return-orders` | Barang rusak dari DO, atau SO lunas yang tidak bisa dipenuhi, dengan persetujuan customer |
| `usecase/whatsapp-invoice` | `/api/whatsapp` | Menghubungkan WhatsApp Owner dan mengirim struk PDF otomatis |
| `usecase/promo-kelola` | `/api/promos` + worker `promo-status` | Promo dan status otomatis |
| `usecase/inventori-stok-masuk` | `/api/inventories/batches` | Stok masuk barang dan takaran produk |
| `usecase/supplier-kelola` | `/api/suppliers` | Supplier: kontak, rekening, dan status aktif pemasok per cabang |
| `usecase/produksi` | `/api/productions` | Olah bahan Inventory menjadi stok produk |
| `usecase/purchase-order` | `/api/purchase-orders` | Pesan bahan ke supplier, barang datang, dan pembayarannya |
| `usecase/hutang-piutang` | `/api/debts` + worker `payment-reminder` | Tagihan customer dan hutang ke supplier yang belum lunas, dan batas hutang |
| `usecase/promo-supplier` | `/api/trade-promos`, `/api/supplier-promos` | Promo dan bonus Sales Order yang disetujui supplier |
| `usecase/debit-note` | `/api/debit-notes`, `/api/supplier-debit-notes` + worker `trade-promo` | Menagih promo, bonus, salah harga, dan biaya ke supplier sampai lunas |
| `usecase/credit-note` | `/api/credit-notes`, `/api/customer-credit-notes` | Potongan untuk customer sesudah SO disetujui: memotong tagihan, saldo, atau transfer |
| `usecase/kesepakatan-supplier` | `/api/agreements`, `/api/supplier-agreements`, `/api/public-supplier-agreements` | Harga dan biaya yang disepakati dengan supplier, dan daftar semua kesepakatan |
| `usecase/return-pembelian` | `/api/purchase-returns` | Barang rusak dari PO, dengan persetujuan supplier |
| `usecase/pengeluaran-pembelian` | `/api/purchases` | Pengeluaran/pembelian dan bukti |
| `usecase/transaksi-kasir` | `/api/transactions` + worker pengecek pembayaran | Kasir, QRIS, Riwayat Transaksi |
| `usecase/metode-pembayaran` | `/api/payment-methods` | Tunai, QRIS, VA, E-Wallet |
| `usecase/midtrans-hubungkan` | `/api/payment-gateway` | Credential Midtrans |
| `usecase/dokumen-upload` | `/api/documents` | Upload file |
| `usecase/chat-ai` | `/api/ai-analyst` | Tanya jawab Owner dengan AI, unduh file |
| `usecase/luma-mcp-sambungan` | `/api/mcp-connections`, `/mcp`, `/oauth` | Menyambungkan Claude, ChatGPT, Gemini milik Owner |
| `usecase/api-integrasi` | `/api/api-keys`, header `X-Api-Key` | x-api-key untuk aplikasi luar |
| `usecase/notifikasi` | `/api/notifications` + worker `notifications` | Kabar di tombol lonceng |
| `usecase/bantuan-masukan` | `/api/feedbacks` | Laporan dan masukan ke tim Luma |
| `usecase/ai-connect` | `/api/ai-connector` | Sambungan ke Middleware AI dan akun AI |
| `usecase/pemasaran-akun-sosial-media` | `/api/marketing-social-accounts` + worker `social-token-refresh` | Akun IG/FB/TikTok |
| `usecase/pemasaran-brief-dan-aset` | `/api/marketing-briefs`, `/api/marketing-asset-folders`, `/api/marketing-assets` | Brief brand, Pustaka Aset |
| `usecase/pemasaran-kategori-konten` | `/api/marketing-content-categories` | Gaya caption |
| `usecase/pemasaran-konten-ai` | `/api/marketing-contents` + worker `marketing-content-generation` | Konten AI |
| `usecase/pemasaran-jadwal-dan-tayang` | `/api/marketing-schedules`, `/api/marketing-publications` + worker perencana & penerbit | Jadwal dan posting |
| `usecase/pemasaran-audiens` | `/api/marketing-audience` + worker `marketing-audience` | Umur, gender, daerah audiens dan hasil konten |

## Ketergantungan

| Layanan | Untuk | Konfigurasi |
|---|---|---|
| PostgreSQL `luma` | semua data | `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` |
| SMTP (Gmail) | mengirim kode Lupa Password | `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` |
| Middleware AI | AI Connect, konten AI (chat, gambar, video) | `MIDDLEWARE_BASE_URL`, `MIDDLEWARE_TIMEOUT_MS` |
| 9Router | model chat/gambar yang dipakai lewat middleware | `NINEROUTER_URL`, `NINEROUTER_KEY`, `NINEROUTER_MODEL` |
| luma-mcp | data dan pengetahuan untuk Chat AI (lewat middleware) dan Luma MCP | `LUMA_MCP_URL`, `LUMA_MCP_API_KEY`, `LUMA_CONTEXT_SECRET`, `LUMA_APP_ENV` |
| Midtrans | uji credential, membuat dan mengecek pembayaran | per usaha: Sandbox / Production |
| Meta (Instagram, Facebook), TikTok | login resmi, posting | `META_APP_ID`, `META_APP_SECRET`, `INSTAGRAM_APP_ID`, `INSTAGRAM_APP_SECRET`, `TIKTOK_CLIENT_KEY`, `TIKTOK_CLIENT_SECRET`, `OAUTH_REDIRECT_BASE_URL`, `PUBLIC_BASE_URL` |
| ffmpeg | menyambung klip video, gambar → video TikTok | terpasang di server |

```relasi
luma-backend-projek | memanggil | middleware-skill-mcp-9router-ai
luma-backend-projek | mengirim ke | Midtrans
luma-backend-projek | mengirim ke | Instagram
luma-backend-projek | mengirim ke | Facebook
luma-backend-projek | mengirim ke | TikTok
luma-backend-projek | berisi | luma-backend-projek/usecase/akun-register
luma-backend-projek | berisi | luma-backend-projek/usecase/cabang-kelola
luma-backend-projek | berisi | luma-backend-projek/usecase/dashboard
luma-backend-projek | berisi | luma-backend-projek/usecase/karyawan-kelola
luma-backend-projek | berisi | luma-backend-projek/usecase/produk-kelola
luma-backend-projek | berisi | luma-backend-projek/usecase/produk-salin-cabang
luma-backend-projek | berisi | luma-backend-projek/usecase/kategori-salin-cabang
luma-backend-projek | berisi | luma-backend-projek/usecase/promo-kelola
luma-backend-projek | berisi | luma-backend-projek/usecase/transaksi-kasir
luma-backend-projek | berisi | luma-backend-projek/usecase/toko-online
luma-backend-projek | berisi | luma-backend-projek/usecase/sales-order
luma-backend-projek | berisi | luma-backend-projek/usecase/supplier-kelola
luma-backend-projek | berisi | luma-backend-projek/usecase/delivery-order
luma-backend-projek | berisi | luma-backend-projek/usecase/cek-dokumen
luma-backend-projek | berisi | luma-backend-projek/usecase/produksi
luma-backend-projek | berisi | luma-backend-projek/usecase/purchase-order
luma-backend-projek | berisi | luma-backend-projek/usecase/hutang-piutang
luma-backend-projek | berisi | luma-backend-projek/usecase/promo-supplier
luma-backend-projek | berisi | luma-backend-projek/usecase/debit-note
luma-backend-projek | berisi | luma-backend-projek/usecase/credit-note
luma-backend-projek | berisi | luma-backend-projek/usecase/kesepakatan-supplier
luma-backend-projek | berisi | luma-backend-projek/usecase/return-pembelian
luma-backend-projek | berisi | luma-backend-projek/usecase/return-penjualan
luma-backend-projek | berisi | luma-backend-projek/usecase/notifikasi
luma-backend-projek | berisi | luma-backend-projek/usecase/pemasaran-konten-ai
luma-backend-projek | berisi | luma-backend-projek/usecase/pemasaran-audiens
luma-backend-projek | berisi | luma-backend-projek/usecase/inventori-stok-masuk
luma-backend-projek | berisi | luma-backend-projek/usecase/chat-ai
luma-backend-projek | berisi | luma-backend-projek/usecase/luma-mcp-sambungan
luma-backend-projek | berisi | luma-backend-projek/usecase/api-integrasi
luma-backend-projek | berisi | luma-backend-projek/usecase/bantuan-masukan
Luma | sama dengan | Luma CRM
```
