# Transaksi: Kasir, Order Customer, Sales Order, Return, dan Riwayat Transaksi — Luma CRM

## Kasir (`/kasir`)

"Katalog produk untuk transaksi hari ini". Pilih cabang di sidebar dulu, karena produk dan stoknya per cabang.

**Buka Kasir** dulu dan isi **Modal di Laci**; **Tutup Kasir** (kanan atas) saat ganti shift atau di akhir hari.

**Cara menjual**
1. Cari produk ("Cari Produk...") atau saring kategori, lalu ketuk produknya. Harga promo dipakai otomatis. Yang bertanda **Stok habis** atau
   **Bahan baku habis** tidak bisa dipilih: tekan **Isi Stok**, atau beri tahu yang mengurus stok kalau tombolnya tidak ada.
2. Atur jumlah di **Pesanan Baru**. Terlihat Subtotal, **Hemat dari promo**, **Pajak** bila diatur, dan Total. Owner mengubah pajaknya
   lewat **Atur**. Di HP buka lewat
   **Lihat Pesanan**.
3. Pilih **Metode Pembayaran**: **Tunai** atau **QRIS** (yang nonaktif tidak bisa dipilih). Untuk Tunai isi
   **Uang Diterima** atau tekan nominalnya, lalu **Kembalian** terlihat; kosong = uang pas.
4. QRIS: pelanggan memindai QR di layar **Bayar via QRIS**. Layar berubah sendiri saat uangnya masuk.
   Selama Midtrans Sandbox dipakai, Kasir menampilkan **Mode tes** dan judulnya **Bayar via QRIS (Tes)**: tekan **Salin**, **Buka
   Simulator**, tempel di QR Code Image Url, lalu Scan QR.
5. **Pembayaran Berhasil**: ketik nomor di **Kirim struk PDF ke WhatsApp pembeli** lalu **Kirim**, atau **Cetak Struk**. Detail transaksi Kasir
   yang Lunas punya isian yang sama.

| Tombol | API |
|---|---|
| Bayar | `POST /api/transactions` |
| (otomatis menunggu QRIS) | `POST /api/transactions/{id}/check-payment` |
| **Buka Kasir** | `POST /api/cashier-shifts` |
| **Tutup Kasir** | `POST /api/cashier-shifts/{id}/close` |
| **Atur** pajak | `PUT /api/cabangs/{id}` |
| Batalkan QRIS | `POST /api/transactions/{id}/cancel-payment` |

## Order Customer (`/order-customer`)

"Pesanan dari menu QR yang sudah dibayar. Tekan Sudah Dikirim setelah pesanannya sampai ke pelanggan." Pencarian "Cari nomor,
nama, atau produk..." dan pilihan cabang.

- Tab **Belum Dikirim** (dengan jumlahnya): satu kartu per pesanan, yang lunas paling dulu di atas, diperbarui tiap 10 detik. Berisi No.
  Pesanan, nama, lama menunggu (merah mulai 15 menit), semua item, total, metode, tombol WhatsApp, dan **Sudah Dikirim**.
- Tab **History**: **Dipesan**, **Dikirim**, total, dan status **Sudah Dikirim** atau **Refund**, terbaru di atas. Tombol panah
  mengembalikan pesanan ke **Belum Dikirim**.
- Menekan kartunya membuka **Detail Transaksi**, sama seperti di Riwayat Transaksi.

| Tombol | API |
|---|---|
| Kedua tab | `GET /api/transactions/customer-orders` |
| **Sudah Dikirim**, tombol panah | `POST /api/transactions/{id}/delivery` |

Detail aturan: `luma-backend-projek/usecase/order-customer`.

## Sales Order (`/sales-order`)

"Pesanan partai, dari masuk sampai dikirim." Pencarian "Cari nomor, pembeli, atau nomor PO..." dan pilihan cabang.

