# Order Customer: antrean pesanan dari menu QR — luma-backend-projek

## Ringkas

Menu **Order Customer** menampilkan pesanan dari menu QR (`menu-pelanggan`) yang sudah **Lunas** dan masih harus dibuat atau
dikirim. Setelah sampai ke pelanggan, pesanannya ditandai **Sudah Dikirim** dan pindah ke **History**.

## Untuk user

**Menyelesaikan pesanan**
1. Buka **Order Customer**, tab **Belum Dikirim**. Angka merah di tab itu adalah jumlah pesanan yang menunggu.
2. Kerjakan dari yang paling atas: urutannya menurut **jam lunas**, yang paling lama dulu. Pesanan baru muncul sendiri di bawah.
3. Kartunya berisi nomor pesanan, nama pelanggan, semua item, dan lama menunggu (merah mulai 15 menit).
4. Setelah pesanan sampai, tekan **Sudah Dikirim**.

**Hal lain**
- Salah tekan: buka **History**, lalu tekan tombol panah. Pesanannya kembali ke urutan semula.
- Tombol WhatsApp di kartu membuka chat ke nomor yang diisi pelanggan saat memesan.
- **History** berisi pesanan yang sudah dikirim dan yang di-refund, yang terbaru di atas.
- Pesanan yang belum dibayar tidak tampil di sini, supaya tidak telanjur dibuat. Melihatnya di **Riwayat Transaksi**.
- Karyawan melihat menu ini setelah Owner menyalakannya di **Role Pengguna**.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Tab **Belum Dikirim** dan **History** | `GET /api/transactions/customer-orders` | `transactions/service.ts` `getCustomerOrdersService` |
| **Sudah Dikirim**, tombol panah | `POST /api/transactions/:id/delivery` | `setOrderDeliveredService` |

Keduanya butuh menu `Order Customer`. Menu `Kasir` atau `Riwayat Transaksi` saja tidak cukup.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `order_state` | Ya | `open` (lunas, belum dikirim) atau `done` (sudah dikirim atau refund) |
| `company_id` | Tidak | satu cabang; kosong = semua cabang yang boleh dikelola |
| `search` | Tidak | nomor transaksi, produk, nama, atau nomor WhatsApp pelanggan |
| `delivered` | Ya, untuk `delivery` | `true` = sudah dikirim, `false` = kembalikan ke antrean |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | `order_state` salah | `Status pesanan harus open atau done` | 400 |
| 2 | `delivered` bukan true/false | `Status pengiriman wajib diisi` | 400 |
| 3 | Transaksi Kasir, bukan pesanan menu QR | `Pesanan tidak ditemukan` | 404 |
| 4 | Transaksi tidak ada, atau milik usaha atau cabang lain | `Transaksi tidak ditemukan` | 404 |
| 5 | Belum lunas, dibatalkan, atau refund | `Hanya pesanan lunas yang bisa ditandai` | 409 |

## Aturan bisnis

- Waktu dikirim disimpan di `transactions.delivered_at`; kosong = masih di antrean. Status pembayarannya tidak berubah.
- Dua orang menekan **Sudah Dikirim** bersamaan: jam yang pertama yang dipakai.
- Pesanan yang sudah lunas sebelum menu ini ada dianggap sudah dikirim pada jam lunasnya.
- Pesanan tes (Midtrans Sandbox) juga tampil, bertanda **Tes**.

## Kasus

- **Pelanggan bilang sudah pesan, tetapi tidak ada di sini**: pembayarannya belum masuk. Cari di **Riwayat Transaksi**, lalu **Cek Pembayaran**.
- **Item habis**: chat pelanggan lewat tombol WhatsApp. Kalau dibatalkan, buka detailnya dan pakai **Batalkan Transaksi** (butuh menu
  **Riwayat Transaksi**); pesanannya pindah ke **History** sebagai **Refund**.
