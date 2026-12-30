# Menu dan pesanan pelanggan dari QR code — luma-backend-projek

## Ringkas

Pelanggan memindai QR code cabang, melihat menunya di HP tanpa login, memilih produk dan porsinya, lalu memesan dan membayar
dengan **QRIS**, **Virtual Account**, atau **E-Wallet**. Pesanannya masuk ke **Riwayat Transaksi**, dan pelanggan mendapat invoice
dengan link bukti. **Tunai tidak ada di sini**: pelanggan menunjukkan daftar pesanannya ke kasir.

## Untuk user

**Menyiapkan**
- Ambil QR code-nya di **Cabang**: menu titik tiga, **QR Code Menu**, **Unduh Gambar**, lalu cetak.
- Metode bayar yang tampil adalah yang aktif di **Metode Pembayaran** dan lewat Midtrans. Kalau Midtrans belum terhubung atau semuanya
  nonaktif, pelanggan hanya bisa melihat menu dan memesan di kasir.
- Hubungkan WhatsApp usaha di **Metode Pembayaran** (lihat `whatsapp-invoice`), supaya struk PDF terkirim otomatis ke pelanggan.

**Yang dilihat pelanggan**
- Nama cabang, alamat, jam operasional, dan semua produk **Aktif** per kategori, dengan foto, deskripsi, dan harga promo yang berjalan.
  Produk yang stoknya 0, atau yang bahannya habis, bertanda **Habis**. Produk nonaktif tidak tampil. Menekan foto membuka **Detail Menu**.
- Produk yang sedang promo punya label di fotonya: **Diskon 20%**, **Diskon Rp 5.000**, atau **Harga Spesial**. Tombol **Promo** menyaring
  produk itu saja, dan **Detail Menu** menulis nama serta masa berlaku promonya. Promonya diatur di **Event & Promo** (`promo-kelola`).
- **Tambah** memasukkan produk ke pesanan (paling banyak 99 porsi per produk). **Lihat Pesanan** membuka **Pesanan Saya**: subtotal,
  hemat dari promo, pajak, dan total.
- **Lanjut Pesan**: isi **Nama**, **Nomor WhatsApp**, dan **Metode Pembayaran**, lalu **Pesan dan Bayar**.
- Halaman pesanan (`/pesanan/{id}`) menampilkan **No. Pesanan** (4 huruf atau angka terakhir No. Invoice), QR, nomor VA, atau tombol
  **Buka Aplikasi untuk Bayar**, lalu berubah sendiri menjadi **Pembayaran berhasil**. Link-nya menjadi bukti pesanan.

- Cabang berjenis **Keduanya** menampilkan pilihan **Eceran** dan **Partai**; Partai membuka toko online (`toko-online`). QR code cabang
  **Supply Chain** langsung membuka toko itu, karena cabangnya tidak menjual eceran.

**Yang dilihat usaha**
- Pesanan yang sudah lunas masuk antrean **Order Customer** (`order-customer`) sampai ditandai **Sudah Dikirim**.
- Pesanan ada di **Riwayat Transaksi** dengan asal **Pesanan QR Menu**, nama, dan nomor WhatsApp pelanggan. Bisa dicari dengan
  ketiganya: nama, nomor WhatsApp, atau nomor pesanan.
- Notifikasi **Pembayaran berhasil** muncul saat pesanannya lunas.
- Kalau WhatsApp usaha sudah terhubung (lihat `whatsapp-invoice`), struk PDF terkirim otomatis ke pelanggan begitu lunas.
- **Kirim ke WA** di detail transaksi hanya muncul kalau pengiriman otomatisnya gagal: membuka WhatsApp di perangkat itu dengan pesan siap kirim.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buka menu | `GET /api/customer-menus/{company_id}` | `customer-menu/service.ts` `getCustomerMenuService` |
| Pesan dan Bayar | `POST /api/customer-orders` | `customer-orders/service.ts` `createCustomerOrderService` |
| Buka pesanan atau invoice | `GET /api/customer-orders/{id}` | `getCustomerOrderService` |

