# Return penjualan: barang pengganti atau uang kembali — luma-backend-projek

## Ringkas

**Return** mencatat barang rusak dari satu Delivery Order (DO) yang sudah diterima customer (`delivery-order`).
Penyelesaiannya tergantung kesepakatan dengan customer: **Barang Pengganti** (DO baru tanpa tagihan) atau **Uang Kembali**
(jumlah dan bukti transfer dicatat, lalu penjualan di laporan berkurang). Return ke supplier dari Purchase Order ada di `return-pembelian`.

## Untuk user

**Membuat return**
1. Sepakati dulu dengan customer: barangnya diganti, atau uangnya dikembalikan.
2. Buka **Return**, pilih **Penjualan (SO)**, tekan **Buat Return**, lalu pilih DO yang barangnya rusak. Hanya DO yang sudah **Selesai** yang muncul.
3. Isi **Jumlah yang rusak**, **Foto barang rusak**, **Alasan**, **Disetujui customer (nama)**, dan **Penyelesaian**. Semuanya wajib.
4. Tekan **Terbitkan Return**.

**Barang pengganti**
1. Buka return-nya, lalu tekan **Buat DO Pengganti**. Jumlahnya selalu sama dengan yang rusak; alamat dan penerimanya terisi dari DO asal dan bisa diganti.
2. Kirim seperti DO biasa, oleh tim sendiri atau jasa angkut, sampai foto surat jalannya diunggah.
3. Return menjadi **Selesai** sendiri setelah DO penggantinya diterima.

**Uang kembali**
1. Transfer uangnya sendiri dari rekening usaha. Luma tidak mengirim uang.
2. Buka return-nya. **Uang yang dikembalikan** terisi sesuai harga barangnya dan boleh dikurangi, tidak boleh lebih.
3. Unggah **Bukti transfer**, lalu tekan **Simpan, Return Selesai**.

**Aturan dokumen**
- Return yang sudah terbit tidak bisa diubah atau dihapus. Kalau salah, tekan **Batalkan Return** dan tulis alasannya, lalu buat yang baru. Yang batal tetap tersimpan, dan barangnya bisa di-return lagi.
- Return yang DO penggantinya sudah dibuat baru bisa dibatalkan setelah DO pengganti itu dibatalkan. Return yang **Selesai** tidak bisa dibatalkan.
- Di detailnya tertulis siapa yang menerbitkan, menyelesaikan, atau membatalkan, beserta waktunya.