- Tab **Baru**, **Belum Dibayar**, **Dikerjakan**, dan **History**. Angka merah adalah yang perlu dikerjakan; di Belum Dibayar hanya bukti transfer yang perlu dicek.
- Kolom: No. Sales Order, Pembeli, Produk, Cabang, Dipesan, Harus siap, Total, Status (**Menunggu**, **Belum Dibayar**, **Menunggu Dicek**, **Kurang Rp...**, **Lunas, Dikerjakan**, **Sudah Dikirim**, **Ditolak**, **Dibatalkan**). Tanda **Stok Kurang** = stok tidak cukup untuk semua pesanan lunas.
- Detail: bukti transfer kalau perlu dicek, **Invoice dan link bayar**, yang menjadi **Dokumen resmi** setelah lunas (siapa yang sudah memegang, **Unduh Invoice**, **Kirim Ulang**, **Salin**), produk, total, data pembeli, dan **Chat WhatsApp Pembeli**.
- **Cek transfer**: foto bukti, tagihan, dan **Uang yang masuk di rekening**. Tombolnya **Sudah Lunas**, atau **Tagih Sisanya** kalau kurang. Kalau lebih, muncul kartu **Kelebihan transfer** untuk mengunggah bukti pengembaliannya, dan tanda **Lebih Rp...** sampai diunggah.
- **Tolak**, **Bukti Tidak Sah**, dan **Batalkan Pesanan** meminta alasan, yang dibaca customer.
- **Buat SO**: Nama Customer, Nomor WhatsApp, cabang, produk dan jumlah (minimal sesuai **Minimal order**), Alamat Kirim, nomor PO, catatan. Tombolnya **Kirim Invoice**.
- **Link Toko**: alamat toko online usaha ini dengan tombol **Salin**. Kalau belum ada cabang Supply Chain atau Keduanya, isinya cara membuka toko.

| Tombol | API |
|---|---|
| Keempat tab | `GET /api/sales-orders` |
| **Kirim Invoice** (Buat SO) | `POST /api/sales-orders` |
| **Terima Pesanan** | `POST /api/sales-orders/{id}/confirm` |
| **Tolak** | `POST /api/sales-orders/{id}/reject` |
| **Sudah Lunas** / **Tagih Sisanya** | `POST /api/sales-orders/{id}/transfer/accept` |
| **Bukti Tidak Sah** | `POST /api/sales-orders/{id}/transfer/reject` |
| **Simpan, Sudah Dikembalikan** | `POST /api/sales-orders/{id}/transfer/refund` |
| **Batalkan Pesanan** | `POST /api/sales-orders/{id}/cancel` |
| **Buat dan Unduh PDF** (Buat DO) | `POST /api/sales-orders/{id}/deliveries` |
| **Unduh Surat Jalan** | `GET /api/sales-orders/{id}/deliveries/{deliveryId}/note` |
| **Unggah Foto Tanda Tangan** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt` |
| **Batalkan DO** (wajib alasan) | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/cancel` |
| **Kirim Ulang ke WhatsApp**, atau **Kirim Ulang ke Customer** di DO yang selesai | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/note/send` |
| **DO Selesai** (foto dari customer) | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt/accept` |
| **Tidak Sesuai** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt/reject` |
| **Tandai Sudah Kembali** (dokumen asli) | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/original` |
| **Unduh Invoice** | `GET /api/sales-orders/{id}/invoice` |
| **Kirim Ulang** | `POST /api/sales-orders/{id}/invoice` |

Bagian **Pengiriman** di detail SO yang lunas menunjukkan jumlah terkirim per produk, stoknya (**Siap Kirim** atau **Kurang** berapa), dan tombol **Buat Produksi**, lalu kartu setiap DO (**Dalam Pengiriman**,
**Menunggu Dicek**, **Selesai**, **Diterima Kurang**, **Dibatalkan**) beserta siapa yang menerbitkan, menyelesaikan, atau membatalkannya. **Cek Penerimaan** menanyakan **Semua barang diterima?**, dan **Batalkan DO** menanyakan **Barangnya kembali ke gudang?** Form **Buat DO**:
jumlah per produk, **Alamat Kirim**, **Nama Penerima**, dan **Dikirim oleh** (**Tim Sendiri**: **Nama Pengirim**; **Jasa Angkut**: Grab,
Lalamove, atau Lainnya, **Nama Driver**, **HP Driver**, **Plat Nomor**, **Ongkir ditanggung**, **Ongkir**, semuanya wajib).

Detail aturan: `luma-backend-projek/usecase/sales-order` dan `luma-backend-projek/usecase/delivery-order`.

## Surat jalan untuk customer (`/surat-jalan/{id}`)

Dibuka dari link di WhatsApp, tanpa login, untuk DO lewat jasa angkut dan semua DO yang sudah diterima. Menampilkan status, produk yang dikirim, driver, dan langkah
tanda tangan. Tombol **Unggah Foto Surat Jalan** lalu **Kirim Foto** (`POST /api/delivery-notes/{id}/receipt`). Setelah itu "Foto sedang
dicek"; foto yang ditolak tampil sebagai "Foto belum sesuai" dengan alasannya, dan customer bisa mengunggah lagi.

**Unduh Surat Jalan** (`GET /api/delivery-notes/{id}/pdf`) ada selama DO-nya tidak dibatalkan, dan link-nya tetap bisa dibuka setelah selesai.

## Cek keaslian dokumen (`/cek/{jenis}/{kode}`)

