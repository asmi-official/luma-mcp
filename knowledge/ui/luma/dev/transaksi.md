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

- Tab **Baru**, **Belum Dibayar**, **Dikerjakan**, **DO & POD**, dan **History**. Angka merah adalah yang perlu dikerjakan; di Belum Dibayar hanya bukti transfer yang perlu dicek, di DO & POD hanya foto dari customer yang perlu dicek.
- Kolom: No. Sales Order, Pembeli, Produk, Cabang, Dipesan, Harus siap, Total, Status (**Menunggu**, **Belum Dibayar**, **Menunggu Dicek**, **Menunggu Disetujui**, **Customer Minta Diubah**, **Menunggu DP**, **Kurang Rp...**, **Lunas, Dikerjakan**, **DP Dibayar, Dikerjakan**, **Dikerjakan**, **Dikirim Sebagian**, **Dalam Pengiriman**, **Menunggu Return**, **Barang Diterima**, **Selesai**, **Ditolak**, **Dibatalkan**). Tanda tambahan: **Sisa Rp...**, **Telat Rp...**, **DO Ditahan**, **Cek POD**, **Lunas**, **Tidak Tertagih**. Di bawahnya jumlah yang sudah dikirim, misalnya "Dikirim 300 dari 500 pcs". Tanda **Stok Kurang** = stok tidak cukup untuk semua pesanan lunas.
- Detail: **Jadwal bayar** untuk DP dan Tempo, bukti transfer kalau perlu dicek, **Invoice dan link bayar**, yang menjadi **Dokumen resmi** setelah lunas (siapa yang sudah memegang, **Unduh Invoice**, **Kirim Ulang**, **Salin**), produk, total, data pembeli, dan **Chat WhatsApp Pembeli**.
- **Cek transfer**: foto bukti, tagihan, dan **Uang yang masuk di rekening**. Tombolnya **Sudah Lunas** (untuk DP: **DP Sesuai**), atau **Tagih Sisanya** kalau kurang. Kalau lebih, muncul kartu **Kelebihan transfer** untuk mengunggah bukti pengembaliannya, dan tanda **Lebih Rp...** sampai diunggah.
- **Tolak**, **Bukti Tidak Sah**, dan **Batalkan Pesanan** meminta alasan, yang dibaca customer.
- **Buat SO**: Nama Customer, Nomor WhatsApp, cabang, produk dan jumlah (minimal sesuai **Minimal order**; karton dan satuan lepas diisi sendiri-sendiri, dengan saran **Jadikan karton** kalau lebih murah), **Promo yang cocok** kalau ada, **Disimpan untuk customer ini** kalau ada jatah bonus dari PO atau **Saldo customer** dari credit note (juga di **Terima Pesanan**; saldonya lewat `GET /api/credit-notes/balances`), **Cara Bayar**, Alamat Kirim, nomor PO, catatan. Tombolnya **Kirim Invoice**.
- **Cara Bayar**: **Lunas**, **DP** (persen atau nominal, **Sisanya dibayar**, **Kalau customer batal**), atau **Tempo** (**Jatuh tempo** dalam hari). Kalau barang dikirim sebelum lunas, tampil batas hutang customer dan sisanya.
- **Link Toko**: alamat toko online usaha ini dengan tombol **Salin**. Kalau belum ada cabang Supply Chain atau Keduanya, isinya cara membuka toko.

| Tombol | API |
|---|---|
| Tab pesanan | `GET /api/sales-orders` |
| Tab **DO & POD** | `GET /api/delivery-orders` |
| **Kirim Invoice** (Buat SO) | `POST /api/sales-orders` |
| **Terima Pesanan** | `POST /api/sales-orders/{id}/confirm` |
| **Ubah Cara Bayar**, lalu **Simpan dan Kirim Invoice** | `PUT /api/sales-orders/{id}/payment-terms` |
| **Izinkan Kirim** (hanya Owner, wajib alasan) | `POST /api/sales-orders/{id}/allow-shipping` |
| **Tolak** | `POST /api/sales-orders/{id}/reject` |
| **Sudah Lunas** / **Tagih Sisanya** | `POST /api/sales-orders/{id}/transfer/accept` |
| **Bukti Tidak Sah** | `POST /api/sales-orders/{id}/transfer/reject` |
| **Simpan, Sudah Dikembalikan** | `POST /api/sales-orders/{id}/transfer/refund` |
| **Batalkan Pesanan** | `POST /api/sales-orders/{id}/cancel` |
| **Buat dan Unduh PDF** (Buat DO) | `POST /api/sales-orders/{id}/deliveries` |
| **Unduh Surat Jalan** | `GET /api/sales-orders/{id}/deliveries/{deliveryId}/note` |
| **Barang Sampai, Unggah POD**, atau **Unggah POD dari Customer** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt` |
| **Batalkan DO** (wajib alasan) | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/cancel` |
| **Kirim Ulang ke WhatsApp**, atau **Kirim Ulang ke Customer** di DO yang selesai | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/note/send` |
| **DO Selesai** (foto dari customer) | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt/accept` |
| **Foto tidak jelas, minta foto baru** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt/reject` |
| **Tandai Sudah Kembali** (dokumen asli) | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/original` |
| **Unduh Invoice** | `GET /api/sales-orders/{id}/invoice` |
| **Kirim Ulang** | `POST /api/sales-orders/{id}/invoice` |

