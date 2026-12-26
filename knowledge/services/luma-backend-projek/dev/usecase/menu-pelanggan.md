# Menu pelanggan dari QR code — luma-backend-projek

## Ringkas

Pelanggan memindai QR code cabang dan melihat menu cabang itu di HP, tanpa login. Pelanggan memilih produk dan
jumlah porsinya, lalu menunjukkan daftarnya ke kasir untuk memesan dan membayar.

## Untuk user

- Ambil QR code-nya di **Cabang**: menu titik tiga, **QR Code Menu**, **Unduh Gambar**, lalu cetak.
- Yang tampil: nama cabang, alamat, jam operasional, dan semua produk **Aktif** cabang itu per kategori, dengan foto, deskripsi, dan harga.
  Pelanggan bisa mencari dan memilih kategori.
- **Tambah** memasukkan produk ke pesanan, lalu tombol kurang dan tambah mengatur porsinya (paling banyak 99 per produk). Menekan
  foto atau nama produk membuka **Detail Menu** dengan deskripsi lengkap.
- **Lihat Pesanan** di bawah layar membuka **Pesanan Saya**: porsi per produk, subtotal, hemat dari promo, pajak, dan total.
  Pesanannya belum masuk ke Luma: kasir tetap memasukkannya di menu **Kasir**.
- Harga promo yang sedang berjalan langsung terpakai, sama dengan harga di Kasir. Harga belum termasuk pajak; kalau cabangnya memakai
  pajak, persennya tertulis di bawah menu.
- Produk yang stoknya 0 tetap tampil dengan tanda **Habis**. Supaya tidak tampil sama sekali, nonaktifkan produknya di menu **Produk**.
- Perubahan produk, harga, dan promo langsung terlihat saat halamannya dibuka lagi. QR code tidak perlu dicetak ulang.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buka menu | `GET /api/customer-menus/{company_id}` | `customer-menu/service.ts` `getCustomerMenuService` |

Tanpa login: siapa pun yang punya link-nya bisa membuka.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `company_id` | Ya | id cabang (uuid) di alamat | ada di dalam QR code |

## Alur

1. Cari cabangnya.
2. Ambil produk aktif cabang itu, urut kategori lalu nama.
3. Hitung harga promo yang sedang aktif dengan aturan Kasir.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Cabang tidak ada, sudah dihapus, atau id salah | `Menu tidak ditemukan` | 404 | `customer-menu/service.ts` |

## Aturan bisnis

- Yang dikirim hanya data untuk pelanggan. Jumlah stok, harga modal, dan SKU tidak ikut.
- Pilihan pelanggan hanya tersimpan di tab browser-nya: tetap ada saat halaman dimuat ulang, hilang saat tab ditutup.
- Tidak ada tabel sendiri: datanya dari cabang (`companies`), `products`, dan `promos`.

## Kasus

- **QR code tidak dikenal**: layar menulis "Menu tidak ditemukan". Cetak ulang QR code dari menu **Cabang**.
- **Produk habis sesudah dipilih**: saat menu dimuat ulang, produknya keluar dari pesanan.
- **Belum ada produk aktif**: layar menulis "Menu belum diisi".
- **Internet pelanggan putus**: layar menulis "Menu gagal dimuat" dengan tombol **Coba Lagi**.
