# API integrasi: menghubungkan aplikasi luar ke data usaha — luma-backend-projek

## Ringkas

Owner membuat **x-api-key** supaya aplikasi di luar Luma (aplikasi khusus milik usahanya, atau aplikasi mitra) bisa membaca dan
mengubah data usahanya lewat API yang sama dengan web. Setiap key punya izin sendiri per data, bisa dibatasi per cabang, bisa
diberi masa berlaku, dan bisa dicabut kapan saja. Berbeda dengan **Luma MCP**, yang menyambungkan AI dan hanya membaca.

## Untuk user

Halaman **Profil** (ikon profil di kanan atas) → bagian **API Integrasi**, khusus **Owner**.

1. Klik **Buat x-api-key**, isi **Nama Aplikasi**.
2. Pilih **Jenis Key**: **Uji coba** (membuka salinan sebagian usaha) atau **Data asli** (membuka data usaha yang sebenarnya).
3. Di **Data yang Dibuka**, pilih **Tidak**, **Baca**, atau **Baca & ubah** untuk tiap data. Buka seperlunya saja.
4. Pilih cabang (semua atau tertentu, hanya untuk Data asli) dan masa berlaku (30 hari, 90 hari, 1 tahun, atau selamanya), lalu **Buat Key**.
5. Salin key-nya. Key hanya tampil **sekali**.
6. Beri developer key itu dan tautan **Dokumentasi** (`/dokumentasi-api`, bisa dibuka tanpa login).

- Belum punya developer? Klik **Konsultasi via WhatsApp** di bagian **Butuh Aplikasi Khusus?**, tim Luma bisa membuatkan aplikasinya.
- Buat satu key untuk satu aplikasi. Key bocor atau tidak dipakai: klik **Cabut** → **Ya, Cabut**, langsung berlaku.
- Key hilang tidak bisa ditampilkan lagi: cabut, lalu buat yang baru.
- Izin key tidak bisa diubah: buat key baru dengan izin yang benar, lalu cabut yang lama.
- Simpan key di server aplikasi, jangan di halaman web atau aplikasi HP yang bisa dibuka orang lain.

## Key uji coba (sandbox)

Supaya developer bisa mencoba dengan kasus bisnis yang sebenarnya tanpa mengubah data asli. Berikan key uji coba dulu, lalu key
**Data asli** kalau aplikasinya sudah siap.

- Isinya **salinan sebagian usaha Owner**, paling banyak 3 cabang (Pusat, lalu yang produknya terbanyak), 20 produk, dan 5 karyawan.
  Satu salinan dipakai semua key uji coba milik Owner yang sama; Owner lain punya sendiri.
- 20 produk itu mewakili tiap kategori, lalu bergiliran dari yang sedang promo, stoknya menipis, memakai bahan inventory, dan paling laku.
  Kategori, promo, dan bahan ikut hanya kalau dipakai produk itu. Usaha dengan 20 produk atau kurang disalin semua produknya.
- Yang diganti data contoh: harga modal (60% dari harga jual), nama, email, dan nomor HP karyawan, transaksi, dan pengeluaran.
- Yang tidak pernah disalin: kunci Midtrans (Sandbox maupun Production), akun sosial media, x-api-key, catatan stok, pemasaran, dan chat.
- Usaha yang belum punya produk mendapat usaha karangan (Kopi Contoh). Setelah produknya ada, klik **Salin Ulang Data**.
- Bebas ditambah, diubah, dan dihapus. Data asli tidak ikut berubah, dan salinannya tidak tampil di aplikasi Luma.
- Salinan tidak mengikuti perubahan usaha asli dengan sendirinya. **Salin Ulang Data** → **Ya, Salin Ulang** mengambil data terbaru:
  perubahan lewat key uji coba hilang dan ID datanya berubah, tetapi key tetap berlaku.
- Pembayaran QRIS, VA, dan e-wallet hanya simulasi: pending, lalu lunas saat statusnya dicek. Tidak ada uang yang berpindah. Simulasi ini tidak memakai Midtrans
  Sandbox, jadi penjualannya tetap memotong stok dan masuk Dashboard usaha contoh.
- Konten AI dan posting sosial media tidak jalan dengan key uji coba.

## Data yang bisa dibuka

| Data | Izin | Alamat |
|---|---|---|
| Produk | baca, ubah | `/api/products` |
| Kategori & Satuan | baca, ubah (satuan hanya dibaca) | `/api/flex-params` |
| Promo | baca, ubah | `/api/promos` |
| Transaksi | baca, ubah | `/api/transactions` |
| Inventory | baca, ubah | `/api/inventories` |
| Pengeluaran | baca, ubah | `/api/purchases` |
| Pemasaran | baca, ubah (akun sosial media hanya dibaca) | `/api/marketing-*` |
| Metode Pembayaran | baca | `/api/payment-methods` |
| Cabang & Dashboard | baca | `/api/cabangs`, `/api/dashboard` |
| Karyawan | baca | `/api/karyawan` |

