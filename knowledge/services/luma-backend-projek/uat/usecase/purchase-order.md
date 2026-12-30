# Purchase Order: pesan bahan ke supplier sampai masuk stok — luma-backend-projek

## Ringkas

**Purchase Order** (PO) adalah pesanan bahan sebuah cabang ke satu supplier (`supplier-kelola`). PDF-nya dikirim ke WhatsApp supplier saat
terbit, barang yang datang langsung menambah stok **Inventory**, dan pembayarannya tercatat sendiri di **Pengeluaran**.
Supplier menyetujui PO dari link di WhatsApp, lalu kedua pihak memegang dokumen **RESMI** yang sama (`cek-dokumen`).
PO boleh tidak dipakai: belanja tanpa PO tetap bisa dicatat di **Inventory** dan **Pengeluaran**, dan form-nya memberi tahu kalau barangnya mirip isi PO. PO tidak terhubung dengan Sales Order; hanya bonus dan potongannya yang bisa dibagikan ke SO mana pun.

## Untuk user

Menu **Purchase Order** ada di grup **Supply Chain**, untuk semua jenis usaha, termasuk **Layanan & Penjualan**.

**Membuat PO**
1. Pastikan supplier-nya sudah ada di menu **Supplier** dan alamat cabang sudah diisi di menu **Cabang**.
2. Tekan **Buat PO**, pilih **Supplier** dan **Tanggal Dibutuhkan**.
3. Pilih **Barang** dari bahan yang pernah dibeli, atau tekan **Bahan Baru** lalu isi nama, satuan, dan produk yang memakainya (cukup sekali).
   - Dibeli per karton: tekan **Satuan Besar** di barangnya (juga ada di **Bahan Baru**), pilih namanya dan isi **Isinya**, contoh 1 karton = 48 pcs.
   - PO berikutnya sudah terisi. **Dibeli per** bisa diganti karton atau pcs, dan **Isi per karton** bisa diganti kalau supplier lain berbeda.
   - **Jumlah** dan **Harga** lalu diisi per karton. **Yang akan datang** menunjukkan jumlahnya dalam pcs, karena stok dan harga modal tetap per pcs.
   - Kalau supplier sudah menyetujui harganya (`kesepakatan-supplier`), **Harga** terisi sendiri. Harga yang diketik lebih mahal diberi peringatan: **Pakai** harga sepakat, atau **Tetap** dan tagih selisihnya nanti (`debit-note`).
4. Isi **Jumlah** dan **Harga** tiap barang, pilih **Cara Bayar** (**Lunas**, **DP**, atau **Tempo**), lalu tekan **Terbitkan dan Kirim WA**. Jadwal bayarnya tertulis di PDF dan ikut disetujui supplier.

   - Ada barang gratis atau potongan dari supplier: tekan **Ada Bonus atau Potongan?**, lalu pilih **Barang gratis** dan jumlahnya, atau isi **Potongan harga**. **Total PO** langsung berkurang, dan keduanya tertulis di PDF.

**Persetujuan supplier**
1. Pesan WhatsApp ke supplier berisi PDF dan link. Supplier mengecek barang, jumlah, harga, dan rekeningnya, tanpa perlu akun Luma.
2. Kalau cocok, supplier mengisi **Nama Anda** lalu menekan **Saya Setuju**. PO menjadi resmi, dan PDF **RESMI** terkirim ke WhatsApp supplier.
3. Kalau ada yang salah, supplier menekan **Minta Diubah** dan menulis perubahannya. Penjual mendapat notifikasi. Kalau setuju, batalkan PO itu lalu buat yang baru.
4. Supplier yang lupa menekan tidak menahan apa pun: **Terima Barang** dan **Bayar** tetap bisa dipakai. Link-nya bisa disalin dari **Dokumen resmi** di detail PO.

**Barang datang**
1. Buka PO-nya, tekan **Terima Barang**.
2. Isi **Jumlah datang** tiap barang, **Foto surat jalan supplier**, dan **Diterima oleh**, lalu **Simpan**. Stok Inventory langsung bertambah.
   - Barang yang dipesan per karton diisi karton dan satuan kecilnya, jadi karton yang tidak penuh atau 5 pcs yang pecah tetap bisa dicatat.
   - **Ada yang ditolak?** Isi jumlah **Ditolak**, alasannya, dan foto barangnya. Yang ditolak dibawa pulang supplier, tidak masuk stok, dan tetap ditunggu.
   - Datang lebih dari pesanan: pilih **Dikembalikan** atau **Bonus gratis** (masuk stok tanpa tagihan). Mau dibeli: pilih Dikembalikan lalu buat PO baru.
