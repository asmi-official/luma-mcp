# Transaksi Kasir — luma-backend-projek

## Ringkas

Menu **Kasir** menyimpan setiap penjualan sebagai transaksi: cabang, kasir, produk dan harganya saat itu, metode bayar,
pajak, dan total. **Tunai** langsung **Lunas**. **QRIS** berstatus **Menunggu** sampai Midtrans memastikan uangnya
diterima. Stok produk berkurang saat transaksi Lunas. Transaksi Lunas bisa dibatalkan, dan
stoknya kembali. Semua transaksi tampil di **Riwayat Transaksi**.

## Untuk user

**Kasir** (`/kasir`): pilih produk, atur jumlahnya, lalu bayar dengan **Tunai** atau **QRIS**. Hanya metode yang aktif
di **Metode Pembayaran** yang bisa dipilih. Harga promo dipakai otomatis selama promonya berjalan. Kasir harus dibuka dulu
(`tutup-kasir`).

- **Pajak** tidak otomatis: bawaannya 0%. Owner mengisinya sendiri per cabang, lewat **Atur** di Pesanan Baru atau **Pajak
  Penjualan (%)** di form Cabang. Perubahannya hanya berlaku untuk penjualan berikutnya; struk lama tetap.
- **Uang Diterima** (Tunai): isi uang dari pelanggan, **Kembalian** langsung terlihat dan ikut di struk. Kosong = uang pas.

**Riwayat Transaksi** (`/riwayat-transaksi`) juga memuat pesanan pelanggan dari menu QR (`menu-pelanggan`). Cari nomor transaksi, produk, kasir, atau pelanggan; saring periode, status, metode,
dan cabang; buka detail untuk mencetak struk atau mengirimnya ke WhatsApp pembeli (lihat `whatsapp-invoice`), **Cek Pembayaran**, atau **Batalkan Transaksi**.

**Batalkan Transaksi** (hanya yang Lunas): isi alasannya. Kalau ada produk **Dibuat saat dipesan**, pilih juga **Belum dibuat** (bahannya kembali) atau **Sudah dibuat** (bahannya tetap terpakai). Untuk produk lain dari Kasir dan menu QR, pilih **Masih bisa dijual** (stoknya kembali) atau **Tidak bisa dijual lagi** (rusak atau sudah dipakai, tidak masuk stok). Penjualannya tidak dihitung lagi, dan yang
membatalkan tercatat. Uang dikembalikan sendiri ke pelanggan, juga untuk QRIS: Luma tidak menarik uang dari Midtrans.
Butuh menu **Riwayat Transaksi**, tidak cukup menu Kasir.

| Status di layar | Arti |
|---|---|
| Lunas | Uang sudah diterima, stok sudah berkurang |
| Menunggu | QRIS sudah dibuat, belum dibayar |
| Dibatalkan | Tidak jadi dibayar, atau lewat batas waktunya |
| Refund | Sudah Lunas lalu dibatalkan; stok kembali kalau barangnya masih bisa dijual, dan uangnya dikembalikan ke pelanggan |

- "Harga, promo, atau pajak baru saja berubah. Periksa totalnya lalu coba lagi.": harga di layar sudah lama; ulangi.
- "Pembayaran dibatalkan: Stok ... tersisa ...": kurangi jumlahnya, atau tambah stok produknya.
- "Cabang ini tidak berjualan di Kasir": **Jenis Usaha** cabangnya **Supply Chain**. Owner bisa mengubahnya menjadi **Keduanya** di menu
  **Cabang**. Kasir yang masih terbuka tetap bisa ditutup.
- Tanda **Tes**: dibayar lewat Midtrans Sandbox (`midtrans-hubungkan`). Tidak memotong stok dan tidak dihitung di ringkasan,
  Dashboard, Detail Cabang, analitik produk, maupun jawaban Chat AI.
- Karyawan butuh menu **Kasir** di role-nya, dan hanya melihat cabang yang diberikan kepadanya.
- Produk yang habis tetap tampil di Kasir tetapi tidak bisa ditambah, dengan alasannya: **Stok habis** atau **Bahan baku habis: <nama bahan>**. Yang punya menu Produk atau Inventory
  melihat tombol **Isi Stok**; yang lain diminta memberi tahu yang mengurus stok. Produk **Nonaktif** tidak tampil.
- Produk **Dibuat saat dipesan** (`produk-kelola`) mengurangi bahannya di **Inventory** saat terjual, yang lama dibeli lebih dulu. **Bahan yang terpakai** terlihat di detail
  transaksinya, hanya untuk Owner dan karyawan dengan menu **Inventory & GR**.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Bayar | `POST /api/transactions` | `transactions/service.ts` `createTransactionService` |
