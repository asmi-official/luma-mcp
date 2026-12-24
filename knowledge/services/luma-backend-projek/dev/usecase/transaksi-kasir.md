# Transaksi Kasir — luma-backend-projek

## Ringkas

Menu **Kasir** menyimpan setiap penjualan sebagai transaksi: cabang, kasir, produk dan harganya saat itu, metode bayar,
PPN 10%, dan total. **Tunai** langsung **Lunas**. **QRIS** berstatus **Menunggu** sampai Midtrans memastikan uangnya
diterima. Stok produk berkurang saat transaksi Lunas. Semua transaksi tampil di **Riwayat Transaksi**.

## Untuk user

**Kasir** (`/kasir`): pilih produk, atur jumlahnya, lalu bayar dengan **Tunai** atau **QRIS**. Hanya metode yang aktif
di **Metode Pembayaran** yang bisa dipilih. Harga promo dipakai otomatis selama promonya berjalan.

**Riwayat Transaksi** (`/riwayat-transaksi`): cari nomor transaksi, produk, atau kasir; saring periode, status, metode,
dan cabang; buka detail untuk mencetak struk atau **Cek Status Pembayaran**.

| Status di layar | Arti |
|---|---|
| Lunas | Uang sudah diterima, stok sudah berkurang |
| Menunggu | QRIS sudah dibuat, belum dibayar |
| Dibatalkan | Tidak jadi dibayar, atau lewat batas waktunya |
| Refund | Uang dikembalikan penuh (tombolnya belum ada di aplikasi) |

- "Harga atau promo baru saja berubah. Periksa totalnya lalu coba lagi.": harga di layar sudah lama; ulangi.
- "Pembayaran dibatalkan: Stok ... tersisa ...": kurangi jumlahnya, atau tambah stok produknya.
- Karyawan butuh menu **Kasir** di role-nya, dan hanya melihat cabang yang diberikan kepadanya.
- Stok bahan di **Inventory** belum berkurang otomatis dari penjualan.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Bayar | `POST /api/transactions` | `transactions/service.ts` `createTransactionService` |
| Daftar + ringkasan | `GET /api/transactions` | `getAllTransactionsService` |
| Detail | `GET /api/transactions/{id}` | `getTransactionByIdService` |
| Cek status pembayaran | `POST /api/transactions/{id}/check-payment` | `checkPaymentService` |
| Batalkan pembayaran | `POST /api/transactions/{id}/cancel-payment` | `checkPaymentService` (`cancel`) |
| Pemberitahuan Midtrans | `POST /api/transactions/{id}/midtrans-callback` | `midtransCallbackService` |

Worker mengecek transaksi yang masih Menunggu setiap menit.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `items[]` (`product_id`, `quantity`) | Ya | 1 sampai 200 produk, tidak boleh produk yang sama dua kali |
| `payment_method` | Ya | `TUNAI`, `QRIS`, `VA`, `E-WALLET`. Layar Kasir hanya memakai dua yang pertama |
| `total` | Ya | Total di layar; dibandingkan dengan hitungan server |
| `company_id` | Tidak | Cabang tempat menjual |

## Alur

1. Usaha dan cabang diturunkan dari akun; metode bayar harus aktif.
2. Harga, promo, dan stok dibaca dari server. Nama, harga normal, harga bayar, dan harga modal disalin ke transaksi.
3. `subtotal` = harga setelah promo x jumlah; `tax` = 10% dari subtotal; `total` = subtotal + tax.
4. Tunai: disimpan Lunas dan stok langsung berkurang. Lainnya: QR, nomor VA, atau tagihan dibuat di Midtrans, lalu
   disimpan Menunggu.
5. Status Lunas selalu dibaca dari Midtrans. Bila stok ternyata kurang saat uangnya masuk, transaksi tetap Lunas dan
   kekurangannya ditulis di keterangan.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Tanpa produk | `Validasi gagal` + `Produk wajib diisi minimal 1` | 400 | `transactions/validation.ts` |
| 2 | Produk dobel | `Produk yang sama tidak boleh dua kali` | 400 | idem |
| 3 | Jumlah bukan bilangan bulat positif | `Jumlah harus bilangan bulat lebih dari 0` | 400 | idem |
| 4 | Metode tidak dikenal | `Metode pembayaran harus TUNAI, QRIS, VA, atau E-WALLET` | 400 | idem |
| 5 | Produk tidak ada di cabang | `Ada produk yang tidak ditemukan di cabang ini` | 404 | `transactions/service.ts` |
| 6 | Produk nonaktif atau stok kurang | `Pembayaran dibatalkan: ...` | 409 | idem |
| 7 | Total berbeda dari hitungan server | `Harga atau promo baru saja berubah. Periksa totalnya lalu coba lagi.` | 409 | idem |
| 8 | Transaksi usaha atau cabang lain | `Transaksi tidak ditemukan` | 404 | idem |

## Data yang dicek

`transactions`, `transaction_items`, `products` (`stock`), `promos`, `payment_methods`, `payment_gateways`.

```relasi
Kasir | membuka | /kasir
Riwayat Transaksi | membuka | /riwayat-transaksi
Kasir | memanggil | POST /api/transactions
Riwayat Transaksi | memanggil | GET /api/transactions
Kasir | membutuhkan | Metode Pembayaran
QRIS | membutuhkan | Midtrans
Transaksi | berisi | Produk terjual
```
