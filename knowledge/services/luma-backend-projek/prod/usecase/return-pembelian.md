# Return ke supplier: barang pengganti atau uang kembali — luma-backend-projek

## Ringkas

Barang rusak dari Purchase Order (`purchase-order`) dikembalikan ke supplier lewat menu **Return**, pilihan **Pembelian (PO)**. Return baru
**resmi** setelah supplier setuju lewat link WhatsApp. Penyelesaiannya: **Barang Pengganti** atau **Uang Kembali**. Return dari customer ada di `return-penjualan`.

## Untuk user

**Membuat return**
1. Buka PO-nya dan tekan **Buat Return**. Bisa juga dari **Return → Pembelian (PO) → Buat Return**.
2. Isi **Jumlah yang rusak**, **Foto barang rusak**, **Alasan**, dan **Penyelesaian**. Semuanya wajib. Untuk **Uang Kembali**, uangnya seharga barangnya dan boleh diisi kurang dari itu. Barang yang dibeli per karton boleh dikembalikan per satuan kecil.
3. Tekan **Kirim ke Supplier**. Supplier menerima PDF usulan dan link di WhatsApp, lalu menekan **Saya Setuju** atau **Minta Diubah**. Kalau minta diubah, tekan **Ubah Jumlah** dan kirim lagi.
4. Supplier setuju lewat chat atau telepon: tekan **Supplier setuju lewat chat? Catat di sini** dan unggah buktinya.
5. Setelah disetujui, return resmi, PDF Resmi terkirim ke supplier, dan stok Inventory baru berkurang.

**Barang pengganti**: saat datang, tekan **Terima Pengganti**, isi jumlahnya, foto surat jalan, dan penerimanya. Stok bertambah lagi tanpa tagihan
baru. Return **Selesai** setelah semuanya datang.

**Potong Tagihan**: untuk PO yang belum lunas. Nilainya memotong hutang ke supplier, dan return langsung **Selesai** begitu disetujui, tanpa transfer.
Kalau nilainya melebihi sisa hutang, hanya selebihnya yang dikembalikan supplier.

**Uang kembali**: untuk PO yang sudah lunas. Jumlahnya sudah terkunci sesuai persetujuan. Unggah **Bukti transfer dari supplier**, lalu
**Simpan, Return Selesai**. Total **Pengeluaran** berkurang sebesar uang itu pada tanggal hari itu.

**Salah harga yang sudah ditagih** lewat debit note (`debit-note`): barangnya kembali dengan harga yang benar, bukan harga di PO, supaya selisihnya tidak diganti dua kali.

Return yang resmi terkunci dan tidak bisa dihapus. **Batalkan Return** wajib alasan dan hanya bisa sebelum penggantinya datang. Kalau sudah resmi, stoknya kembali seperti semula. Supplier ikut dikabari.
Penjualan dan laba di Dashboard tidak berubah.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/purchase-returns` | `purchase-returns` |
| **Buat Return** (pilih PO) | `GET /api/purchase-returns/orders` | `purchase-returns` |
| **Kirim ke Supplier** | `POST /api/purchase-returns` | `purchase-returns` |
| **Ubah Jumlah** | `GET /api/purchase-returns/{id}/goods`, `PUT /api/purchase-returns/{id}` | `purchase-returns` |
| **Jadikan Resmi** (dicatat pembeli) | `POST /api/purchase-returns/{id}/approval` | `purchase-returns` |
| **Kirim Ulang** | `POST /api/purchase-returns/{id}/send` | `purchase-returns` |
| **Unduh PDF** | `GET /api/purchase-returns/{id}/pdf` | `purchase-returns` |
| Link persetujuan supplier, tanpa login | `GET /api/return-documents/{id}`, `POST .../approve`, `POST .../change-request` | `return-orders/public.ts` |
| Detail | `GET /api/purchase-returns/{id}` | `purchase-returns` |
| **Terima Pengganti** | `POST /api/purchase-returns/{id}/replacement` | `purchase-returns` |
| **Simpan, Return Selesai** | `POST /api/purchase-returns/{id}/refund` | `purchase-returns` |
| **Batalkan Return** | `POST /api/purchase-returns/{id}/cancel` | `purchase-returns` |

Selain link persetujuan, semuanya butuh menu `Return`, dan karyawan hanya melihat return cabangnya.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Melebihi yang datang dikurangi yang sudah di-return | `{barang} dari PO ini tinggal {jumlah} {satuan} yang bisa dikembalikan` | 409 |
| 2 | Barangnya sudah terpakai | `Stok {barang} dari PO ini di Inventory tinggal {jumlah} {satuan}` | 409 |
| 3 | Membatalkan return yang sudah memotong hutang | `Return ini sudah memotong hutang ke supplier, jadi tidak bisa dibatalkan` | 409 |
| 4 | Pengganti melebihi yang rusak | `{barang} pengganti tinggal {jumlah} {satuan} yang belum datang` | 409 |
| 5 | Langkah tidak sesuai kesepakatan | `Return ini diselesaikan dengan uang kembali`, `Return ini diselesaikan dengan barang pengganti` | 409 |
| 6 | Batal padahal pengganti sudah datang | `Barang penggantinya sudah mulai datang, jadi return ini tidak bisa dibatalkan` | 409 |
| 7 | Uang atau pengganti dicatat sebelum disetujui | `Return ini belum resmi, masih menunggu persetujuan supplier`, `Return ini belum resmi, supplier minta jumlahnya diubah` | 409 |
| 8 | Supplier setuju, tetapi stoknya sudah terpakai | `Jumlahnya perlu diperbaiki {nama usaha} dulu. Mereka sudah dikabari` | 409 |
| 9 | Selisih harganya masih menunggu jawaban supplier | `Selisih harga {barang} masih ditagih lewat debit note. Tunggu jawaban supplier, atau batalkan dulu debit note-nya` | 409 |
| 10 | Sudah selesai atau batal | `Return ini sudah selesai`, `Return ini sudah dibatalkan` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `proposed` | Menunggu Persetujuan | `open`, `revising`, atau `cancelled` |
| `revising` | Supplier Minta Diubah | `proposed` (Ubah Jumlah) atau `cancelled` |
| `open` | **Resmi, Menunggu Pengganti**, **Datang Sebagian**, atau **Resmi, Menunggu Uang** | `done` atau `cancelled` |
| `done` | Selesai | — |
| `cancelled` | Dibatalkan | — |

```relasi
Purchase Order | lalu | Return ke supplier
Return ke supplier | membutuhkan | foto barang rusak
Return ke supplier | membutuhkan | persetujuan supplier
Return ke supplier | memanggil | POST /api/purchase-returns
```