3. Barang boleh datang beberapa kali. PO menjadi **Datang Sebagian** sampai semuanya datang.
4. PO yang barangnya sudah lengkap terkunci dan tidak bisa diterima lagi. Belanja lagi, juga dengan barang yang sama, harus lewat PO baru dengan nomor beda.
5. Kalau supplier tidak bisa mengirim sisanya, tekan **Sisanya Tidak Dikirim** dan tulis alasannya.

**Bonus dan potongan dari supplier**
1. Bonus masuk stok sendiri saat **Terima Barang**, dan harga modalnya ikut terbagi. Sesudah itu bagian **Bonus dari supplier** di detail PO menulis berapa yang **Sudah dibagikan** dan **Belum dibagikan**.
2. Tekan **Bagikan ke Customer** (atau **Bagikan Lagi**), lalu pilih **Berikan ke**:
   - **Sales Order**: SO yang menunggu pembayaran atau sedang dikerjakan. Barangnya jadi baris gratis di SO, potongannya mengurangi total. Kirim ulang invoice-nya kalau totalnya berubah.
   - **Customer**: belum ada SO. Jatahnya disimpan menurut nomor WhatsApp, lalu muncul sendiri di **Buat SO** dan **Terima Pesanan** customer itu (`sales-order`).
3. Salah pilih: **Tarik**. Jatahnya kembali ke **Belum dibagikan**.
4. Tidak dibagikan juga boleh: barangnya tetap stok sendiri dan potongannya keuntungan sendiri.
5. Customer hanya melihat bonusnya, tanpa nama supplier dan nomor PO. Supplier melihat **Bonus Anda sudah dibagikan** di link PO: nomor SO, nama customer, tanggal, dan jumlahnya, tanpa harga jual dan nomor WhatsApp. PDF-nya dikirim setiap Senin pukul 09.00 WIB kalau ada pembagian baru, dan bisa diunduh lewat **Unduh Laporan Bonus**.

Tombol bagikan hanya untuk cabang **Supply Chain** atau **Keduanya**, dan karyawan butuh menu **Purchase Order** dan **Sales Order**.

**Membayar**
1. Transfer sendiri ke rekening supplier yang tertulis di **Bayar**. Luma tidak mengirim uang.
2. Isi **Tanggal Bayar** dan unggah **Bukti transfer**, lalu **Simpan Pembayaran**. Boleh sebelum atau sesudah barang datang.
   - **Lunas** dan **Tempo**: dibayar penuh sekali. **DP**: **Bayar DP** dulu, lalu **Bayar Sisa**. Belum ada cicilan.
   - Jatuh tempo dihitung dari hari semua barang diterima. Yang belum lunas terlihat di **Hutang Piutang** (`hutang-piutang`), dan Owner diingatkan.
3. Pengeluaran **Pembelian Bahan** tercatat otomatis sebesar yang dibayar, di tanggal bayarnya, jangan dicatat lagi di menu **Pengeluaran**. Barang yang dibeli per karton tertulis per karton di sana.
   - Debit note yang bisa memotong PO ini ditampilkan sebelum membayar, sama seperti di **Hutang Piutang**.
4. Dokumen **Bukti Pembayaran** beserta bukti transfernya langsung terkirim ke WhatsApp supplier. Setelah semuanya dibayar, statusnya **Dibayar, Menunggu Dicek**.
   - Kalau hutangnya dipotong, dokumen, link supplier, dan halaman cek QR-nya menulis **Nilai PO**, **Dipotong debit note** atau **Dipotong return** beserta nomor dan jumlahnya, lalu **Yang harus dibayar**.

