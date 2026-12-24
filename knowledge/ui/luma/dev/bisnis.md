# Bisnis: Dashboard, Produk, Inventory, Pengeluaran — Luma CRM

## Dashboard (`/dashboard`)

Halaman awal setelah login. Angka dan grafiknya masih **data contoh**, belum diambil dari usaha Anda. Untuk angka asli, buka
**Riwayat Transaksi**, **Pengeluaran**, atau tanya **Chat AI**.

## Produk (`/product`)

"Kelola produk yang tersedia di bisnis Anda." Daftar dengan pencarian "Cari nama produk atau SKU....", filter, ringkasan
aktif/nonaktif, menu aksi **Ubah Produk**, **Lihat Detail**, **Analitik Penjualan**, **Hapus Produk**. Produk milik satu cabang:
pilih cabangnya di sidebar dulu.

**Cara menambah produk**
1. Klik **Tambah Produk** → `/product/create`.
2. **Informasi Dasar**: Nama Produk, kategori (dari menu **Kategori**), Satuan, Deskripsi Produk. SKU dibuat otomatis.
3. **Harga & Stok**: Harga Beli (Modal), Harga Jual, Stok Awal.
4. **Foto Produk** (opsional) dan **Status Produk** (Aktif/Nonaktif). Simpan.

| Tombol | API |
|---|---|
| Daftar / cari | `GET /api/products` |
| **Tambah Produk** (simpan) | `POST /api/products` (multipart, foto `photo`) |
| Ubah (simpan) | `PUT /api/products/{id}` |
| Detail | `GET /api/products/{id}` |
| Analitik Penjualan | `GET /api/products/{id}/sales-analytics` |
| Hapus | `DELETE /api/products/{id}` |

**Analitik Penjualan** satu produk, 30 hari terakhir: jumlah terjual, pendapatan sebelum PPN, perubahan dibanding 30 hari
sebelumnya, rata-rata terjual per hari (Senin sampai Minggu), dan peringkat di kategorinya. Hanya transaksi Lunas.

Detail aturan: `luma-backend-projek/usecase/produk-kelola`.

## Inventory (`/inventory`)

"Catat belanjaan dan produk yang memakainya di setiap cabang." Pencarian "Cari nama barang...". Status **Baru**, **Dipakai**,
**Habis**.

**Cara mencatat belanja**
1. Klik **Tambah Stok Masuk**, pilih **Cabang**.
2. Isi **Nama Barang**, **Satuan**, **Jumlah**.
3. Pilih produk yang memakainya dan **Takaran** per satu produk; **Tambah Produk** untuk produk lain. Simpan.
4. Belanja barang yang sama lagi: menu aksi **Belanja Lagi**. Stok yang masuk duluan dipakai duluan.
5. **Lihat Detail** menampilkan semua produk pemakai, jumlah masuk, dan urutan pakai.

| Tombol | API |
|---|---|
| Daftar | `GET /api/inventories/batches` |
| **Tambah Stok Masuk** / **Belanja Lagi** (simpan) | `POST /api/inventories/batches` |
| **Ubah** (simpan) | `PUT /api/inventories/batches/{id}` |
| **Lihat Detail** | `GET /api/inventories/batches/{id}` |
| **Hapus** | `DELETE /api/inventories/batches/{id}` |

Detail aturan: `luma-backend-projek/usecase/inventori-stok-masuk`.

## Pengeluaran (`/pengeluaran`)

"Catat belanja barang dan biaya operasional perusahaan di setiap cabang." Filter periode (Bulan Ini, Bulan Lalu, 90 Hari
Terakhir, Semua periode), status (Draft, Selesai, Void), pencarian "Cari nomor pengeluaran, supplier, atau catatan...".

**Cara mencatat pengeluaran**
1. **Catat Pengeluaran**: Tanggal Belanja, Cabang, Supplier, catatan.
2. Tambah baris barang (nama barang, jumlah, satuan, harga). Total dihitung otomatis.
3. Unggah **Invoice** (foto struk/PDF) bila ada. Simpan.
4. Hanya pengeluaran **Draft** yang bisa diubah (**Edit Pengeluaran**).
5. **Export** mengunduh daftar sesuai filter.

| Tombol | API |
|---|---|
| Daftar | `GET /api/purchases` |
| Simpan baru / ubah | `POST /api/purchases`, `PUT /api/purchases/{id}` (multipart, file `attachment`) |
| Detail (**Lihat Detail**) | `GET /api/purchases/{id}` |

Detail aturan: `luma-backend-projek/usecase/pengeluaran-pembelian`.

```relasi
Produk — tombol Tambah Produk | memanggil | POST /api/products
Produk | memanggil | PUT /api/products/{id}
Produk | memanggil | DELETE /api/products/{id}
Inventory — tombol Tambah Stok Masuk | memanggil | POST /api/inventories/batches
Pengeluaran | memanggil | POST /api/purchases
Pengeluaran | memanggil | PUT /api/purchases/{id}
Produk | membuka | /product/create
Dashboard | berarti | Ringkasan data contoh
```
