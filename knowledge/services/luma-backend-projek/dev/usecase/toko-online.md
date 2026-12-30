# Toko online partai: pembeli memesan ke supplier — luma-backend-projek

## Ringkas

Usaha dengan cabang berjenis **Supply Chain** atau **Keduanya** punya satu **toko online** berisi produk partai semua cabang itu.
Siapa pun yang punya link-nya bisa melihat produk dan harganya. Untuk memesan, pembeli masuk dengan akun. Pesanannya menjadi
**Sales Order (SO)** di supplier (`sales-order`).

## Untuk user

**Menyiapkan toko (supplier)**
1. Di **Cabang**, pilih jenis usaha **Supply Chain** atau **Keduanya**.
2. Di **Produk**, isi **Harga partai**, **Minimal order**, dan **Lama pengerjaan**. Produk tampil kalau statusnya **Aktif** dan harga partainya terisi.
3. Di **Sales Order**, tekan **Link Toko** lalu **Salin**, dan kirim ke pelanggan. QR code dari menu **Cabang** juga bisa dipakai:
   cabang **Supply Chain** langsung membuka toko, cabang **Keduanya** menampilkan pilihan **Eceran** dan **Partai**.

**Memesan (pembeli)**
1. Buka link toko, cari produk, lalu tekan **+**. Jumlahnya langsung sebesar minimal order dan bisa ditambah.
   Produk yang dijual per karton punya isian sendiri untuk karton dan satuan lepas, masing-masing dengan harganya. Kalau satuan lepasnya sudah cukup
   untuk satu karton dan lebih murah begitu, muncul saran **Jadikan karton**.
   Produk yang sedang promo punya label di fotonya, dan tombol **Promo** menyaring produk itu saja. Syarat promonya ada di detail produk.
   Kalau promonya berlimit, sisanya tertulis, misalnya "Tinggal 20 botol gratis". Siapa yang memesan duluan dan memenuhi syarat, dia yang dapat.
2. **Lihat Keranjang**: promo yang cocok terpasang sendiri, atau tertulis berapa lagi yang perlu ditambah supaya dapat promo. Lalu **Lanjut Pesan**. Yang belum punya akun mengisi nama, nomor WhatsApp, email, dan password. Akun Luma
   yang sudah ada juga bisa dipakai. Isi keranjang tetap tersimpan.
3. Isi **Nama Usaha**, **Nama Penerima**, **Nomor WhatsApp**, **Alamat Pengiriman**, dan bila perlu **Nomor PO** dan **Catatan**, lalu **Kirim
   Pesanan**. Pesanan berikutnya sudah terisi dengan data terakhir.
4. Setelah diterima supplier, invoice berisi link bayar masuk ke WhatsApp. Bayar penuh dari link itu atau dari tombol di detail pesanan.
5. Pantau di **Pesanan**: **Menunggu**, **Belum Dibayar**, **Menunggu Dicek** (bukti transfer), **Lunas, Dikerjakan** (dengan perkiraan siap),
   **Dikirim Sebagian**, **Dalam Pengiriman**, **Barang Diterima** (belum lunas), **Selesai**, **Ditolak**, atau **Dibatalkan** (dengan alasannya).

**Hal lain**
- Produk dari beberapa cabang menjadi beberapa SO, satu per cabang.
- Promo yang tampil adalah promo supplier yang sedang berlaku untuk semua customer (`promo-supplier`). Supplier melihat potongannya di
  **Sales Order** sebelum menekan **Terima Pesanan**.
- Customer yang kesulitan memesan sendiri bisa dibuatkan lewat **Buat SO** (`sales-order`).
- Pembayarannya penuh, tanpa DP dan tempo (`sales-order`). Total belum termasuk pajak.
- **Beranda** pembeli berisi pesanan terbaru dan **Supplier langganan**, yaitu supplier yang pernah dipesan. Pencarian supplier baru belum ada.
- Beli eceran lewat menu QR tetap tanpa akun (`menu-pelanggan`).

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buka toko | `GET /api/shops/{id}` (tanpa login) | `shops/service.ts` `getShopService` |
| Promo untuk isi keranjang | `POST /api/shops/{id}/promos` (tanpa login) | `trade-promos/shop.ts` `describeCartPromos` |
| Daftar pembeli | `POST /api/users/register` dengan `role` `Pembeli` | `users/service.ts` |
| Kirim Pesanan | `POST /api/buyer-orders` | `sales-orders/service.ts` `createSalesOrdersService` |
| Pesanan | `GET /api/buyer-orders` | `getBuyerOrdersService` |
| Detail Pesanan | `GET /api/buyer-orders/{id}` | `getBuyerOrderService` |
| Supplier langganan | `GET /api/buyer-orders/suppliers` | `getBuyerSuppliersService` |

## Input pesanan