**Supplier mengecek uangnya**
1. Supplier membuka link di WhatsApp tanpa login, mengecek rekeningnya, lalu menekan **Uang Sudah Diterima** atau **Belum Diterima** (dengan keterangan).
2. **Uang Sudah Diterima**: pembayaran itu selesai, dan supplier menerima dokumen resminya. PO menjadi **Lunas** setelah semua pembayarannya, termasuk sisa sesudah DP, diterima.
3. **Belum Diterima**: pembayarannya menjadi **Uang Belum Diterima** dan penjual mendapat notifikasi. Buka PO-nya lalu tekan **Tindak Lanjuti**:
   - Uangnya memang sudah keluar: **Kirim Bukti Lagi**, boleh dengan bukti yang lebih jelas.
   - Transfernya gagal atau salah rekening: **Batalkan Pembayaran** dengan alasan. Uang itu dihitung belum dibayar lagi, dan Pengeluarannya dibalik di hari itu.
4. **Supplier tidak menjawab dalam 3 hari** sejak bukti pertama kali terkirim: pembayarannya ditutup sebagai diterima dan ditandai **Dikonfirmasi otomatis**. Batas waktunya tertulis di pesan, halaman, dan dokumennya, dan supplier diingatkan sekali sehari sebelumnya. Mengirim ulang tidak memperpanjang batas itu, sedangkan jawaban **Belum Diterima** menghentikannya.
5. **Terima Barang** tidak menunggu jawaban supplier.

**Aturan dokumen**
- PO yang sudah terbit tidak bisa diubah atau dihapus. Kalau salah, tekan **Batalkan PO** dan tulis alasannya, lalu buat yang baru. Hanya bisa sebelum ada barang yang datang. Yang batal tetap tersimpan.
- PO yang sudah dibayar baru bisa dibatalkan atau ditutup sisanya setelah **Bukti uang kembali dari supplier** diunggah. Pengeluaran berkurang sebesar uang itu.
- Di detailnya tertulis siapa yang menerbitkan, menerima, membayar, menutup, atau membatalkan, beserta waktunya.
- Barang rusak dikembalikan lewat **Buat Return** (`return-pembelian`).

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar (**Berjalan**, **History**) | `GET /api/purchase-orders` | `purchase-orders/service.ts` |
| Harga sepakat dengan supplier | `GET /api/purchase-orders/agreed-prices` | `supplier-agreements` |
| Pilihan bahan | `GET /api/purchase-orders/materials` | `purchase-orders` |
| **Terbitkan dan Kirim WA** | `POST /api/purchase-orders` | `purchase-orders` |
| Detail | `GET /api/purchase-orders/{id}` | `purchase-orders` |
| **Unduh PDF** | `GET /api/purchase-orders/{id}/note` | `purchase-orders` |
| **Kirim Ulang** | `POST /api/purchase-orders/{id}/note/send` | `purchase-orders` |
| Supplier membuka link (tanpa login) | `GET /api/supplier-orders/{id}` | `purchase-orders/approval.ts` |
| Supplier mengunduh PDF (tanpa login) | `GET /api/supplier-orders/{id}/pdf` | `purchase-orders/approval.ts` |
| **Saya Setuju** (tanpa login) | `POST /api/supplier-orders/{id}/approve` | `purchase-orders/approval.ts` |
| **Minta Diubah** (tanpa login) | `POST /api/supplier-orders/{id}/change-request` | `purchase-orders/approval.ts` |
| **Terima Barang** | `POST /api/purchase-orders/{id}/receipts` | `purchase-receipts` |
| **Bayar**, **Bayar DP**, **Bayar Sisa** | `POST /api/purchase-orders/{id}/payment` | `purchase-orders` |
| **Unduh Dokumen** bukti pembayaran | `GET /api/purchase-orders/{id}/payments/{paymentId}/document` | `purchase-payments/service.ts` |
| **Kirim Ulang** atau **Kirim Bukti Lagi** | `POST /api/purchase-orders/{id}/payments/{paymentId}/send` | `purchase-payments/service.ts` |
| **Batalkan Pembayaran** | `POST /api/purchase-orders/{id}/payments/{paymentId}/cancel` | `purchase-payments/service.ts` |
| Supplier membuka bukti pembayaran (tanpa login) | `GET /api/supplier-payments/{id}` | `purchase-payments/answer.ts` |
| Supplier mengunduh dokumennya (tanpa login) | `GET /api/supplier-payments/{id}/pdf` | `purchase-payments/answer.ts` |
| **Uang Sudah Diterima** (tanpa login) | `POST /api/supplier-payments/{id}/received` | `purchase-payments/answer.ts` |
| **Belum Diterima** (tanpa login) | `POST /api/supplier-payments/{id}/not-received` | `purchase-payments/answer.ts` |
| **Bagikan** | `POST /api/purchase-orders/{id}/shares` | `bonus-shares/service.ts` |
| **Tarik** | `POST /api/purchase-orders/{id}/shares/{shareId}/cancel` | `bonus-shares/service.ts` |
| **Unduh Laporan Bonus** | `GET /api/purchase-orders/{id}/bonus-report` | `bonus-shares/report.ts` |
| Supplier mengunduh laporan bonus (tanpa login) | `GET /api/supplier-orders/{id}/bonus-report` | `purchase-orders/approval.ts` |
| Penutupan otomatis sesudah 3 hari | berjalan sendiri tiap 15 menit | `purchase-payments/auto-confirm.ts` |
| **Sisanya Tidak Dikirim** | `POST /api/purchase-orders/{id}/close` | `purchase-orders` |
| **Batalkan PO** | `POST /api/purchase-orders/{id}/cancel` | `purchase-orders` |