Terbuka dari QR di invoice dan surat jalan, tanpa login. Judulnya status dokumen: "Invoice ini tercatat lunas", "Invoice ini belum dibayar",
"Surat jalan ini tercatat diterima", atau "... sudah dibatalkan" dengan "Jangan dipakai lagi". Di bawahnya pihak-pihaknya, barang dan jumlahnya
(invoice juga harga dan total), serta waktu terbit, dibayar, diterima, atau dibatalkan. Memanggil `GET /api/document-checks/{jenis}/{kode}`.
Aturannya: `luma-backend-projek/usecase/cek-dokumen`.

## Tagihan Sales Order untuk customer (`/tagihan/{id}`)

Dibuka dari link di invoice, tanpa login. Menampilkan status, **Pilih cara bayar**, dan **Rincian pesanan**.

- **Virtual Account**, QRIS, atau E-Wallet: tombol **Bayar Rp...** membuat pembayarannya; halaman berubah sendiri setelah lunas. **Ganti cara bayar** untuk memilih ulang.
- **Transfer Bank**: nomor rekening dan jumlah dengan tombol **Salin**, unggah foto atau PDF, lalu **Kirim Bukti**. Setelah itu "Bukti sedang dicek".
- Transfer yang kurang tampil sebagai "Kurang Rp..." beserta tagihan, yang sudah diterima, dan sisanya. Sisanya hanya lewat transfer: **Kirim Bukti Transfer Sisa**.
- Bukti yang ditolak tampil sebagai "Bukti transfer belum sesuai" dengan alasannya, dan customer bisa mengirim lagi.

| Tombol | API |
|---|---|
| Halaman | `GET /api/sales-invoices/{id}` |
| **Bayar** | `POST /api/sales-invoices/{id}/pay` |
| **Kirim Bukti** | `POST /api/sales-invoices/{id}/transfer-proof` |
| **Unduh Invoice** | `GET /api/sales-invoices/{id}/pdf` |

## Toko online untuk pembeli (`/toko/{id}`)

Dibuka dari link supplier atau QR code cabang, bukan dari sidebar. Pencarian, saringan cabang dan kategori, pilihan **Eceran** / **Partai** (cabang
Keduanya), dan kartu produk berisi harga partai, **Min.** order, lama pengerjaan, dan cabangnya. Menu bawah: **Beranda**, **Keranjang**, **Pesanan**,
**Akun**.

| Tombol | API |
|---|---|
| Buka toko | `GET /api/shops/{id}` |
| **Daftar dan Lanjut Pesan** | `POST /api/users/register` |
| **Kirim Pesanan** | `POST /api/buyer-orders` |
| **Pesanan** | `GET /api/buyer-orders` |

Detail aturan: `luma-backend-projek/usecase/toko-online`.

## Return (`/return`)

"Barang rusak yang diganti atau uangnya dikembalikan." Pilihan **Penjualan (SO)** dan **Pembelian (PO)**. Penjualan: pencarian "Cari nomor return, DO, SO, atau customer..."; saring status (**Belum Selesai**, **Selesai**, **Dibatalkan**)
dan cabang. Kolom: No. Return, Customer dan nomor DO, Barang rusak, Penyelesaian, Tanggal dan cabang, Status (**Belum Diganti**,
**Pengganti Dikirim**, **Belum Dibayar**, **Selesai**, **Dibatalkan**).

**Buat Return**: pilih DO, lalu **Jumlah yang rusak**, **Foto barang rusak**, **Alasan**, **Disetujui customer (nama)**, dan
**Penyelesaian** (**Barang Pengganti** atau **Uang Kembali**). Semuanya wajib.

| Tombol | API |
|---|---|
| Daftar | `GET /api/return-orders` |
| **Buat Return** (pilih DO) | `GET /api/return-orders/deliveries` |
| **Terbitkan Return** | `POST /api/return-orders` |
| Detail | `GET /api/return-orders/{id}` |
| **Buat DO Pengganti** | `POST /api/return-orders/{id}/replacement` |
| **Simpan, Return Selesai** | `POST /api/return-orders/{id}/refund` |
| **Batalkan Return** (wajib alasan) | `POST /api/return-orders/{id}/cancel` |

**Pembelian (PO)**: barang rusak yang dikembalikan ke supplier. Status **Menunggu Pengganti**, **Menunggu Uang**, **Selesai**, **Dibatalkan**.

| Tombol | API |
|---|---|
| Daftar | `GET /api/purchase-returns` |
| **Buat Return** (pilih PO) | `GET /api/purchase-returns/orders` |
| **Terbitkan Return** | `POST /api/purchase-returns` |
| **Terima Pengganti** | `POST /api/purchase-returns/{id}/replacement` |
| **Simpan, Return Selesai** | `POST /api/purchase-returns/{id}/refund` |
| **Batalkan Return** (wajib alasan) | `POST /api/purchase-returns/{id}/cancel` |