Bagian **Pengiriman** di detail SO yang lunas menunjukkan jumlah terkirim per produk, stoknya (**Siap Kirim** atau **Kurang** berapa), dan tombol **Buat Produksi**, lalu ringkasan setiap DO dengan tombol **Buka di DO & POD**.

Tab **DO & POD** berisi semua DO, dibagi **Menunggu POD**, **Sudah POD**, dan **Dibatalkan**, dengan pencarian "Cari nomor DO, nomor SO, atau customer...". Kolom: No. DO, Customer, Barang, Dibawa, Dikirim, POD (bukti terima), Status (**Dalam Pengiriman**, **Cek POD**, **Selesai**, **Diterima Kurang**, **Dibatalkan**; tanda **Sudah N Hari** mulai 3 hari dan **Pengganti Return**).
Membuka DO menampilkan siapa yang menerbitkan, menyelesaikan, atau membatalkannya, **Unduh Surat Jalan**, **Barang Sampai, Unggah POD**, **Batalkan DO**, dan **Buka Sales Order**. **Cek Penerimaan** menanyakan **Semua barang diterima?**, dan **Batalkan DO** menanyakan **Barangnya kembali ke gudang?** Form **Buat DO**
(hanya dari detail SO; setelah terbit, DO-nya terbuka di DO & POD): jumlah per produk, **Alamat Kirim**, **Nama Penerima**, dan **Dikirim oleh** (**Tim Sendiri**: **Nama Pengirim**; **Jasa Angkut**: Grab,
Lalamove, atau Lainnya, **Nama Driver**, **HP Driver**, **Plat Nomor**, **Ongkir ditanggung**, **Ongkir**, semuanya wajib).

Bagian **Return** menampilkan return pesanan itu, dan **Tidak Bisa Dipenuhi, Kembalikan Uang** membuat return untuk barang lunas yang belum dikirim (`return-penjualan`).
Kalau semuanya dikembalikan, statusnya **Menunggu Uang Kembali** sampai bukti transfernya disimpan.

Detail aturan: `luma-backend-projek/usecase/sales-order` dan `luma-backend-projek/usecase/delivery-order`.

## Surat jalan untuk customer (`/surat-jalan/{id}`)

Dibuka dari link di WhatsApp, tanpa login, untuk DO lewat jasa angkut dan semua DO yang sudah diterima. Menampilkan status, produk yang dikirim, driver, dan langkah
tanda tangan. Tombol **Unggah Foto Surat Jalan** lalu **Kirim Foto** (`POST /api/delivery-notes/{id}/receipt`). Setelah itu "Foto sedang
dicek"; foto yang ditolak tampil sebagai "Foto belum sesuai" dengan alasannya, dan customer bisa mengunggah lagi.

**Unduh Surat Jalan** (`GET /api/delivery-notes/{id}/pdf`) ada selama DO-nya tidak dibatalkan, dan link-nya tetap bisa dibuka setelah selesai.

## Cek keaslian dokumen (`/cek/{jenis}/{kode}`)

Terbuka dari QR di invoice, surat jalan, dan return resmi, tanpa login. Judulnya status dokumen: "Invoice ini tercatat lunas", "Invoice ini belum dibayar",
"Surat jalan ini tercatat diterima", atau "... sudah dibatalkan" dengan "Jangan dipakai lagi". Di bawahnya pihak-pihaknya, barang dan jumlahnya
(invoice juga harga dan total), serta waktu terbit, dibayar, diterima, atau dibatalkan. Memanggil `GET /api/document-checks/{jenis}/{kode}`.
Aturannya: `luma-backend-projek/usecase/cek-dokumen`.

## Tagihan Sales Order untuk customer (`/tagihan/{id}`)

Dibuka dari link di invoice, tanpa login. Menampilkan status, **Pilih cara bayar**, dan **Rincian pesanan**.