Semuanya tanpa login: siapa pun yang punya link-nya bisa membuka.

## Input pesanan

| Field | Wajib | Aturan |
|---|---|---|
| `company_id` | Ya | id cabang dari QR code |
| `customer_name` | Ya | 1 sampai 100 karakter |
| `customer_phone` | Ya | nomor HP Indonesia, disimpan sebagai 08xx |
| `payment_method` | Ya | `QRIS`, `VA`, atau `E-WALLET` |
| `bank` / `ewallet` | Untuk VA / E-Wallet | sama dengan `transaksi-kasir` |
| `phone` | Tidak | nomor OVO kalau berbeda dari `customer_phone` |
| `items[]`, `total` | Ya | produk dan jumlahnya, dan total yang dilihat pelanggan |

## Alur

1. Isian diperiksa, lalu harga, promo, pajak, dan stok dihitung ulang dari server dengan aturan Kasir.
2. Pembayaran diminta ke Midtrans, dan transaksinya disimpan **Menunggu** dengan asal `QR MENU`.
3. Midtrans memberi tahu saat dibayar: statusnya **Lunas**, stok produk (atau bahannya, untuk produk Dibuat saat dipesan) berkurang, dan notifikasi dikirim. Sesudah itu invoice
   dikirim ke WhatsApp pelanggan kalau WhatsApp usaha terhubung.
4. Kalau lewat batas waktu, statusnya **Dibatalkan** dan pelanggan memesan ulang dari menu.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Cabang tidak ada, sudah dihapus, atau id salah | `Menu tidak ditemukan` | 404 | `customer-menu/service.ts` |
| 2 | Nama kosong | `Nama wajib diisi` | 400 | `customer-orders/service.ts` |
| 3 | Nomor WhatsApp salah | `Nomor WhatsApp wajib diisi, mis. 081234567890` | 400 | `transactions/validation.ts` |
| 4 | Memilih tunai | `Bayar tunai langsung di kasir` | 400 | `customer-orders/service.ts` |
| 5 | Lebih dari 5 pesanan per menit dari satu nomor, atau 60 per cabang | `Terlalu banyak pesanan. Coba lagi dalam %s detik.` | 429 | `customer-orders/service.ts` |
| 6 | Link pesanan salah, atau transaksi Kasir | `Pesanan tidak ditemukan` | 404 | `customer-orders/service.ts` |

Harga berubah, stok kurang, metode nonaktif, dan penolakan Midtrans memakai pesan yang sama dengan `transaksi-kasir`.

## Aturan bisnis

- Yang dikirim ke pelanggan hanya data untuknya. Harga modal, SKU, dan data pemilik tidak ikut, dan nomor HP di invoice disamarkan.
- Pilihan sebelum dipesan hanya tersimpan di tab browser pelanggan.
- Tidak ada tabel sendiri: pesanan disimpan di `transactions` (`customer_name`, `customer_phone`).
- Pembayaran lewat Midtrans Sandbox bertanda tes: tidak memotong stok dan tidak dihitung sebagai penjualan.

## Kasus

- **QR code tidak dikenal**: layar menulis "Menu tidak ditemukan". Cetak ulang QR code dari menu **Cabang**.
- **Belum ada produk aktif**, atau **Jenis Usaha** cabangnya **Supply Chain**: layar menulis "Menu belum diisi".
- **Internet pelanggan putus**: tombol **Coba Lagi**.
- **Pelanggan komplain sudah bayar**: minta link atau No. Pesanan-nya, cari di **Riwayat Transaksi**, lalu lihat status dan bukti Midtrans.
- **Stok habis saat pelanggan sedang membayar**: tetap Lunas, dan notifikasinya menyebut stok yang kurang.