Detail aturan: `luma-backend-projek/usecase/return-penjualan` dan `luma-backend-projek/usecase/return-pembelian`.

## Riwayat Transaksi (`/riwayat-transaksi`)

"Lihat semua transaksi penjualan dari kasir di setiap cabang, lengkap dengan item dan metode pembayarannya." Ringkasan **Total
Penjualan**, **Transaksi Tercatat**, **Rata-rata Transaksi**. Pencarian "Cari nomor transaksi, produk, atau kasir..."; saring
periode (Hari Ini, 7 Hari Terakhir, Bulan Ini, Bulan Lalu, 90 Hari Terakhir, Semua periode), status, metode, dan cabang.

**Total Penjualan** dan rata-ratanya sudah dikurangi uang yang dikembalikan lewat **Return** ("setelah return Rp420rb"), kecuali saat
daftarnya dicari atau disaring menurut metode.

Tanda **Tes**: dibayar lewat Midtrans Sandbox, tidak dihitung di ringkasan.

**Detail Transaksi**: item pesanan, total, dan **Bukti Pembayaran Midtrans** (ID transaksi, dibayar lewat, waktu lunas). Tombol
**Cek Pembayaran** untuk yang masih Menunggu dan **Cetak Struk**. **Batalkan Transaksi** untuk yang Lunas,
dengan alasan dan jawaban **Masih bisa dijual** atau **Tidak bisa dijual lagi**. Pesanan dari menu QR juga menampilkan nama dan nomor WhatsApp pelanggan, **No. Pesanan**, **Lihat Invoice**,
dan apakah struk PDF-nya sudah **terkirim otomatis** atau gagal. **Kirim ke WA** (membuka WhatsApp dengan pesan siap kirim) hanya muncul kalau gagal.

Tab **Tutup Kasir** (`/riwayat-transaksi/tutup-kasir`): laporan setiap kasir dengan Modal awal, Penjualan tunai, Uang
dikembalikan, Seharusnya, Hasil hitung, dan selisihnya (**Pas**, **Kurang**, **Lebih**, **Masih buka**).

| Tombol | API |
|---|---|
| Daftar | `GET /api/transactions` |
| Detail | `GET /api/transactions/{id}` |
| **Cek Pembayaran** | `POST /api/transactions/{id}/check-payment` |
| **Batalkan Transaksi** | `POST /api/transactions/{id}/refund` |
| Tab **Tutup Kasir** | `GET /api/cashier-shifts` |

Detail aturan: `luma-backend-projek/usecase/transaksi-kasir` dan `luma-backend-projek/usecase/tutup-kasir`.

```relasi
Kasir | memanggil | POST /api/transactions
Order Customer | memanggil | GET /api/transactions/customer-orders
Order Customer — tombol Sudah Dikirim | memanggil | POST /api/transactions/{id}/delivery
Sales Order | memanggil | GET /api/sales-orders
Sales Order — tombol Terima Pesanan | memanggil | POST /api/sales-orders/{id}/confirm
Sales Order — tombol Tolak | memanggil | POST /api/sales-orders/{id}/reject
Sales Order — tombol Buat SO | memanggil | POST /api/sales-orders
Sales Order — tombol Sudah Lunas | memanggil | POST /api/sales-orders/{id}/transfer/accept
Return — tombol Terbitkan Return | memanggil | POST /api/return-orders
Return — tombol Buat DO Pengganti | memanggil | POST /api/return-orders/{id}/replacement
Return — tombol Simpan, Return Selesai | memanggil | POST /api/return-orders/{id}/refund
Sales Order — tombol Buat DO | memanggil | POST /api/sales-orders/{id}/deliveries
Sales Order — tombol Unggah Foto Tanda Tangan | memanggil | POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt
Cek keaslian dokumen | memanggil | GET /api/document-checks/{kind}/{code}
Tagihan Sales Order — tombol Kirim Bukti | memanggil | POST /api/sales-invoices/{id}/transfer-proof
Toko online — tombol Kirim Pesanan | memanggil | POST /api/buyer-orders
Riwayat Transaksi | memanggil | GET /api/transactions
Kasir — tombol Tutup Kasir | memanggil | POST /api/cashier-shifts/{id}/close
Riwayat Transaksi — tombol Batalkan Transaksi | memanggil | POST /api/transactions/{id}/refund
Riwayat Transaksi — tombol Cek Pembayaran | memanggil | POST /api/transactions/{id}/check-payment
```