**Pengaruh ke data lain**
- DO pengganti tidak ditagih dan tidak dihitung di jumlah terkirim Sales Order. Di surat jalannya tertulis "Barang pengganti untuk return RT/...".
- Uang kembali mengurangi penjualan di **Dashboard**, **Cabang**, dan ringkasan **Riwayat Transaksi** pada tanggal uangnya dikembalikan, bukan tanggal penjualannya. Estimasi laba berkurang sebesar uangnya. Jumlah transaksi dan jumlah terjual tidak berubah.
- Uang satu pesanan tidak bisa kembali dua kali: transaksi SO yang uangnya sudah dikembalikan lewat return, atau return-nya belum selesai, tidak bisa dibatalkan lewat **Riwayat Transaksi**.
- Barang rusak tidak ditambahkan ke stok. DO pengganti mengurangi stok seperti DO biasa, dan ditolak kalau stoknya kurang.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/return-orders` | `return-orders/service.ts` `getReturnOrdersService` |
| **Buat Return** (pilih DO) | `GET /api/return-orders/deliveries` | `return-orders/service.ts` `getReturnableDeliveriesService` |
| **Terbitkan Return** | `POST /api/return-orders` | `return-orders/service.ts` `createReturnOrderService` |
| Detail | `GET /api/return-orders/{id}` | `return-orders/service.ts` `getReturnOrderService` |
| **Buat DO Pengganti** | `POST /api/return-orders/{id}/replacement` | `return-orders/service.ts` `sendReplacementService` |
| **Simpan, Return Selesai** | `POST /api/return-orders/{id}/refund` | `return-orders/service.ts` `refundReturnService` |
| **Batalkan Return** | `POST /api/return-orders/{id}/cancel` | `return-orders/service.ts` `cancelReturnOrderService` |

Semuanya butuh menu `Return`, dan karyawan hanya melihat return cabangnya. Langkah DO penggantinya (unduh, unggah foto,
batalkan) memakai API DO di `delivery-order`, yang boleh dipakai dengan menu `Return` juga.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `delivery_order_id` | Ya | DO yang sudah diterima |
| `items` | Ya | teks JSON berisi `item_id` (id produk di SO) dan `quantity`; minimal satu produk lebih dari 0 |
| `photo` | Ya | JPG, PNG, WEBP, atau PDF; maks. 10 MB |
| `reason` | Ya | maks. 200 karakter; juga wajib untuk Batalkan Return |
| `approved_by` | Ya | nama yang menyetujui di pihak customer, maks. 100 karakter |
| `resolution` | Ya | `replacement` (barang pengganti) atau `refund` (uang kembali) |
| `amount` | Ya, untuk uang kembali | rupiah, bilangan bulat, maksimal harga barangnya |
| `proof` | Ya, untuk uang kembali | JPG, PNG, WEBP, atau PDF; maks. 5 MB |

DO pengganti memakai isian DO (`delivery-order`) tanpa `items`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | DO belum selesai | `Return hanya untuk DO yang sudah selesai` | 409 |
| 2 | Melebihi yang diterima dikurangi yang sudah di-return | `{produk} dari DO ini tinggal {jumlah} {satuan} yang bisa dikembalikan` | 409 |
| 3 | SO sudah dibatalkan | `Sales Order ini sudah dibatalkan dan uangnya sudah dikembalikan` | 409 |
| 4 | Semua jumlah 0 | `Isi jumlah yang dikembalikan minimal untuk 1 produk` | 400 |
| 5 | Alasan atau nama kosong | `Alasan wajib diisi`, `Nama yang menyetujui wajib diisi` | 400 |
| 6 | Penyelesaian belum dipilih | `Pilih barang pengganti atau uang kembali` | 400 |
| 7 | Uang kosong atau melebihi harga barang | `Uang yang dikembalikan wajib diisi dalam rupiah`, `Maksimal {rupiah}, sesuai harga barangnya` | 400 |
| 8 | DO pengganti sudah ada | `Barang penggantinya sudah dikirim dengan {no. DO}` | 409 |
| 9 | Batal padahal DO pengganti masih ada | `Batalkan DO penggantinya dulu: {no. DO}` | 409 |
| 10 | Return sudah selesai atau dibatalkan | `Return ini sudah selesai`, `Return ini sudah dibatalkan` | 409 |
| 11 | Langkah tidak sesuai kesepakatan | `Return ini diselesaikan dengan uang kembali`, `Return ini diselesaikan dengan barang pengganti` | 409 |
| 12 | Return cabang atau usaha lain | `Return tidak ditemukan` | 404 |
| 13 | Batalkan Transaksi untuk SO yang punya return | `{no. return} belum selesai. Selesaikan atau batalkan dulu di menu Return`, `Uang Sales Order ini sudah pernah dikembalikan lewat {no. return}. Untuk barang lainnya, buat return lagi di menu Return` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `open` | **Belum Diganti**, **Pengganti Dikirim**, atau **Belum Dibayar** | `done` (DO pengganti diterima, atau bukti transfer disimpan) atau `cancelled` |
| `done` | Selesai | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **DO tidak muncul di pilihan**: DO-nya belum selesai (foto tanda tangan belum ada), atau semua barangnya sudah di-return.
- **Barang pengganti rusak juga**: buat return lagi dari DO penggantinya.
- **DO pengganti salah**: batalkan DO itu, lalu tekan **Buat DO Pengganti** lagi. Return-nya kembali **Belum Diganti**.

```relasi
Delivery Order | lalu | Return
Return | lalu | DO pengganti
Return | membutuhkan | foto barang rusak
Return | membutuhkan | persetujuan customer
Return | sama dengan | retur
Return hanya untuk DO yang sudah selesai | muncul saat | DO belum diterima customer
```
