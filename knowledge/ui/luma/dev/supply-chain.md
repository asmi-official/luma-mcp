# Supply Chain: Produksi, Purchase Order, dan Supplier — Luma CRM

Grup **Supply Chain** di sidebar berisi **Sales Order**, **Produksi**, **Purchase Order**, **Return**, dan **Supplier**. Tampil untuk cabang berjenis usaha
**Supply Chain** atau **Keduanya**; saat **Semua Cabang** dipilih, cukup satu cabang yang berjenis itu. Jenis usaha diatur di menu **Cabang**.
Halaman **Sales Order** dan **Return** dijelaskan di area transaksi.md.

## Produksi (`/produksi`)

"Olah bahan jadi produk siap kirim." Pencarian "Cari nomor, produk, atau nama..."; saring status. Kolom: No. Produksi, Produk, Rencana, Hasil Jadi,
Dikerjakan Oleh, Status (**Dikerjakan**, **Selesai**, **Dibatalkan**).

**Buat Produksi**: **Produk**, **Jumlah yang dibuat**, **Dikerjakan oleh**, dan **Bahan yang dipakai** yang dihitung sendiri, lalu **Mulai Produksi**.
Kalau bahannya kurang, tombolnya menjadi **Buat PO untuk yang kurang**, yang membuka form PO dengan barang dan jumlahnya sudah terisi.

| Tombol | API |
|---|---|
| Daftar | `GET /api/productions` |
| (otomatis menghitung bahan) | `GET /api/productions/materials` |
| **Mulai Produksi** | `POST /api/productions` |
| Detail (klik nomor produksi) | `GET /api/productions/{id}` |
| **Produksi Selesai**, lalu **Simpan, Selesai** | `POST /api/productions/{id}/finish` |
| **Batalkan Produksi** (wajib alasan) | `POST /api/productions/{id}/cancel` |

Detail aturan: `luma-backend-projek/usecase/produksi`.

## Purchase Order (`/purchase-order`)

"Pesan bahan ke supplier sampai barangnya masuk stok." Tab **Berjalan** dan **History**; pencarian "Cari nomor PO, supplier, atau barang..."; saring
status dan cabang. Kolom: No. PO, Supplier, Barang, Total, Dibutuhkan, Status Barang (**Menunggu Supplier**, **Supplier Minta Diubah**, **Resmi, Menunggu Barang**, **Datang Sebagian**, **Barang Lengkap**,
**Selesai**, **Dibatalkan**), Pembayaran (**Belum Dibayar**, **Dibayar, Menunggu Dicek**, **Uang Belum Diterima**, **Lunas**).

**Terima Barang**: **Jumlah datang** tiap barang, **Ada yang ditolak?** (jumlah, alasan, dan foto), pilihan **Dikembalikan** / **Bonus gratis** kalau datang
lebih, **Foto surat jalan supplier**, dan **Diterima oleh**. PO yang sudah lengkap tidak punya tombol ini lagi.

**Buat PO**: **Supplier**, **Dikirim ke**, **Tanggal Dibutuhkan**, **Barang** (pilih yang pernah dibeli, atau **Bahan Baru**), jumlah, harga, dan
**Catatan** (boleh kosong), lalu **Terbitkan dan Kirim WA**.

| Tombol | API |
|---|---|
| Daftar | `GET /api/purchase-orders` |
| **Terbitkan dan Kirim WA** | `POST /api/purchase-orders` |
| Detail (klik nomor PO) | `GET /api/purchase-orders/{id}` |
| **Unduh PDF** | `GET /api/purchase-orders/{id}/note` |
| **Kirim Ulang** | `POST /api/purchase-orders/{id}/note/send` |
| Ikon salin link PO untuk supplier | tanpa API |
| **Terima Barang** | `POST /api/purchase-orders/{id}/receipts` |
| **Bayar**, lalu **Simpan Pembayaran** | `POST /api/purchase-orders/{id}/payment` |
| **Unduh Dokumen** bukti pembayaran | `GET /api/purchase-orders/{id}/payments/{paymentId}/document` |
| **Kirim Ulang** bukti, atau **Tindak Lanjuti** lalu **Kirim Bukti Lagi** | `POST /api/purchase-orders/{id}/payments/{paymentId}/send` |
| **Tindak Lanjuti** lalu **Batalkan Pembayaran** (wajib alasan) | `POST /api/purchase-orders/{id}/payments/{paymentId}/cancel` |
| **Sisanya Tidak Dikirim** (wajib alasan) | `POST /api/purchase-orders/{id}/close` |
| **Batalkan PO** (wajib alasan) | `POST /api/purchase-orders/{id}/cancel` |
| **Buat Return** | `POST /api/purchase-returns` |

Kartu **Dokumen resmi** di detail PO menunjukkan pembeli dan supplier sudah memegang dokumennya atau belum.

**Halaman supplier** (`/pesanan-supplier/{id}`, tanpa login, dari link WhatsApp): isi PO, lalu **Saya Setuju** atau **Minta Diubah**. Sesudah
disetujui, supplier mengunduh dokumen resminya di halaman yang sama.

**Halaman bukti bayar** (`/bukti-bayar/{id}`, tanpa login, dari link WhatsApp): nominal, rekening tujuan, bukti transfer, dan peringatan batas 3 hari, lalu
**Uang Sudah Diterima** atau **Belum Diterima**.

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
Produksi | membuka | /produksi
Produksi | memanggil | GET /api/productions
Produksi — tombol Mulai Produksi | memanggil | POST /api/productions
Produksi — tombol Simpan, Selesai | memanggil | POST /api/productions/{id}/finish
Purchase Order | membuka | /purchase-order
Purchase Order | memanggil | GET /api/purchase-orders
Purchase Order — tombol Terbitkan dan Kirim WA | memanggil | POST /api/purchase-orders
Halaman supplier — tombol Saya Setuju | memanggil | POST /api/supplier-orders/{id}/approve
Purchase Order — tombol Terima Barang | memanggil | POST /api/purchase-orders/{id}/receipts
Purchase Order — tombol Bayar | memanggil | POST /api/purchase-orders/{id}/payment
Halaman bukti bayar — tombol Uang Sudah Diterima | memanggil | POST /api/supplier-payments/{id}/received
Supplier — tombol Tambah Supplier | memanggil | POST /api/suppliers
```