- DP dan Tempo: **Jadwal bayar**, lalu **Saya Setuju, Bayar DP** atau **Saya Setuju**, atau **Minta Diubah**. Sesudah itu tampil **DP diterima**, lalu **Sisa Rp...** dengan jatuh temponya.
- **Virtual Account**, QRIS, atau E-Wallet: tombol **Bayar Rp...** membuat pembayarannya; halaman berubah sendiri setelah lunas. **Ganti cara bayar** untuk memilih ulang.
- **Transfer Bank**: nomor rekening dan jumlah dengan tombol **Salin**, unggah foto atau PDF, lalu **Kirim Bukti**. Setelah itu "Bukti sedang dicek".
- Transfer yang kurang tampil sebagai "Kurang Rp..." beserta tagihan, yang sudah diterima, dan sisanya.
- Bukti yang ditolak tampil sebagai "Bukti transfer belum sesuai" dengan alasannya, dan customer bisa mengirim lagi.

| Tombol | API |
|---|---|
| Halaman | `GET /api/sales-invoices/{id}` |
| **Saya Setuju** | `POST /api/sales-invoices/{id}/approve` |
| **Minta Diubah**, lalu **Kirim Permintaan** | `POST /api/sales-invoices/{id}/change-request` |
| **Bayar** | `POST /api/sales-invoices/{id}/pay` |
| **Kirim Bukti** | `POST /api/sales-invoices/{id}/transfer-proof` |
| **Unduh Invoice** | `GET /api/sales-invoices/{id}/pdf` |

## Toko online untuk pembeli (`/toko/{id}`)

Dibuka dari link supplier atau QR code cabang, bukan dari sidebar. Pencarian, saringan cabang dan kategori, pilihan **Eceran** / **Partai** (cabang
Keduanya), dan kartu produk berisi harga partai (per karton dan per satuan), **Min.** order, lama pengerjaan, cabangnya, dan label promo kalau sedang promo (tombol **Promo** menyaringnya). **Keranjang** menampilkan promo yang terpasang
atau berapa lagi yang perlu ditambah. Menu bawah: **Beranda**, **Keranjang**, **Pesanan**,
**Akun**.

| Tombol | API |
|---|---|
| Buka toko | `GET /api/shops/{id}` |
| (otomatis saat isi keranjang berubah) | `POST /api/shops/{id}/promos` |
| **Daftar dan Lanjut Pesan** | `POST /api/users/register` |
| **Kirim Pesanan** | `POST /api/buyer-orders` |
| **Pesanan** | `GET /api/buyer-orders` |

Detail aturan: `luma-backend-projek/usecase/toko-online`.

## Return (`/return`)

Di cabang **Layanan & Penjualan** halaman langsung membuka **Pembelian (PO)**. Pilihan **Penjualan (SO)** tidak bisa ditekan, dengan keterangan "Penjualan (SO) hanya untuk jenis usaha Supply Chain atau Keduanya."

"Barang rusak atau tidak bisa dikirim, disetujui kedua pihak." Pilihan **Penjualan (SO)** dan **Pembelian (PO)**. Penjualan: pencarian "Cari nomor
return, DO, SO, atau customer..."; saring status dan cabang. Kolom: No. Return, Customer dan nomor DO atau SO, Barang, Penyelesaian, Tanggal dan cabang,
Status (**Menunggu Persetujuan**, **Customer Minta Diubah**, **Resmi, Belum Diganti**, **Pengganti Dikirim**, **Resmi, Belum Dibayar**, **Selesai**,
**Dibatalkan**).

**Buat Return**: **Kenapa dikembalikan?** **Barang Rusak** (pilih DO, lalu **Jumlah yang rusak**, **Foto barang rusak**, **Alasan**, **Penyelesaian**, dan
**Uang yang dikembalikan** yang boleh kosong) atau **Tidak Bisa Dipenuhi** (pilih Sales Order, lalu **Jumlah yang tidak bisa dikirim** dengan **Isi Semua**,
dan **Alasan**; uangnya dihitung otomatis).

Detailnya: kotak **Belum resmi** selama menunggu persetujuan, lalu **Dokumen resmi** yang menampilkan siapa yang sudah memegang PDF-nya.

| Tombol | API |
|---|---|
| Daftar | `GET /api/return-orders` |
| **Buat Return** (pilih DO atau SO) | `GET /api/return-orders/deliveries`, `GET /api/return-orders/orders` |
| **Kirim ke Customer** | `POST /api/return-orders` |
| Detail | `GET /api/return-orders/{id}` |
| **Ubah Jumlah** | `PUT /api/return-orders/{id}` |
| **Customer setuju lewat chat? Catat di sini**, lalu **Jadikan Resmi** | `POST /api/return-orders/{id}/approval` |
| **Kirim ke WhatsApp** / **Kirim Ulang** | `POST /api/return-orders/{id}/send` |
| **Unduh PDF Usulan** / **Unduh PDF Resmi** | `GET /api/return-orders/{id}/pdf` |
| **Buat DO Pengganti** | `POST /api/return-orders/{id}/replacement` |
| **Simpan, Return Selesai** | `POST /api/return-orders/{id}/refund` |
| **Batalkan Return** (wajib alasan) | `POST /api/return-orders/{id}/cancel` |

