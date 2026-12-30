# Return penjualan: barang rusak dan pesanan yang tidak bisa dipenuhi — luma-backend-projek

## Ringkas

**Return** dibuat untuk dua hal: **Barang Rusak** dari Delivery Order (DO) yang sudah diterima customer (`delivery-order`), atau **Tidak Bisa Dipenuhi**,
yaitu barang Sales Order yang sudah dikerjakan tetapi tidak bisa dikirim. Isinya baru **resmi** setelah customer setuju lewat link WhatsApp, dan kedua pihak
memegang PDF resmi yang sama. Penyelesaiannya **Barang Pengganti** atau **Uang Kembali**. Return ke supplier ada di `return-pembelian`.

## Untuk user

**Barang rusak**
1. Buka **Return**, pilih **Penjualan (SO)**, tekan **Buat Return**, pilih **Barang Rusak**, lalu pilih DO-nya. Hanya DO yang sudah **Selesai** yang muncul.
2. Isi **Jumlah yang rusak**, **Foto barang rusak**, **Alasan**, dan **Penyelesaian**. Untuk **Uang Kembali**, uangnya seharga barangnya (sesudah potongan credit note, `credit-note`), dan boleh diisi kurang dari itu kalau sepakat. Barang yang dibeli per karton boleh dikembalikan per satuan lepas; harganya harga karton dibagi isinya.
3. Tekan **Kirim ke Customer**.

**Pesanan yang tidak bisa dipenuhi** (lunas, atau DP dan Tempo yang sudah berjalan)
1. Tekan **Buat Return**, pilih **Tidak Bisa Dipenuhi**, lalu pilih Sales Order-nya. Bisa juga dari detail Sales Order (**Tidak Bisa Dipenuhi, Kembalikan Uang**) atau detail transaksinya (**Kembalikan Uang lewat Return**).
2. Isi jumlah per produk sesuai hasil bicara dengan customer, atau **Isi Semua**. Uangnya dihitung otomatis, jumlah x harga.
3. Isi **Alasan**, lalu tekan **Kirim ke Customer**. Barang itu tidak bisa ikut DO selama return-nya berjalan.

**Persetujuan customer**
- Customer menerima PDF usulan dan link di WhatsApp. Tanpa login, customer mengisi nama (dan rekening kalau uangnya kembali), lalu menekan **Saya Setuju**. Return menjadi resmi dan PDF Resmi terkirim ke customer.
- Kalau customer menekan **Minta Diubah**, statusnya **Customer Minta Diubah**. Baca permintaannya, tekan **Ubah Jumlah**, lalu kirim lagi. Setiap jumlahnya berubah, customer harus setuju lagi.
- Customer setuju lewat chat, telepon, atau langsung: tekan **Customer setuju lewat chat? Catat di sini**, isi nama (dan rekening), dan unggah buktinya. Bukti wajib.
- WhatsApp usaha belum terhubung: salin link-nya dan kirim sendiri, atau hubungkan lalu tekan **Kirim ke WhatsApp**.
- Sebelum resmi, jangan kirim uang atau barang dulu.

**Pesanan yang belum lunas (Potong Tagihan)**
- Nilai return memotong sisa tagihan customer dulu, jadi tidak ada yang ditransfer dan rekening tidak diminta. Return langsung **Selesai** begitu customer setuju.
- Kalau nilainya melebihi sisa tagihan, hanya selebihnya yang ditransfer ke customer.
- Return yang sudah memotong tagihan tidak bisa dibatalkan.

**Setelah resmi: uang kembali**
1. Buka return-nya. Jumlah uang dan rekening tujuannya sudah terkunci sesuai persetujuan.
2. Transfer sendiri dari rekening usaha. Luma tidak mengirim uang.
3. Unggah **Bukti transfer**, lalu tekan **Simpan, Return Selesai**. Customer dikabari di WhatsApp dan bisa melihat buktinya di link.

**Setelah resmi: barang pengganti**
1. Tekan **Buat DO Pengganti**. Jumlahnya sebanyak yang belum diterima customer; alamat dan penerimanya terisi dari DO asal dan bisa diganti.
2. Kirim seperti DO biasa. Return menjadi **Selesai** sendiri setelah semua penggantinya diterima. Kalau ada yang diterima kurang, buat DO pengganti lagi untuk sisanya.

**Aturan dokumen**
- Return yang resmi terkunci, dan return tidak pernah bisa dihapus. Kalau salah, tekan **Batalkan Return** dan tulis alasannya, lalu buat yang baru. Customer ikut dikabari.
- Return yang DO penggantinya sudah dibuat baru bisa dibatalkan setelah DO itu dibatalkan. Kalau sebagian penggantinya sudah diterima customer, return-nya tidak bisa dibatalkan lagi: kirim sisanya. Return yang **Selesai** tidak bisa dibatalkan.
- PDF Resmi punya QR untuk mengecek keasliannya (`cek-dokumen`). PDF usulan tidak punya QR dan belum berlaku.
- Di detailnya tertulis siapa yang membuat, menyetujui (lewat link atau dicatat siapa), menyelesaikan, atau membatalkan, beserta waktunya.

