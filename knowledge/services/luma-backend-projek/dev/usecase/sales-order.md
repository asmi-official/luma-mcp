# Sales Order: pesanan partai dari masuk sampai dikirim — luma-backend-projek

## Ringkas

Menu **Sales Order** berisi pesanan partai dari toko online (`toko-online`) dan yang dibuat admin. Customer membayar penuh
setelah pesanannya diterima, lalu barangnya dikerjakan dan dikirim. SO terpisah dari **Order Customer**, yang hanya untuk menu QR.

## Untuk user

| Tab | Isi | Yang dilakukan |
|---|---|---|
| **Baru** | Pesanan toko online yang belum dijawab | **Terima Pesanan** atau **Tolak** dengan alasan |
| **Belum Dibayar** | Sudah diterima, menunggu pembayaran penuh | Menunggu, atau mengecek bukti transfer. Angka merah = bukti yang perlu dicek |
| **Dikerjakan** | Sudah lunas; yang harus siap duluan di atas | **Buat DO** untuk mengirim barangnya (`delivery-order`) |
| **History** | Semua barangnya sudah diterima, ditolak, atau dibatalkan | |

**Membayar (customer)**
- Setelah diterima, invoice PDF berisi link bayar dikirim ke WhatsApp customer. Link-nya bisa dibuka tanpa akun.
- Lewat **Midtrans** (QRIS, Virtual Account, atau E-Wallet yang aktif dan cukup batasnya): lunas dengan sendirinya. Nomor VA berlaku 24 jam.
- Lewat **Transfer Bank** ke rekening cabang: customer mengunggah foto atau PDF bukti di link yang sama, lalu statusnya **Menunggu Dicek**.
- Begitu lunas, invoice lunas dikirim ke WhatsApp customer.
- Invoice bisa diunduh customer dari link yang sama, dan penjual dari **Unduh Invoice** di detail pesanan. QR-nya untuk cek keaslian (`cek-dokumen`).

**Mengecek bukti transfer**
1. Buka pesanan berstatus **Menunggu Dicek** dan lihat buktinya.
2. Isi **Uang yang masuk di rekening** (terisi sebesar tagihannya). Cocokkan dengan rekening, bukan hanya dengan fotonya.
3. Pas: **Sudah Lunas**.
4. Kurang: **Tagih Sisanya**. Uangnya tercatat dan customer dikabari sisanya lewat WhatsApp, tetapi pesanan belum lunas dan DO belum bisa dibuat. Sisanya dibayar dengan transfer lagi, bukan Midtrans.
5. Lebih: **Sudah Lunas**. Kelebihannya bukan penjualan; kembalikan sendiri, lalu unggah buktinya di **Kelebihan transfer** dan tekan **Simpan, Sudah Dikembalikan**. Pengiriman tidak perlu menunggunya.
6. Uangnya tidak ada: **Bukti Tidak Sah** dengan alasan. Customer dikabari dan bisa mengirim bukti baru.

Tidak ada tombol untuk menandai lunas tanpa bukti.

**Membuat SO untuk customer**
1. **Buat SO**, lalu isi nama customer, nomor WhatsApp, cabang, produk, dan jumlahnya. Alamat, nomor PO, dan catatan boleh kosong.
2. **Kirim Invoice**. SO langsung masuk **Belum Dibayar**, dan customer tidak perlu punya akun.