| Field | Wajib | Aturan |
|---|---|---|
| `shop_id` | Ya | id company Pusat supplier |
| `buyer_name` | Ya | maks. 150 karakter |
| `contact_name` | Ya | maks. 100 karakter |
| `contact_phone` | Ya | nomor HP Indonesia, disimpan sebagai 08xx |
| `address` | Ya | maks. 500 karakter |
| `customer_po_no` | Tidak | maks. 100 karakter |
| `note` | Tidak | maks. 500 karakter |
| `items[]`, `total` | Ya | produk dengan `quantity` (satuan lepas) dan/atau `packs` (satuan besar, bersama `pack_size` yang dilihat pembeli), dan total yang dilihat pembeli |

## Alur

1. Isian diperiksa, lalu harga partai, minimal order, dan produknya dibaca ulang dari server.
2. Keranjang dipecah per cabang. Setiap SO mendapat nomor `SO/<tahun>/<kode usaha>/<urut>` dan status **Menunggu**.
3. Karton dan satuan lepas dari produk yang sama menjadi dua baris di SO. Nama produk, satuan, isi karton, harga, dan lama pengerjaan disalin ke SO, jadi tidak berubah saat produknya diedit.
4. Setiap SO memakai satu promo yang paling hemat, dihitung ulang di server. Limitnya langsung terpakai, dan kembali kalau pesanannya ditolak atau dibatalkan. Sesudah diterima, pesanan yang harus lunas dulu memegang jatahnya 24 jam (`promo-supplier`).
5. Supplier mendapat notifikasi **Pesanan partai baru** untuk setiap SO.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Toko tidak ada, atau tidak ada cabang Supply Chain / Keduanya | `Toko tidak ditemukan` | 404 |
| 2 | Isian wajib kosong | `Nama usaha wajib diisi`, `Nama penerima wajib diisi`, `Alamat pengiriman wajib diisi` | 400 |
| 3 | Isian terlalu panjang | `<Isian> maksimal <n> karakter` | 400 |
| 4 | Jumlah di bawah minimal | `Jumlahnya kurang dari minimal order: <produk> minimal <n> <satuan>` | 409 |
| 10 | Isi karton baru diganti supplier | `Isi {satuan besar} {produk} baru saja berubah menjadi {isi} {satuan}. Muat ulang toko lalu periksa keranjangnya.` | 409 |
| 11 | Memesan satuan yang tidak dijual | `{produk} hanya dijual per {satuan besar}. Muat ulang toko lalu periksa keranjangnya.`, `{produk} sekarang hanya dijual per {satuan}. Muat ulang toko lalu periksa keranjangnya.` | 409 |
| 5 | Produk dihapus, dinonaktifkan, atau harga partainya dikosongkan | `Ada produk yang sudah tidak dijual. Muat ulang toko lalu periksa keranjangnya.` | 409 |
| 6 | Total berbeda dari server | `Harga baru saja berubah. Muat ulang toko lalu periksa totalnya.` | 409 |
| 7 | Lebih dari 5 pesanan per menit | `Terlalu banyak pesanan. Coba lagi dalam <n> detik.` | 429 |
| 8 | Total sangat besar | `Total pesanan terlalu besar` | 409 |
| 9 | Pesanan tidak ada, atau milik akun lain | `Pesanan tidak ditemukan` | 404 |

## Aturan bisnis

- Akun pembeli ada di tabel `users` dengan `type_user` `pembeli`, tanpa usaha dan tanpa menu. Membuka Dashboard mengarahkannya ke **Beranda** toko.
- Satu akun bisa memesan ke banyak supplier. Owner usaha lain memesan dengan akun Luma-nya sendiri.
- Kalau limit promonya atau jatah pembelinya tinggal sedikit, potongannya sebatas sisanya. Kalau jatahnya habis, keranjang menulis **Jatah ... Anda sudah terpakai** dan memakai harga normal. Promo yang sudah terpasang tetap berlaku walau masa promonya habis
  saat pesanan menunggu diterima.
- Harga modal, jumlah stok, nama supplier yang menanggung promo, dan data pemilik tidak pernah dikirim ke toko.
- Stok tidak dipotong saat memesan, dan pesanan tetap bisa masuk walau stoknya belum ada. Produk nonaktif tidak tampil.

## Kasus

- **Toko tidak ditemukan**: periksa jenis usaha cabangnya di **Cabang**.
- **Produk tidak muncul di toko**: isi **Harga partai** (atau harga per karton) dan pastikan statusnya **Aktif**.
- **Promo tidak tampil di toko**: periksa di **Debit & Credit Note** apakah promonya berlaku hari ini, limitnya masih ada, dan tidak khusus customer tertentu.
- **Pembeli tidak melihat pesanannya**: masuk dengan akun yang dipakai memesan.

```relasi
Toko online | lalu | Sales Order
Toko online | diatur di | Cabang
Toko online | membutuhkan | Harga partai
Toko online | membaca dari | Promo supplier
luma-backend-projek/usecase/toko-online | menghasilkan | Sales Order
Jumlahnya kurang dari minimal order | muncul saat | Jumlah di bawah minimal order produk
Toko tidak ditemukan | muncul saat | Tidak ada cabang Supply Chain atau Keduanya
```
