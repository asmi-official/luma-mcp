# Return ke supplier: barang pengganti atau uang kembali — luma-backend-projek

## Ringkas

Barang rusak dari Purchase Order (`purchase-order`) dikembalikan ke supplier lewat menu **Return**, pilihan **Pembelian (PO)**. Penyelesaiannya
sesuai kesepakatan: **Barang Pengganti** atau **Uang Kembali**. Return dari customer ada di `return-penjualan`.

## Untuk user

**Membuat return**
1. Sepakati dulu dengan supplier, lalu buka PO-nya dan tekan **Buat Return**. Bisa juga dari **Return → Pembelian (PO) → Buat Return**.
2. Isi **Jumlah yang rusak**, **Foto barang rusak**, **Alasan**, **Disetujui supplier (nama)**, dan **Penyelesaian**. Semuanya wajib.
3. Tekan **Terbitkan Return**. Stok Inventory langsung berkurang, karena barangnya kembali ke supplier.

**Barang pengganti**: saat datang, tekan **Terima Pengganti**, isi jumlahnya, foto surat jalan, dan penerimanya. Stok bertambah lagi tanpa tagihan
baru. Return **Selesai** setelah semuanya datang.

**Uang kembali**: hanya untuk PO yang sudah dibayar. Isi **Uang yang diterima** (maksimal harga barangnya) dan **Bukti transfer dari supplier**, lalu
**Simpan, Return Selesai**. Total **Pengeluaran** berkurang sebesar uang itu pada tanggal hari itu.

Return yang terbit tidak bisa diubah atau dihapus. **Batalkan Return** wajib alasan, hanya sebelum penggantinya datang, dan stoknya kembali seperti semula.
Penjualan dan laba di Dashboard tidak berubah.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/purchase-returns` | `purchase-returns` |
| **Buat Return** (pilih PO) | `GET /api/purchase-returns/orders` | `purchase-returns` |
| **Terbitkan Return** | `POST /api/purchase-returns` | `purchase-returns` |
| Detail | `GET /api/purchase-returns/{id}` | `purchase-returns` |
| **Terima Pengganti** | `POST /api/purchase-returns/{id}/replacement` | `purchase-returns` |
| **Simpan, Return Selesai** | `POST /api/purchase-returns/{id}/refund` | `purchase-returns` |
| **Batalkan Return** | `POST /api/purchase-returns/{id}/cancel` | `purchase-returns` |

Semuanya butuh menu `Return`, dan karyawan hanya melihat return cabangnya.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Melebihi yang datang dikurangi yang sudah di-return | `{barang} dari PO ini tinggal {jumlah} {satuan} yang bisa dikembalikan` | 409 |
| 2 | Barangnya sudah terpakai | `Stok {barang} dari PO ini di Inventory tinggal {jumlah} {satuan}` | 409 |
| 3 | Uang kembali untuk PO yang belum dibayar | `PO ini belum dibayar, jadi belum ada uang yang bisa kembali. Pilih barang pengganti` | 409 |
| 4 | Pengganti melebihi yang rusak | `{barang} pengganti tinggal {jumlah} {satuan} yang belum datang` | 409 |
| 5 | Langkah tidak sesuai kesepakatan | `Return ini diselesaikan dengan uang kembali`, `Return ini diselesaikan dengan barang pengganti` | 409 |
| 6 | Batal padahal pengganti sudah datang | `Barang penggantinya sudah mulai datang, jadi return ini tidak bisa dibatalkan` | 409 |
| 7 | Sudah selesai atau batal | `Return ini sudah selesai`, `Return ini sudah dibatalkan` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `open` | **Menunggu Pengganti** atau **Menunggu Uang** | `done` atau `cancelled` |
| `done` | Selesai | — |
| `cancelled` | Dibatalkan | — |

```relasi
Purchase Order | lalu | Return ke supplier
Return ke supplier | membutuhkan | foto barang rusak
Return ke supplier | memanggil | POST /api/purchase-returns
```
