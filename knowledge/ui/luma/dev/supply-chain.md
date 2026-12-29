# Supply Chain: Purchase Order dan Supplier — Luma CRM

Grup **Supply Chain** di sidebar berisi **Sales Order**, **Purchase Order**, **Return**, dan **Supplier**. Tampil untuk cabang berjenis usaha
**Supply Chain** atau **Keduanya**; saat **Semua Cabang** dipilih, cukup satu cabang yang berjenis itu. Jenis usaha diatur di menu **Cabang**.
Halaman **Sales Order** dan **Return** dijelaskan di area transaksi.md.

## Purchase Order (`/purchase-order`)

"Pesan bahan ke supplier sampai barangnya masuk stok." Tab **Berjalan** dan **History**; pencarian "Cari nomor PO, supplier, atau barang..."; saring
status dan cabang. Kolom: No. PO, Supplier, Barang, Total, Dibutuhkan, Status Barang (**Dipesan**, **Datang Sebagian**, **Barang Lengkap**,
**Selesai**, **Dibatalkan**), Pembayaran (**Belum Dibayar**, **Lunas**).

**Buat PO**: **Supplier**, **Dikirim ke**, **Tanggal Dibutuhkan**, **Barang** (pilih yang pernah dibeli, atau **Bahan Baru**), jumlah, harga, dan
**Catatan** (boleh kosong), lalu **Terbitkan dan Kirim WA**.

| Tombol | API |
|---|---|
| Daftar | `GET /api/purchase-orders` |
| **Terbitkan dan Kirim WA** | `POST /api/purchase-orders` |
| Detail (klik nomor PO) | `GET /api/purchase-orders/{id}` |
| **Unduh PDF** | `GET /api/purchase-orders/{id}/note` |
| **Kirim Ulang** | `POST /api/purchase-orders/{id}/note/send` |
| **Terima Barang** | `POST /api/purchase-orders/{id}/receipts` |
| **Bayar** | `POST /api/purchase-orders/{id}/payment` |
| **Sisanya Tidak Dikirim** (wajib alasan) | `POST /api/purchase-orders/{id}/close` |
| **Batalkan PO** (wajib alasan) | `POST /api/purchase-orders/{id}/cancel` |
| **Buat Return** | `POST /api/purchase-returns` |

Detail aturan: `luma-backend-projek/usecase/purchase-order`.

## Supplier (`/data-master/supplier`)

"Simpan kontak dan rekening tempat kamu membeli bahan." Milik satu cabang. Kolom **Nama Supplier**, **Penanggung Jawab** (nama, nomor WhatsApp, email),
**Rekening**, **Alamat**, **Status** (**Aktif** / **Nonaktif**); pencarian "Cari supplier..." dan saringan **Semua Status**. Klik nama supplier untuk mengubahnya.

**Cara menambah**: klik **Tambah Supplier**, isi **Nama Supplier**, **Nama Penanggung Jawab**, **Nomor WhatsApp**, **Email (opsional)**, **Alamat**, lalu **Rekening Bank**
(**Nama Bank**, **Nomor Rekening**, **Atas Nama**), klik **Simpan**. Semua wajib kecuali email. **Supplier Aktif** dimatikan kalau
supplier sudah tidak dipakai; datanya tetap tersimpan.

| Tombol | API |
|---|---|
| Daftar dan pencarian | `GET /api/suppliers` |
| **Tambah Supplier** | `POST /api/suppliers` |
| **Ubah**, **Nonaktifkan**, **Aktifkan** | `PUT /api/suppliers/{id}` |
| **Hapus** | `DELETE /api/suppliers/{id}` |
| **Chat WhatsApp** | membuka WhatsApp, tanpa API |

Detail: `luma-backend-projek/usecase/supplier-kelola`.

```relasi
Purchase Order | membuka | /purchase-order
Purchase Order | memanggil | GET /api/purchase-orders
Purchase Order — tombol Terbitkan dan Kirim WA | memanggil | POST /api/purchase-orders
Purchase Order — tombol Terima Barang | memanggil | POST /api/purchase-orders/{id}/receipts
Purchase Order — tombol Bayar | memanggil | POST /api/purchase-orders/{id}/payment
Supplier — tombol Tambah Supplier | memanggil | POST /api/suppliers
```