Tidak bisa dibuka dengan key: login dan profil, role, pembuatan key, Luma MCP, kunci Midtrans, AI Connect, Chat AI, company, upload
dokumen lepas, notifikasi, dan Bantuan & Feedback.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar key dan data yang bisa dipilih | `GET /api/api-keys` | `api-keys/service.ts` `getApiKeysService` |
| Buat key (`name`, `modules`, `branch_ids`, `expires_in_days`, `test`) | `POST /api/api-keys` | `createApiKeyService` |
| Cabut key | `DELETE /api/api-keys/{id}` | `deleteApiKeyService` |
| Salin ulang data uji coba | `POST /api/api-keys/sandbox/reset` | `sandbox/service.ts` `resetSandboxService` |
| Aplikasi luar memanggil API | header `X-Api-Key`, tanpa `Authorization` | `middlewares/authenticate.ts` → `authenticateApiKey` |

## Alur

1. Aplikasi mengirim `X-Api-Key: luma_api_...` (data asli) atau `luma_test_...` (uji coba) ke alamat API yang sama dengan web.
2. Backend mencari key itu setiap kali dan memastikan pemiliknya masih Owner.
3. Batas permintaan dihitung: **120 per menit per key**.
4. Izin data (baca atau ubah) dan cabang diperiksa, lalu permintaan berjalan seperti biasa dengan aturan yang sama.
5. Perubahan tercatat atas nama `API: <nama key>`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Bukan Owner | `Hanya Owner yang dapat mengatur API integrasi` | 403 | `api-keys/service.ts` |
| 2 | Nama key | `Validasi gagal` + `Nama key wajib diisi` / `Nama key maksimal 60 karakter` | 400 | `mcp-connections/service.ts` |
| 3 | Tidak ada data dipilih | `Validasi gagal` + `Pilih minimal satu data yang boleh dibuka` | 400 | `api-keys/service.ts` |
| 4 | Data atau izin salah | `Validasi gagal` + `Data "<data>" tidak dikenal` / `Izin <data> harus read atau write` / `<data> hanya bisa dibaca lewat API` | 400 | idem |
| 5 | Cabang | `Validasi gagal` + `Pilih minimal satu cabang` / `Cabang tidak ditemukan` | 400 | idem |
| 6 | Masa berlaku | `Validasi gagal` + `Masa berlaku harus 1 sampai 3650 hari` | 400 | idem |
| 7 | Jenis key | `Validasi gagal` + `test harus true atau false` / `Key uji coba selalu membuka semua cabang contoh` | 400 | idem |
| 8 | Key tidak ada | `Key tidak ditemukan` | 404 | idem |
| 9 | Key salah, kedaluwarsa, atau dicabut | `x-api-key tidak berlaku` + `Key salah, sudah kedaluwarsa, atau sudah dicabut` | 401 | idem |
| 10 | Alamat di luar daftar | `Alamat ini tidak dibuka untuk API integrasi` | 403 | idem |
| 11 | Data tidak diizinkan | `Key ini tidak punya izin membuka <data>` | 403 | idem |
| 12 | Mengubah dengan izin baca | `Key ini hanya boleh membaca <data>` | 403 | idem |
| 13 | Terlalu sering | `Maksimal 120 permintaan per menit. Coba lagi dalam <n> detik.` (header `Retry-After`) | 429 | idem |

## Respons

`Berhasil mengambil key API`, `Key API berhasil dibuat` (201, `key` utuh hanya di sini), `Key API berhasil dicabut`,
`Data uji coba berhasil disalin ulang`.

## Data yang dicek

`mcp_connections` dengan `type = 'api'` (`name`, `key_prefix`, `access`, `last_used_at`, `expires_at`), satu tabel dengan Luma MCP.
`access.test = true` menandai key uji coba. Key disimpan sebagai hash. Key Luma MCP tidak bisa dipakai di sini, dan sebaliknya.

```relasi
API integrasi | membuka | /profil
API integrasi | membuka | /dokumentasi-api
API integrasi — tombol Buat x-api-key | memanggil | POST /api/api-keys
API integrasi — tombol Cabut | memanggil | DELETE /api/api-keys/{id}
API integrasi — tombol Salin Ulang Data | memanggil | POST /api/api-keys/sandbox/reset
Key uji coba | sama dengan | Sandbox API integrasi
API integrasi | berisi | Key uji coba
Hanya Owner yang dapat mengatur API integrasi | ditolak bila | Aturan: hanya Owner yang membuat key API integrasi
API integrasi | dibedakan dengan | Luma MCP
```