Selain yang tanpa login, semuanya butuh menu `Purchase Order`, dan karyawan hanya melihat PO cabangnya.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `company_id` | Ya | cabang yang memesan; alamatnya menjadi alamat kirim |
| `supplier_id` | Ya | supplier aktif milik cabang itu, datanya lengkap |
| `needed_date` | Ya | tidak boleh sudah lewat |
| `items[]` | Ya | `name`, `quantity` (maks. 2 angka di belakang koma), `price` (rupiah per satuan); barang yang sama sekali saja |
| `items[].pack_unit`, `items[].pack_size` | Tidak | dibeli per satuan besar: `quantity` (bilangan bulat) dan `price` per satuan besar; `pack_size` lebih dari 1. Tersimpan per satuan kecil |
| `items[].unit_id`, `items[].products` | Untuk bahan baru | satuan, dan produk pemakai beserta takarannya |
| `items[].is_bonus` | Tidak | barang gratis dari supplier, tanpa `price`; minimal satu barang yang dibeli |
| `discount_amount` | Tidak | potongan dari supplier dalam rupiah, lebih kecil dari harga barangnya |
| `note` | Tidak | |
| `sales_order_id`, atau `customer_name` dan `customer_phone` | Ya, saat membagikan | penerima bonusnya |
| `items[].item_id`, `items[].quantity`, `amount` | Salah satu, saat membagikan | jumlah barang (bilangan bulat) dan potongan (rupiah), tidak lebih dari yang belum dibagikan |
| `items[].quantity`, `rejected`, `reject_reason`, `extra` | Saat barang datang | jumlah yang datang termasuk yang ditolak; alasan wajib kalau ada yang ditolak; `extra` `bonus` atau `return` wajib kalau lebih dari sisa pesanan |
| `reject_photo` | Kalau ada yang ditolak | foto barangnya, maks. 10 MB |
| `received_by`, `photo` | Ya, saat barang datang | nama penerima; foto surat jalan JPG, PNG, WEBP, atau PDF maks. 10 MB |
| `payment_term`, `deposit_amount`, `balance_due`, `tempo_days` | `payment_term` tidak wajib | seperti di `sales-order`, tanpa pilihan DP kembali atau hangus |
| `paid_date`, `proof` | Ya, saat membayar | tidak lebih dari hari ini; bukti transfer maks. 5 MB |
| `reason` | Ya, saat menutup, membatalkan PO, atau membatalkan pembayaran | `proof` juga wajib kalau PO sudah dibayar |
| `name`, `note` | Ya, dari supplier saat mengecek uang | nama maks. 100 huruf; `note` hanya untuk **Belum Diterima**, maks. 500 huruf |
| `name`, `change` | Ya, dari supplier | nama yang menjawab maks. 100 huruf; `change` hanya untuk **Minta Diubah**, maks. 500 huruf |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Supplier milik cabang lain atau dihapus | `Supplier tidak ditemukan di cabang ini` | 400 |
| 2 | Supplier nonaktif | `Supplier ini sudah nonaktif` | 400 |
| 3 | Data supplier kurang | `Data supplier belum lengkap. Lengkapi dulu di menu Supplier` | 400 |
| 4 | Alamat cabang kosong | `Alamat cabang ini belum diisi. Lengkapi dulu di menu Cabang` | 400 |
| 5 | Tanggal lewat | `Tanggal dibutuhkan tidak boleh sudah lewat` | 400 |
| 6 | Barang kosong atau dobel | `Barang wajib diisi minimal 1`, `Barang yang sama tidak boleh dua kali` | 400 |
| 7 | Bahan dikenal dengan satuan lain | `{bahan} sudah ada dengan satuan {satuan}. Pilih dari daftar barang` | 400 |
| 24 | Satuan besar salah | `Isi 1 {satuan besar} harus lebih dari 1`, `Jumlah {satuan besar} harus bilangan bulat`, `Satuan besar harus berbeda dari satuannya`, `Jumlahnya terlalu banyak` | 400 |
| 8 | Datang melebihi sisa pesanan tanpa memilih kelebihannya | `{barang} tinggal {jumlah} {satuan} yang belum datang. Pilih kelebihannya dikembalikan atau bonus dari supplier` | 409 |
| 9 | Barang sudah lengkap atau PO batal | `Barang PO ini sudah selesai diterima. Untuk membeli lagi, buat PO baru`, `PO ini sudah dibatalkan` | 409 |
| 10 | Bayar dua kali | `PO ini sudah dibayar` | 409 |
| 11 | Tanggal bayar besok atau lebih | `Tanggal bayar tidak boleh lebih dari hari ini` | 400 |
| 12 | Batal padahal barang sudah datang | `Barang PO ini sudah datang, jadi tidak bisa dibatalkan` | 409 |
| 13 | Tutup sisa padahal belum ada yang datang | `Belum ada barang yang datang. Batalkan PO-nya kalau tidak jadi` | 409 |
| 14 | WhatsApp usaha belum tersambung saat Kirim Ulang | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 15 | Ditolak melebihi yang datang | `Yang ditolak tidak boleh lebih dari yang datang` | 400 |
| 16 | Supplier menjawab PO yang sudah disetujui, dibatalkan, atau lengkap | `PO ini sudah disetujui`, `PO ini sudah dibatalkan`, `Barang PO ini sudah selesai diterima` | 409 |
| 17 | Membatalkan pembayaran yang sudah dipastikan supplier | `Supplier sudah menerima uangnya, jadi pembayaran ini tidak bisa dibatalkan` | 409 |
| 18 | Membatalkan pembayaran yang belum dijawab | `Supplier belum menjawab. Pembayaran bisa dibatalkan kalau supplier bilang uangnya belum diterima` | 409 |
| 19 | Membatalkan pembayaran padahal ada uang kembali | `Supplier sudah mengembalikan uang untuk PO ini, jadi pembayarannya tidak bisa dibatalkan`, `Masih ada return uang kembali untuk PO ini. Batalkan return-nya dulu` | 409 |
| 20 | Mengganti bukti yang uangnya sudah diterima | `Supplier sudah menerima uangnya, jadi buktinya tidak bisa diganti` | 409 |
| 21 | Supplier menjawab pembayaran yang sudah selesai | `Uangnya sudah dipastikan diterima`, `Pembayaran ini sudah dibatalkan pembeli` | 409 |
| 22 | Membayar padahal tagihannya baru berubah, misalnya karena return | `Tagihannya baru saja berubah. Muat ulang halamannya` | 409 |
| 23 | DP kosong, atau sama dengan totalnya | `Nominal DP wajib diisi dalam rupiah`, `DP harus lebih kecil dari totalnya. Kalau dibayar semua di muka, pilih Lunas` | 400 |
| 25 | Potongan PO terlalu besar | `Potongan harus lebih kecil dari harga barangnya` | 400 |
| 26 | Membagikan tanpa isi | `Isi jumlah barang atau potongan yang dibagikan` | 400 |
| 27 | Membagikan lebih dari sisanya | `Bonus {barang} yang belum dibagikan tinggal {jumlah} {satuan}`, `Potongan yang belum dibagikan tinggal Rp{jumlah}` | 409 |
| 28 | Potongan untuk SO yang sudah lunas | `{nomor SO} sudah lunas atau ditutup. Berikan potongannya ke customer, supaya dipakai di SO berikutnya` | 409 |
| 29 | Potongan sebesar atau lebih dari tagihan SO | `Potongannya harus lebih kecil dari sisa tagihan {nomor SO}, Rp{jumlah}` | 409 |
| 30 | Bukti transfer SO belum dicek | `Ada bukti transfer {nomor SO} yang belum dicek. Cek dulu, lalu ubah potongannya` | 409 |
| 31 | Menarik yang sudah dikirim atau dibayar | `Bonus ini sudah masuk surat jalan atau return {nomor SO}, jadi tidak bisa ditarik`, `{nomor SO} sudah lunas, jadi bonusnya tidak bisa ditarik` | 409 |
| 32 | Cabang bukan Supply Chain | `Cabang ini belum menerima Sales Order, jadi bonusnya tetap milik sendiri` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `ordered` | Dipesan | `partial`, `received`, atau `cancelled` |
| `partial` | Datang Sebagian | `received` (semua datang, atau sisanya ditutup) |
| `received` | **Barang Lengkap**, atau **Selesai** kalau sudah lunas | — |
| `cancelled` | Dibatalkan | — |