| Daftar + ringkasan | `GET /api/transactions` | `getAllTransactionsService` |
| Detail | `GET /api/transactions/{id}` | `getTransactionByIdService` |
| Cek status pembayaran | `POST /api/transactions/{id}/check-payment` | `checkPaymentService` |
| Batalkan pembayaran | `POST /api/transactions/{id}/cancel-payment` | `checkPaymentService` (`cancel`) |
| Batalkan transaksi Lunas | `POST /api/transactions/{id}/refund` | `refundTransactionService` |
| Pemberitahuan Midtrans | `POST /api/transactions/{id}/midtrans-callback` | `midtransCallbackService` |

Bayar butuh menu **Kasir**; membatalkan yang Lunas butuh **Riwayat Transaksi**; membaca dan mengecek status butuh **Kasir** atau **Riwayat Transaksi**. Worker mengecek transaksi yang masih Menunggu setiap menit.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `items[]` (`product_id`, `quantity`) | Ya | 1 sampai 200 produk, tidak boleh produk yang sama dua kali |
| `payment_method` | Ya | `TUNAI`, `QRIS`, `VA`, `E-WALLET`. Layar Kasir hanya memakai dua yang pertama |
| `total` | Ya | Total di layar; dibandingkan dengan hitungan server |
| `cash_received` | Tidak | Uang tunai dari pelanggan, bilangan bulat; hanya untuk TUNAI |
| `shift_id` | Tidak | Shift kasir yang buka; layar Kasir selalu mengirimnya, API integrasi tidak |
| `company_id` | Tidak | Cabang tempat menjual; kosong = Pusat atau cabang pertama yang boleh dikelola |
| `bank` | Khusus VA | `bca`, `bni`, `bri`, `mandiri`, `permata`, `cimb` |
| `ewallet`, `phone` | Khusus E-WALLET | `gopay`, `shopeepay`, `ovo`; `phone` wajib untuk OVO |

Refund: `reason` wajib, maksimal 200 karakter; `is_made` wajib kalau ada produk Dibuat saat dipesan (`false` = bahannya kembali); `is_sellable` boleh `false` supaya stoknya tidak kembali (bawaan `true`).

Daftar: `search`, `payment_method`, `source`, `start_date` dan `end_date` (maks. 90 hari), `filter`, `sort`, paginasi.

## Alur

1. Usaha dan cabang diturunkan dari akun; metode bayar harus aktif.
2. Harga, promo, dan stok dibaca dari server. Nama, harga normal, harga bayar, dan harga modal disalin ke transaksi. Produk Dibuat saat dipesan yang modalnya otomatis memakai harga bahan yang benar-benar terambil.
3. `subtotal` = harga setelah promo x jumlah; `tax` = subtotal x `tax_rate` cabang / 100, dibulatkan ke rupiah;
   `total` = subtotal + tax. `tax_rate` disalin ke transaksi.
4. Tunai: disimpan Lunas dan stok langsung berkurang. Lainnya: QR, nomor VA, atau tagihan dibuat di Midtrans, lalu
   disimpan Menunggu.
5. Dibuat lewat Midtrans Sandbox: `is_test = true`; saat Lunas stok tidak berubah dan tidak ada notifikasi. Tunai selalu asli.
6. Status Lunas selalu dibaca dari Midtrans, dengan credential mode asalnya. Bila stok ternyata kurang saat uangnya masuk, transaksi tetap Lunas dan
   kekurangannya ditulis di keterangan.
7. Transaksi Sales Order tidak bisa di-refund di sini kecuali pembayaran ganda; uangnya kembali lewat Return (`return-penjualan`). Kalau seluruh pesanannya dikembalikan, transaksinya otomatis menjadi `refunded`.
8. Refund: status menjadi `refunded`, alasan di `status_note`, `refunded_by` dan `refunded_at` terisi, stok kembali, notifikasi
   "Transaksi dibatalkan" dikirim. Transaksi tes tidak mengubah stok dan tidak dikabarkan.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Tanpa produk | `Validasi gagal` + `Produk wajib diisi minimal 1` | 400 | `transactions/validation.ts` |