**Hal lain**
- **Harus siap** = tanggal lunas ditambah lama pengerjaan produk yang paling lama. Kosong kalau ada produk tanpa lama pengerjaan.
- **Batalkan Pesanan** hanya untuk yang belum lunas. Kalau sebagian sudah ditransfer, bukti uang kembali wajib diunggah; bukti transfer yang menunggu dicek dijawab dulu. Yang sudah lunas dibatalkan dari **Riwayat Transaksi**; uangnya dikembalikan sendiri.
- Uang SO tercatat di **Riwayat Transaksi** dengan asal **Sales Order**. Totalnya belum termasuk pajak.
- Rekening diisi di **Cabang** (`cabang-kelola`), khusus cabang **Supply Chain** atau **Keduanya**.
- Invoice baru terkirim kalau WhatsApp usaha terhubung (`whatsapp-invoice`). Kalau belum, salin link bayarnya dari detail pesanan.
- Karyawan melihat menu ini setelah Owner menyalakannya di **Role Pengguna**, dan hanya SO cabang yang boleh ia kelola.
- SO boleh dipesan dan dibayar walau stoknya belum ada. Stok baru diperiksa dan berkurang saat **Buat DO** (`delivery-order`).
- SO yang lunas tidak menahan stok, jadi Kasir tetap bisa menjualnya. Tanda **Stok Kurang** muncul di daftar SO kalau stoknya tidak cukup untuk semua SO lunas yang belum dikirim. Detailnya menulis kurang berapa, berapa yang sedang diproduksi, dan tombol **Buat Produksi** (`produksi`).
- Produk **Nonaktif** tidak bisa dipilih di **Buat SO** dan tidak tampil di toko online. SO yang sudah masuk sebelumnya tetap bisa diproduksi dan dikirim.
- SO yang dibayar lewat Midtrans Sandbox adalah tes: DO-nya tidak mengurangi stok dan ongkirnya tidak masuk **Pengeluaran**.
- Belum ada: DP dan tempo. Barang hanya dikirim kalau uangnya sudah pas.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, detail | `GET /api/sales-orders`, `GET /api/sales-orders/{id}` | `sales-orders/service.ts` |
| **Buat SO** | `POST /api/sales-orders` | `sales-orders/create.ts` |
| **Terima Pesanan** | `POST /api/sales-orders/{id}/confirm` | `sales-orders/service.ts` |
| **Tolak** | `POST /api/sales-orders/{id}/reject` | `sales-orders/service.ts` |
| **Sudah Lunas**, **Tagih Sisanya** | `POST /api/sales-orders/{id}/transfer/accept` | `sales-orders/transfer.ts` |
| **Bukti Tidak Sah** | `POST /api/sales-orders/{id}/transfer/reject` | `sales-orders/transfer.ts` |
| **Simpan, Sudah Dikembalikan** | `POST /api/sales-orders/{id}/transfer/refund` | `sales-orders/refund.ts` |
| **Batalkan Pesanan** | `POST /api/sales-orders/{id}/cancel` | `sales-orders/service.ts` |
| **Buat DO** dan bukti terima | `/api/sales-orders/{id}/deliveries` | `delivery-order` |
| **Kirim Ulang** invoice | `POST /api/sales-orders/{id}/invoice` | `sales-orders/service.ts` |
| **Unduh Invoice** | `GET /api/sales-orders/{id}/invoice` | `sales-orders/service.ts` |
| Tagihan customer, tanpa login | `GET /api/sales-invoices/{id}` | `sales-orders/public-invoice.ts` |
| Bayar lewat Midtrans, tanpa login | `POST /api/sales-invoices/{id}/pay` | `sales-orders/public-invoice.ts` |
| Kirim bukti transfer, tanpa login | `POST /api/sales-invoices/{id}/transfer-proof` | `sales-orders/public-invoice.ts` |