Persetujuan supplier terpisah dari status barang dan terlihat di layar: **Menunggu Supplier**, **Supplier Minta Diubah**, atau **Resmi, Menunggu Barang**.
Pembayaran terpisah: **Belum Dibayar**, **DP Belum Dibayar**, **Tempo**, **Sisa Rp...**, **Telat Rp...** (lewat jatuh tempo), **Dibayar, Menunggu Dicek**, **Uang Belum Diterima**, atau **Lunas** (dipastikan supplier, atau dikonfirmasi otomatis).
PO pindah ke **History** kalau barangnya lengkap dan sudah lunas, atau dibatalkan.

## Kasus

- **Harga supplier naik**: batalkan PO lalu buat yang baru, supaya dokumen yang dipegang supplier sama dengan catatan.
- **Tombol Bagikan ke Customer tidak ada**: barangnya belum datang, bonusnya sudah habis dibagikan, cabangnya **Layanan & Penjualan**, atau karyawan belum punya menu **Sales Order**.
- **Bonus datang kurang**: hanya yang datang yang bisa dibagikan. PO tetap **Datang Sebagian** sampai sisanya datang atau ditutup dengan **Sisanya Tidak Dikirim**. Kekurangannya belum bisa ditagih ke supplier.
- **SO yang mendapat bonus batal**: jatahnya kembali ke **Belum dibagikan** di PO.
- **SO sudah lunas**: barang bonus masih bisa ditambahkan selama SO belum selesai dikirim; potongan disimpan untuk SO berikutnya lewat **Customer**.
- **Supplier belum menekan Saya Setuju**: tekan **Kirim Ulang** atau kirim link-nya. Barang yang sudah datang tetap bisa diterima.
- **Sisa ditutup sebelum dibayar**: yang ditagih hanya barang yang sudah datang.
- **PDF tidak sampai ke supplier**: PO tetap terbit. Tekan **Kirim Ulang**, atau **Unduh PDF** lalu kirim sendiri.
- **Dikonfirmasi otomatis padahal uangnya tidak sampai**: supplier menghubungi penjual, lalu penjual masih bisa menekan **Batalkan Pembayaran**.
- **Bukti pembayaran tidak sampai ke supplier**: hitungan 3 hari baru mulai saat terkirim, dan selama itu PO-nya tetap dihitung **Lunas**. Tekan **Kirim Ulang** sesudah WhatsApp usaha tersambung, atau salin link-nya.
- **Menu tidak terlihat**: jenis usaha cabangnya masih **Layanan & Penjualan** (ubah di menu **Cabang**), atau role karyawan belum dicentang untuk **Purchase Order**.

```relasi
Supplier | lalu | Purchase Order
Purchase Order | membutuhkan | Supplier
Purchase Order | menghasilkan | Stok masuk
Purchase Order | menghasilkan | Pengeluaran
Purchase Order | lalu | Hutang Piutang
Purchase Order | menghasilkan | Bonus dari supplier
Bonus dari supplier | lalu | Sales Order
Bonus dari supplier | lalu | Laporan bonus ke supplier
Bagikan bonus | memanggil | POST /api/purchase-orders/{id}/shares
Pembayaran Purchase Order | lalu | Supplier mengecek uang
Purchase Order | lalu | Cek keaslian dokumen
Purchase Order | lalu | Return ke supplier
Purchase Order | memanggil | POST /api/purchase-orders
```