| 2 | Produk dobel | `Produk yang sama tidak boleh dua kali` | 400 | idem |
| 3 | Jumlah bukan bilangan bulat positif | `Jumlah harus bilangan bulat lebih dari 0` | 400 | idem |
| 4 | Metode tidak dikenal | `Metode pembayaran harus TUNAI, QRIS, VA, atau E-WALLET` | 400 | idem |
| 5 | Produk tidak ada di cabang | `Ada produk yang tidak ditemukan di cabang ini` | 404 | `transactions/service.ts` |
| 6 | Produk nonaktif, stok kurang, bahan habis (`Bahan <produk> habis`, `Bahan <produk> hanya cukup untuk <jumlah>`, `Bahan <produk> belum diisi`), atau belum punya harga jual | `Pembayaran dibatalkan: ...` | 409 | idem |
| 7 | Total berbeda dari hitungan server | `Harga, promo, atau pajak baru saja berubah. Periksa totalnya lalu coba lagi.` | 409 | idem |
| 8 | Transaksi usaha atau cabang lain | `Transaksi tidak ditemukan` | 404 | idem |
| 9 | Lebih dari 200 produk | `Maksimal 200 produk per transaksi` | 400 | `transactions/validation.ts` |
| 10 | Metode dinonaktifkan | `<metode> sedang nonaktif. Aktifkan di menu Metode Pembayaran` | 400 | `payment-methods/service.ts` |
| 11 | Total nol dengan non-tunai | `Total Rp0 hanya bisa dibayar Tunai` | 400 | `transactions/payment.ts` |
| 12 | Bank atau e-wallet salah | `Bank harus salah satu dari: <daftar>` / `E-wallet harus salah satu dari: <daftar>` / `Nomor HP yang terdaftar di OVO wajib diisi, mis. 081234567890` | 400 | `transactions/validation.ts` |
| 13 | Nominal VA terlalu kecil | `VA <bank> minimal Rp<jumlah>. Pilih bank atau metode lain` | 400 | `transactions/payment.ts` |
| 14 | Server Key salah | `Server Key Midtrans ditolak. Minta Owner memeriksanya di menu Metode Pembayaran` | 400 | `clients/midtrans.ts` |
| 15 | Metode belum aktif di Midtrans | `<metode> belum aktif di akun Midtrans Anda. Aktifkan di dashboard Midtrans atau pilih yang lain` | 400 | idem |
| 16 | Midtrans tidak bisa dihubungi | `Tidak dapat terhubung ke Midtrans, silakan coba lagi` / `Midtrans tidak memberikan status pembayaran, silakan coba lagi` | 500 | idem |
| 17 | Cek status tanpa Midtrans / tagihan hilang | `Midtrans tidak terhubung, status pembayaran tidak bisa dicek` / `Pembayaran tidak ditemukan di Midtrans` | 400 / 404 | `transactions/service.ts`, `clients/midtrans.ts` |
| 18 | Uang tunai kurang dari total | `Uang diterima kurang Rp<jumlah>` | 400 | `transactions/validation.ts` |
| 19 | Refund tanpa alasan / terlalu panjang | `Alasan pembatalan wajib diisi` / `Alasan maksimal 200 karakter` | 400 | `transactions/validation.ts` |
| 20 | Refund yang belum atau tidak lunas | `Hanya transaksi lunas yang bisa dibatalkan` | 409 | `transactions/service.ts` |
| 21 | Shift bukan milik kasir ini / sudah ditutup | `Kasir yang dibuka tidak ditemukan` (404) / `Kasir sudah ditutup. Buka kasir lagi sebelum menjual` (409) | 404 / 409 | `cashier-shifts/service.ts` |
| 23 | `is_sellable` bukan benar atau salah | `Pilih barangnya masih bisa dijual atau tidak` | 400 | `transactions/validation.ts` |
| 22 | Refund tanpa menjawab sudah dibuat atau belum | `Pilih dulu pesanannya sudah dibuat atau belum` | 400 | `material-uses/service.ts` |

## Respons

`Transaksi berhasil dicatat` (201), `Berhasil mengambil data transaksi` (+ ringkasan), `Berhasil mengambil detail transaksi`,
`Status pembayaran diperbarui`, `Pelanggan sudah membayar` (batal ditolak karena uangnya sudah masuk).

## Data yang dicek

`transactions`, `transaction_items`, `products` (`stock`), `inventories` (`remaining_stock`), `material_uses`, `promos`, `payment_methods`, `payment_gateways`, `companies` (`tax_rate`), `cashier_shifts`.

```relasi
Kasir | membuka | /kasir
Riwayat Transaksi | membuka | /riwayat-transaksi
Kasir | memanggil | POST /api/transactions
Riwayat Transaksi | memanggil | GET /api/transactions
Riwayat Transaksi | memanggil | POST /api/transactions/{id}/refund
Kasir | membutuhkan | Metode Pembayaran
QRIS | membutuhkan | Midtrans
Transaksi | berisi | Produk terjual
```