`/api/sales-orders` butuh menu `Sales Order`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `status` | Tidak | `waiting`, `confirmed`, `checking`, `paid`, `sent`, `rejected`, `cancelled`, atau `history` |
| `company_id`, `search` | Tidak | cabang; nomor SO, nama pembeli, atau nomor PO |
| `reason` | Ya, untuk `reject`, `cancel`, dan `transfer/reject` | maks. 200 karakter |
| `customer_name`, `customer_phone`, `company_id`, `items` | Ya, untuk Buat SO | jumlah minimal sesuai **Minimal order** produknya |
| `amount` | Tidak, untuk `transfer/accept` | uang yang masuk, rupiah bulat; bawaannya sisa tagihan |
| `proof` | Ya, untuk bukti transfer, uang kembali, dan membatalkan SO yang sudah ditransfer sebagian | JPG, PNG, WEBP, atau PDF; maks. 5 MB |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | SO tidak ada, atau milik usaha atau cabang lain | `Pesanan tidak ditemukan` | 404 |
| 2 | Langkahnya sudah lewat | `Pesanan ini sudah lunas`, `Pesanan ini sudah dikirim`, `Pesanan ini sudah ditolak`, `Pesanan ini sudah dibatalkan`, atau `Pesanan ini sudah diterima dan menunggu pembayaran` | 409 |
| 3 | Menjawab bukti transfer tanpa bukti yang menunggu | `Tidak ada bukti transfer yang perlu dicek` | 409 |
| 4 | Buat SO untuk cabang Layanan & Penjualan | `Cabang ini belum menerima Sales Order. Ubah Jenis Usaha-nya di menu Cabang.` | 409 |
| 5 | Jumlah di bawah minimal order | `Jumlahnya kurang dari minimal order: {produk} minimal {jumlah} {satuan}` | 409 |
| 6 | Link tagihan salah | `Tagihan tidak ditemukan` | 404 |
| 7 | Membayar padahal bukti sebelumnya belum dijawab | `Bukti transfer Anda masih dicek penjual` | 409 |
| 8 | Membayar pesanan yang tidak menunggu pembayaran | `Pesanan ini tidak menunggu pembayaran. Muat ulang halamannya.` | 409 |
| 9 | File bukti salah | `Bukti transfer harus berupa JPG, PNG, WEBP, atau PDF` | 400 |
| 10 | Cabang tanpa rekening | `Penjual ini tidak menerima transfer bank. Pilih cara bayar lain.` | 409 |
| 11 | Lebih dari 5 percobaan bayar per menit | `Terlalu sering mencoba. Coba lagi dalam {n} detik.` | 429 |
| 12 | Kirim Ulang saat WhatsApp usaha belum terhubung | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 13 | Uang yang masuk kosong atau bukan rupiah bulat | `Uang yang masuk wajib diisi dalam rupiah` | 400 |
| 14 | Membayar lewat Midtrans padahal sudah transfer sebagian | `Pesanan ini sudah dibayar sebagian dengan transfer. Kirim sisanya dengan transfer juga.` | 409 |
| 15 | Membatalkan selagi ada bukti yang belum dijawab | `Ada bukti transfer yang belum dicek. Cek dulu uangnya, lalu batalkan` | 409 |
| 16 | Mengembalikan kelebihan yang tidak ada, atau dua kali | `Tidak ada kelebihan transfer yang perlu dikembalikan`, `Kelebihan transfernya sudah dikembalikan` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `waiting` | Menunggu | `confirmed` atau `rejected` |
| `confirmed` | Belum Dibayar, **Kurang Rp...** kalau baru ditransfer sebagian, atau Menunggu Dicek kalau bukti transfernya belum dijawab | `paid` atau `cancelled` |
| `paid` | Lunas, Dikerjakan | `sent` sendiri setelah semua barangnya ada di DO yang selesai (yang dikembalikan lewat Return tidak dihitung), atau `cancelled` setelah semuanya dikembalikan lewat Return (`return-penjualan`). Di antaranya tampil **Menunggu Uang Kembali** |
| `sent` | Sudah Dikirim | — (barang rusak lewat Return) |
| `rejected` | Ditolak | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **Pesanan lunas tidak bisa dipenuhi**: buka detailnya, tekan **Tidak Bisa Dipenuhi, Kembalikan Uang** (butuh menu `Return`), lalu isi jumlahnya. Aturannya di `return-penjualan`.
- **Customer tidak menerima invoice**: hubungkan WhatsApp usaha, lalu **Kirim Ulang**, atau salin link bayarnya.
- **QRIS atau e-wallet tidak muncul di tagihan**: totalnya di atas batas metode itu (QRIS Rp10 juta). Pakai Virtual Account atau transfer.
- **Transfer Bank tidak muncul di tagihan**: rekening cabangnya belum diisi di menu **Cabang**.
- **Customer mengganti cara bayar**: pembayaran Midtrans sebelumnya ditutup. Kalau ternyata sudah dibayar, pesanannya tetap lunas.
- **Notifikasi Pembayaran ganda**: customer membayar SO yang sudah lunas. Kembalikan uangnya lewat **Riwayat Transaksi**.
- **Tidak ada tombol Sudah Dikirim**: SO selesai lewat DO, setelah foto surat jalan yang ditandatangani diunggah.
- **Pesanan berstatus Kurang Rp...**: tunggu customer mentransfer sisanya, atau batalkan dan kembalikan uangnya.
- **Telanjur menolak**: buat SO baru untuk customer itu, atau minta ia memesan lagi.

```relasi
Transaksi | berisi | Sales Order
Sales Order | diatur di | Role Pengguna
Sales Order | lalu | Riwayat Transaksi
Sales Order | membutuhkan | Harga partai
Pesanan ini sudah lunas | muncul saat | Sales Order sudah dibayar
```