**Pembelian (PO)**: barang rusak yang dikembalikan ke supplier, dengan tombol yang sama di `/api/purchase-returns` dan **Kirim ke Supplier**. Status
**Menunggu Persetujuan**, **Supplier Minta Diubah**, **Resmi, Menunggu Pengganti**, **Datang Sebagian**, **Resmi, Menunggu Uang**, **Selesai**, **Dibatalkan**.
**Terima Pengganti** memanggil `POST /api/purchase-returns/{id}/replacement`.

Detail aturan: `luma-backend-projek/usecase/return-penjualan` dan `luma-backend-projek/usecase/return-pembelian`.

## Persetujuan return (`/persetujuan/{id}`)

Dibuka customer atau supplier dari link di WhatsApp, tanpa login. "Setuju dengan return ini?" dengan barang, foto, dan uangnya. Isi **Nama Anda**
(customer juga **Rekening untuk uang kembali**), lalu **Saya Setuju**, atau **Minta Diubah** dan isi **Maunya bagaimana?**. Setelah itu judulnya "Return ini
sudah resmi", "Return ini selesai" (dengan bukti transfer), atau "Return ini dibatalkan". PDF-nya bisa diunduh kapan saja.

| Tombol | API |
|---|---|
| Halaman | `GET /api/return-documents/{id}` |
| **Saya Setuju** | `POST /api/return-documents/{id}/approve` |
| **Kirim Permintaan** | `POST /api/return-documents/{id}/change-request` |
| **Unduh PDF** | `GET /api/return-documents/{id}/pdf` |

## Riwayat Transaksi (`/riwayat-transaksi`)

"Lihat semua transaksi penjualan dari kasir di setiap cabang, lengkap dengan item dan metode pembayarannya." Ringkasan **Total
Penjualan**, **Transaksi Tercatat**, **Rata-rata Transaksi**. Pencarian "Cari nomor transaksi, produk, atau kasir..."; saring
periode (Hari Ini, 7 Hari Terakhir, Bulan Ini, Bulan Lalu, 90 Hari Terakhir, Semua periode), status, metode, dan cabang.

**Total Penjualan** dan rata-ratanya sudah dikurangi uang yang dikembalikan lewat **Return** ("setelah return Rp420rb"), kecuali saat
daftarnya dicari atau disaring menurut metode.

Tanda **Tes**: dibayar lewat Midtrans Sandbox, tidak dihitung di ringkasan.

**Detail Transaksi**: item pesanan, total, dan **Bukti Pembayaran Midtrans** (ID transaksi, dibayar lewat, waktu lunas). Tombol
**Cek Pembayaran** untuk yang masih Menunggu dan **Cetak Struk**. **Batalkan Transaksi** untuk yang Lunas,
dengan alasan dan jawaban **Masih bisa dijual** atau **Tidak bisa dijual lagi**. Transaksi Sales Order memakai **Kembalikan Uang lewat Return** (kecuali pembayaran ganda), dan menampilkan **Uang dikembalikan** serta **Nilai sekarang**. Pesanan dari menu QR juga menampilkan nama dan nomor WhatsApp pelanggan, **No. Pesanan**, **Lihat Invoice**,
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
Return — tombol Kirim ke Customer | memanggil | POST /api/return-orders
Return — tombol Ubah Jumlah | memanggil | PUT /api/return-orders/{id}
Persetujuan return — tombol Saya Setuju | memanggil | POST /api/return-documents/{id}/approve
Persetujuan return — tombol Minta Diubah | memanggil | POST /api/return-documents/{id}/change-request
Return — tombol Buat DO Pengganti | memanggil | POST /api/return-orders/{id}/replacement
Return — tombol Simpan, Return Selesai | memanggil | POST /api/return-orders/{id}/refund
Sales Order — tombol Buat DO | memanggil | POST /api/sales-orders/{id}/deliveries
Sales Order — tab DO & POD | memanggil | GET /api/delivery-orders
Sales Order — tombol Barang Sampai, Unggah POD | memanggil | POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt
Cek keaslian dokumen | memanggil | GET /api/document-checks/{kind}/{code}
Tagihan Sales Order — tombol Kirim Bukti | memanggil | POST /api/sales-invoices/{id}/transfer-proof
Toko online — tombol Kirim Pesanan | memanggil | POST /api/buyer-orders
Riwayat Transaksi | memanggil | GET /api/transactions
Kasir — tombol Tutup Kasir | memanggil | POST /api/cashier-shifts/{id}/close
Riwayat Transaksi — tombol Batalkan Transaksi | memanggil | POST /api/transactions/{id}/refund
Riwayat Transaksi — tombol Cek Pembayaran | memanggil | POST /api/transactions/{id}/check-payment
```
