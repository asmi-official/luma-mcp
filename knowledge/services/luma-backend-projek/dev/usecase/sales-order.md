# Sales Order: supplier menjawab pesanan partai — luma-backend-projek

## Ringkas

Menu **Sales Order** menampilkan pesanan partai dari toko online (`toko-online`). Supplier menerima atau menolaknya, dan pembeli
melihat jawabannya di halaman **Pesanan**.

## Untuk user

1. Buka **Sales Order**, tab **Menunggu**. Angka merah adalah jumlah yang belum dijawab. Pesanan baru muncul sendiri.
2. Pilih pesanannya untuk melihat produk, total, alamat kirim, nomor PO pembeli, dan catatan.
3. **Chat WhatsApp Pembeli** kalau ada yang perlu ditanyakan.
4. **Terima Pesanan** kalau sanggup, atau **Tolak** dengan alasan. Alasan dibaca pembeli.

**Hal lain**
- **Perkiraan siap** = tanggal diterima ditambah lama pengerjaan produk yang paling lama. Kosong kalau ada produk tanpa lama pengerjaan.
- Jawaban tidak bisa diubah lagi.
- **Link Toko** berisi alamat toko untuk dikirim ke pelanggan.
- Karyawan melihat menu ini setelah Owner menyalakannya di **Role Pengguna**, dan hanya SO cabang yang boleh ia kelola.
- Belum ada: pembayaran (DP, tempo), pengiriman bertahap, dan pemotongan stok dari SO.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/sales-orders` | `sales-orders/service.ts` `getSalesOrdersService` |
| Detail | `GET /api/sales-orders/{id}` | `getSalesOrderService` |
| **Terima Pesanan** | `POST /api/sales-orders/{id}/confirm` | `confirmSalesOrderService` |
| **Tolak** | `POST /api/sales-orders/{id}/reject` | `rejectSalesOrderService` |

Semuanya butuh menu `Sales Order`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `status` | Tidak | `waiting`, `confirmed`, atau `rejected` |
| `company_id` | Tidak | satu cabang; kosong = semua cabang yang boleh dikelola |
| `search` | Tidak | nomor SO, nama pembeli, atau nomor PO |
| `reason` | Ya, untuk `reject` | maks. 200 karakter |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | SO tidak ada, atau milik usaha atau cabang lain | `Pesanan tidak ditemukan` | 404 |
| 2 | Alasan kosong | `Alasan penolakan wajib diisi` | 400 |
| 3 | Sudah dijawab | `Pesanan ini sudah diterima` / `Pesanan ini sudah ditolak` | 409 |
| 4 | `status` salah | `Status harus salah satu dari: waiting, confirmed, rejected` | 400 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `waiting` | Menunggu | `confirmed` atau `rejected` |
| `confirmed` | Diterima | — |
| `rejected` | Ditolak | — |

## Kasus

- **Pesanan ini sudah diterima**: karyawan lain sudah menjawabnya. Muat ulang halamannya.
- **Telanjur menolak**: minta pembeli memesan lagi dari toko.

```relasi
Transaksi | berisi | Sales Order
Sales Order | diatur di | Role Pengguna
Pesanan ini sudah diterima | muncul saat | Sales Order sudah dijawab
```
