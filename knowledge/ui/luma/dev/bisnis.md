# Bisnis: Dashboard, Produk, Inventory, Pengeluaran — Luma CRM

## Dashboard (`/dashboard`)

Halaman awal setelah login. Ringkasannya masih tampilan tetap (belum mengambil data dari server).

## Produk (`/product`)

"Kelola produk yang tersedia di bisnis Anda." Daftar dengan pencarian "Cari nama produk atau SKU....", filter, ringkasan
aktif/nonaktif, menu aksi per baris (detail, ubah, hapus), dan analitik penjualan produk (tampilan).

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
| Hapus | `DELETE /api/products/{id}` |

Detail aturan: `luma-backend-projek/usecase/produk-kelola`.

## Inventory (`/inventory`)

"Catat dan pantau penyesuaian stok produk di setiap cabang." Kartu **Total Dokumen**, **Draft**, **Selesai**,
**Produk Disesuaikan**; pencarian "Cari produk, SKU, cabang, atau alasan...".

**Cara mencatat penyesuaian**
1. Buka panel penyesuaian, pilih **Cabang** dan produk.
2. Pilih **Jenis** (Tambah Stok / Kurangi Stok), isi jumlah, **Alasan** (Stock Opname, Restock, Barang Rusak, Barang
   Kedaluwarsa, Barang Hilang, Lainnya), **Catatan**.
3. Lihat **Stok Saat Ini** dan **Stok Setelah Penyesuaian** (perkiraan), simpan sebagai draft, atau
   **Selesaikan penyesuaian stok?** untuk memfinalkan.
4. Catatan: penyesuaian tidak mengubah stok di menu Produk.

| Tombol | API |
|---|---|
| Daftar | `GET /api/inventories` |
| Simpan / selesaikan | `POST /api/inventories`, `PUT /api/inventories/{id}` |
| Detail (**Lihat Detail**) | `GET /api/inventories/{id}` |
| Hapus | `DELETE /api/inventories/{id}` |

Detail aturan: `luma-backend-projek/usecase/inventori-penyesuaian`.

## Pengeluaran (`/pengeluaran`)

"Catat belanja barang dan biaya operasional perusahaan di setiap cabang." Filter periode (Bulan Ini, Bulan Lalu, 90 Hari
Terakhir, Semua periode), status (Draft, Selesai, Void), pencarian "Cari nomor pengeluaran, supplier, atau catatan...".

**Cara mencatat pengeluaran**
1. **Catat Pengeluaran**: Tanggal Belanja, Cabang, Supplier, catatan.
2. Tambah baris barang (nama barang, jumlah, satuan, harga). Total dihitung otomatis.
3. Unggah **Invoice** (foto struk/PDF) bila ada. Simpan.
4. Hanya pengeluaran **Draft** yang bisa diubah (**Edit Pengeluaran**).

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
Inventory | memanggil | GET /api/inventories
Pengeluaran | memanggil | POST /api/purchases
Pengeluaran | memanggil | PUT /api/purchases/{id}
Produk | membuka | /product/create
Dashboard | berarti | Ringkasan statis
```
