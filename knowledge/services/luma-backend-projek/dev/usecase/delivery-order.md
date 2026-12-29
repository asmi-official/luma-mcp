# Delivery Order (DO): surat jalan dan bukti terima — luma-backend-projek

## Ringkas

**Delivery Order (DO)** mencatat satu pengiriman dari satu Sales Order yang sudah lunas (`sales-order`). Satu SO boleh punya
beberapa DO kalau dikirim bertahap. DO selesai setelah foto surat jalan yang ditandatangani customer diunggah, dan SO-nya
menjadi **Sudah Dikirim** sendiri setelah semua barangnya diterima.

## Untuk user

**Membuat DO**
1. Buka **Sales Order**, tab **Dikerjakan**, lalu buka pesanannya.
2. Tekan **Buat DO** (atau **Buat DO untuk Sisanya** kalau sebagian sudah dikirim).
3. Jumlahnya sudah terisi semua sisanya. Kurangi kalau dikirim bertahap; 0 berarti produk itu belum ikut.
4. Periksa **Alamat Kirim** dan **Nama Penerima** (terisi dari SO, bisa diganti). **Nama Pengirim** boleh kosong.
5. Tekan **Buat dan Unduh PDF**. Cetak surat jalannya dan bawa bersama barangnya. PDF-nya bisa diunduh lagi lewat **Unduh Surat Jalan**.

**Menyelesaikan DO**
1. Minta penerima menandatangani surat jalan, lalu foto.
2. Di kartu DO-nya, tekan **Unggah Foto Tanda Tangan**, periksa fotonya, lalu **Ya, DO Selesai**.

**Hal lain**
- Surat jalan tidak memuat harga. Isinya nomor DO, nomor SO, nomor PO customer, alamat, produk dan jumlah, catatan penerima, dan kolom tanda tangan.
- Salah isi atau tidak jadi dikirim: **Batalkan DO** sebelum fotonya diunggah. Jumlahnya kembali menjadi sisa SO.
- DO yang sudah selesai tidak bisa dibatalkan, dan fotonya tidak bisa diganti.
- Customer melihat nomor DO, produk, jumlah, dan statusnya di link invoice dan di toko online. Nama, alamat, dan fotonya tidak ditampilkan di sana.
- Stok produk tidak berubah karena DO.
- Belum ada: retur barang.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| **Buat dan Unduh PDF** | `POST /api/sales-orders/{id}/deliveries` | `delivery-orders/service.ts` `createDeliveryOrderService` |
| **Unduh Surat Jalan** | `GET /api/sales-orders/{id}/deliveries/{deliveryId}/note` | `delivery-orders/note.ts` |
| **Unggah Foto Tanda Tangan** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt` | `delivery-orders/service.ts` `receiveDeliveryOrderService` |
| **Batalkan DO** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/cancel` | `delivery-orders/service.ts` `cancelDeliveryOrderService` |

Semuanya butuh menu `Sales Order`. Daftar DO ikut di detail SO (`deliveries`).

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `items` | Ya | `item_id` (id produk di SO) dan `quantity`; bilangan bulat, minimal satu produk lebih dari 0 |
| `address` | Ya | maks. 500 karakter |
| `recipient_name` | Ya | maks. 100 karakter |
| `sender_name` | Tidak | maks. 100 karakter |
| `photo` | Ya, untuk menyelesaikan | JPG, PNG, WEBP, atau PDF; maks. 10 MB |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Semua jumlah 0 | `Isi jumlah yang dikirim minimal untuk 1 produk` | 400 |
| 2 | Melebihi sisa yang belum dikirim | `{produk} tinggal {jumlah} {satuan} yang belum dikirim` | 409 |
| 3 | SO belum lunas, sudah selesai dikirim, atau dibatalkan | `DO hanya bisa dibuat untuk Sales Order yang sudah lunas dan belum selesai dikirim` | 409 |
| 4 | Alamat atau penerima kosong | `Alamat kirim wajib diisi`, `Nama penerima wajib diisi` | 400 |
| 5 | File foto salah | `Foto surat jalan harus berupa JPG, PNG, WEBP, atau PDF` | 400 |
| 6 | Foto lebih dari 10 MB | `Ukuran foto maksimal 10 MB` | 400 |
| 7 | DO sudah selesai atau dibatalkan | `DO ini sudah selesai`, `DO ini sudah dibatalkan` | 409 |
| 8 | DO bukan milik SO itu | `DO tidak ditemukan` | 404 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `shipping` | Dalam Pengiriman | `received` atau `cancelled` |
| `received` | Selesai | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **Dikirim bertahap**: 300 dari 500 dikirim dulu, sisanya 200 dengan DO berikutnya. SO tetap di **Dikerjakan** sampai semuanya diterima.
- **Semua sudah dibuatkan DO tetapi SO masih Dikerjakan**: masih ada DO yang belum punya foto tanda tangan.
- **Dua orang membuat DO untuk sisa yang sama**: hanya yang pertama berhasil.

```relasi
Sales Order | lalu | Delivery Order
Delivery Order | membutuhkan | foto surat jalan yang ditandatangani
Delivery Order | sama dengan | surat jalan
DO hanya bisa dibuat untuk Sales Order yang sudah lunas dan belum selesai dikirim | muncul saat | Sales Order belum lunas
```