**Pengaruh ke data lain**
- Barang gratis dari promo (`promo-supplier`) tidak punya nilai uang, jadi return-nya tidak mengembalikan uang. Barang yang di-return tidak ikut diklaim ke supplier (`debit-note`).
- **Tidak Bisa Dipenuhi, semua barang dan belum ada yang dikirim**: Sales Order berhenti (**Menunggu Uang Kembali**). Setelah bukti transfer disimpan, Sales Order **Dibatalkan** dan transaksinya otomatis **Refund**.
- **Tidak Bisa Dipenuhi, sebagian**: sisa pesanannya tetap dikirim. Transaksinya tetap **Lunas**, dan detailnya menampilkan uang yang dikembalikan serta **Nilai sekarang**.
- Uang kembali mengurangi penjualan di **Dashboard**, **Cabang**, dan ringkasan **Riwayat Transaksi** pada tanggal uangnya dikembalikan, bukan tanggal penjualannya. Kalau pesanannya belum lunas saat itu, dikurangi di tanggal lunasnya. Ini juga berlaku untuk transaksi yang batal otomatis.
- Barang rusak tidak ditambahkan ke stok. DO pengganti mengurangi stok seperti DO biasa, tidak ditagih, dan tidak dihitung di jumlah terkirim Sales Order.
- Uang Sales Order hanya bisa kembali lewat Return, bukan **Batalkan Transaksi**. Pengecualiannya pembayaran ganda: yang kelebihan tetap dibatalkan di **Riwayat Transaksi**, dan Sales Order-nya tetap jalan.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/return-orders` | `return-orders/service.ts` |
| **Buat Return** (pilih DO / pilih SO) | `GET /api/return-orders/deliveries`, `GET /api/return-orders/orders` | `return-orders/service.ts` |
| **Kirim ke Customer** | `POST /api/return-orders` | `return-orders/create.ts` |
| Detail | `GET /api/return-orders/{id}` | `return-orders/service.ts` |
| **Ubah Jumlah** | `GET /api/return-orders/{id}/goods`, `PUT /api/return-orders/{id}` | `return-orders/create.ts` |
| **Jadikan Resmi** (dicatat penjual) | `POST /api/return-orders/{id}/approval` | `return-orders/seller-approval.ts` |
| **Kirim Ulang** | `POST /api/return-orders/{id}/send` | `return-orders/seller-approval.ts` |
| **Unduh PDF** | `GET /api/return-orders/{id}/pdf` | `return-orders/document.ts` |
| **Buat DO Pengganti** | `POST /api/return-orders/{id}/replacement` | `return-orders/finish.ts` |
| **Simpan, Return Selesai** | `POST /api/return-orders/{id}/refund` | `return-orders/finish.ts` |
| **Batalkan Return** | `POST /api/return-orders/{id}/cancel` | `return-orders/finish.ts` |
| Link persetujuan, tanpa login | `GET /api/return-documents/{id}` dan `/pdf` | `return-orders/public.ts` |
| **Saya Setuju**, tanpa login | `POST /api/return-documents/{id}/approve` | `return-orders/public.ts` |
| **Minta Diubah**, tanpa login | `POST /api/return-documents/{id}/change-request` | `return-orders/public.ts` |

Selain link persetujuan, semuanya butuh menu `Return`, dan karyawan hanya melihat return cabangnya. Langkah DO penggantinya (unduh,
unggah foto, batalkan) memakai API DO di `delivery-order`, yang boleh dipakai dengan menu `Return` juga.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `kind` | Tidak | `damaged` (barang rusak, bawaan) atau `unfulfilled` (tidak bisa dipenuhi) |
| `delivery_order_id` | Ya, untuk barang rusak | DO yang sudah diterima |
| `sales_order_id` | Ya, untuk tidak bisa dipenuhi | Sales Order lunas yang belum selesai dikirim |
| `items` | Ya | teks JSON berisi `item_id` (id produk di SO) dan `quantity`; minimal satu produk lebih dari 0 |
| `photo` | Ya, untuk barang rusak | JPG, PNG, WEBP, atau PDF; maks. 10 MB |
| `reason` | Ya | maks. 200 karakter; juga wajib untuk Batalkan Return |
| `resolution` | Ya, untuk barang rusak | `replacement` atau `refund`. Tidak bisa dipenuhi selalu uang kembali |
| `refund_amount` | Tidak | rupiah, maksimal harga barangnya; kosong = seharga barangnya. Hanya untuk barang rusak |
| `name`, `account`, `proof` | Ya, untuk Jadikan Resmi | nama yang menyetujui, rekening (hanya uang kembali), dan bukti persetujuannya |
| `proof` | Ya, untuk Simpan, Return Selesai | bukti transfer; JPG, PNG, WEBP, atau PDF; maks. 5 MB |
| `version` | Ya, di link customer | nomor usulan yang sedang dibaca |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | DO belum selesai | `Return hanya untuk DO yang sudah selesai` | 409 |
| 2 | Barang rusak melebihi yang diterima dikurangi yang sudah di-return | `{produk} dari DO ini tinggal {jumlah} {satuan} yang bisa dikembalikan` | 409 |
| 3 | Tidak bisa dipenuhi melebihi yang belum masuk DO | `{produk} tinggal {jumlah} {satuan} yang belum dikirim` | 409 |
| 4 | SO belum lunas atau sudah selesai dikirim | `Hanya Sales Order yang sudah berjalan dan belum selesai dikirim yang bisa dikembalikan uangnya` | 409 |
| 5 | SO sudah dibatalkan | `Sales Order ini sudah dibatalkan dan uangnya sudah dikembalikan` | 409 |
| 6 | Semua jumlah 0 | `Isi jumlah yang dikembalikan minimal untuk 1 produk` | 400 |
| 7 | Alasan atau nama kosong | `Alasan wajib diisi`, `Nama yang menyetujui wajib diisi` | 400 |
| 8 | Penyelesaian belum dipilih | `Pilih barang pengganti atau uang kembali` | 400 |
| 9 | Uangnya melebihi harga barang | `Maksimal {rupiah}, sesuai harga barangnya` | 400 |
| 10 | Rekening kosong atau tidak lengkap | `Rekening untuk uang kembali wajib diisi`, `Isi nama bank, nomor rekening, dan nama pemiliknya` | 400 |
| 11 | Uang atau DO pengganti sebelum disetujui | `Return ini belum resmi, masih menunggu persetujuan customer`, `Return ini belum resmi, customer minta jumlahnya diubah` | 409 |
| 12 | Mengubah yang sudah resmi | `Return ini sudah resmi, jadi isinya terkunci. Kalau ada yang berubah, batalkan lalu buat yang baru` | 409 |
| 13 | Customer menjawab usulan lama | `Usulannya baru saja diubah. Muat ulang halaman ini, lalu cek jumlahnya lagi` | 409 |
| 14 | Kirim Ulang saat WhatsApp belum terhubung | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 15 | DO pengganti sudah ada | `Barang penggantinya sudah dikirim dengan {no. DO}` | 409 |
| 16 | Batal padahal DO pengganti masih ada | `Batalkan DO penggantinya dulu: {no. DO}` | 409 |
| 17 | Batal padahal sebagian penggantinya sudah diterima | `Sebagian barang penggantinya sudah diterima customer lewat {no. DO}. Kirim sisanya` | 409 |
| 18 | Return sudah selesai atau dibatalkan | `Return ini sudah selesai`, `Return ini sudah dibatalkan` | 409 |
| 19 | Langkah tidak sesuai kesepakatan | `Return ini diselesaikan dengan uang kembali`, `Return ini diselesaikan dengan barang pengganti` | 409 |
| 20 | Return cabang atau usaha lain, atau link salah | `Return tidak ditemukan` | 404 |
| 21 | Batalkan Transaksi untuk Sales Order | `Uang {no. SO} dikembalikan lewat menu Return, dengan persetujuan customer` | 409 |
| 22 | Membatalkan return yang sudah memotong tagihan | `Return ini sudah memotong tagihan customer, jadi tidak bisa dibatalkan` | 409 |
| 23 | Customer menyetujui selagi bukti transfernya belum dicek penjual | `Ada bukti transfer customer yang belum dicek penjual. Return ini bisa disetujui sesudah itu` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `proposed` | Menunggu Persetujuan | `open` (disetujui), `revising` (minta diubah), atau `cancelled` |
| `revising` | Customer Minta Diubah | `proposed` (Ubah Jumlah) atau `cancelled` |
| `open` | **Resmi, Belum Diganti**, **Pengganti Dikirim**, atau **Resmi, Belum Dibayar** | `done` (DO pengganti diterima, atau bukti transfer disimpan) atau `cancelled` |
| `done` | Selesai | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **DO tidak muncul di pilihan**: DO-nya belum selesai (foto tanda tangan belum ada), atau semua barangnya sudah di-return.
- **Sales Order tidak muncul di pilihan**: belum lunas, atau semua barangnya sudah masuk DO atau return lain. Barang yang ada di DO yang belum selesai: batalkan DO-nya dulu.
- **DO diterima kurang**: kekurangannya kembali menjadi belum dikirim. Kirim lagi dengan DO berikutnya, atau kembalikan uangnya lewat **Tidak Bisa Dipenuhi**. Barang rusak dari DO itu paling banyak sejumlah yang benar-benar diterima.
- **Barang pengganti rusak juga**: buat return lagi dari DO penggantinya.
- **DO pengganti salah**: batalkan DO itu, lalu tekan **Buat DO Pengganti** lagi.
- **Customer hanya mau sebagian**: customer menekan **Minta Diubah** dan menulis maunya, lalu sales mengubah jumlahnya.

```relasi
Delivery Order | lalu | Return
Sales Order | lalu | Return
Return | lalu | DO pengganti
Return | lalu | transaksi batal otomatis
Return | membutuhkan | persetujuan customer
Return | sama dengan | retur
Tidak Bisa Dipenuhi | sama dengan | batal Sales Order yang sudah lunas
Return hanya untuk DO yang sudah selesai | muncul saat | DO belum diterima customer
```
