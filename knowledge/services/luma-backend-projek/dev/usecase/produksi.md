# Produksi: olah bahan menjadi stok produk — luma-backend-projek

## Ringkas

**Produksi** mencatat pembuatan satu produk dari bahan di **Inventory** (`inventori-stok-masuk`). Bahannya berkurang saat produksi dimulai,
dan hasil yang jadi menambah **stok produk** saat selesai. Dipakai untuk produk dengan **Cara Menyiapkan** **Diproduksi dulu**
(`produk-kelola`). Produk **Dibuat saat dipesan** tidak perlu diproduksi.

## Untuk user

Menu **Produksi** ada di grup **Supply Chain**, dan hanya tampil untuk cabang berjenis usaha **Supply Chain** atau **Keduanya**.

**Membuat produksi**
1. Pastikan bahan dan **Takaran** produknya sudah ada di menu **Inventory & GR**.
2. Tekan **Buat Produksi**, pilih **Produk**, isi **Jumlah yang dibuat** dan **Dikerjakan oleh**. Bahannya dihitung sendiri dari takaran.
3. Tekan **Mulai Produksi**. Stok bahan langsung berkurang, yang lama dibeli lebih dulu.

Dari detail **Sales Order** yang stoknya kurang juga bisa langsung **Buat Produksi**; produk dan jumlahnya sudah terisi.

**Bahan belum cukup**
- Form menulis bahan yang kurang dan jumlah paling banyak yang bisa dibuat. Kurangi jumlahnya, atau tekan **Buat PO untuk yang kurang** (`purchase-order`).

**Menyelesaikan**
1. Buka produksinya, tekan **Produksi Selesai**.
2. Isi **Hasil yang jadi**, hanya yang bagus dan siap dijual. Kalau kurang dari rencana, **Catatan yang gagal** wajib diisi.
3. Tekan **Simpan, Selesai**. Stok produk bertambah sebanyak hasil yang jadi. Bahan untuk yang gagal tetap terpakai.

**Biaya bahan**
- Detail produksi menampilkan biaya tiap bahan dan totalnya. Setelah selesai, **Modal per 1 ...** = total biaya bahan dibagi hasil yang **jadi**, ditambah Biaya Lain produknya. Jadi yang gagal ikut ditanggung.
- Kalau modal produknya **Otomatis dari bahan**, modal stok di **Produk** menjadi rata-rata stok lama dan hasil produksi ini. Modal yang diisi sendiri tidak berubah.
- **Biaya belum bisa dihitung**: ada bahan yang belum punya harga saat produksi dimulai.

**Aturan dokumen**
- Produksi yang sudah dimulai tidak bisa diubah atau dihapus. Kalau salah, tekan **Batalkan Produksi** dan tulis alasannya: semua bahannya kembali ke stok, dan catatannya tetap tersimpan.
- Produksi yang **Selesai** tidak bisa dibatalkan.
- Di detailnya tertulis siapa yang memulai, menyelesaikan, atau membatalkan, beserta waktunya.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/productions` | `productions/service.ts` `getProductionsService` |
| Hitungan bahan di form | `GET /api/productions/materials` | `productions/service.ts` `getMaterialPlanService` |
| **Mulai Produksi** | `POST /api/productions` | `productions/service.ts` `startProductionService` |
| Detail | `GET /api/productions/{id}` | `productions/service.ts` `getProductionService` |
| **Simpan, Selesai** | `POST /api/productions/{id}/finish` | `productions/service.ts` `finishProductionService` |
| **Batalkan Produksi** | `POST /api/productions/{id}/cancel` | `productions/service.ts` `cancelProductionService` |

Semuanya butuh menu `Produksi`, dan karyawan hanya melihat produksi cabangnya.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `product_id` | Ya | produk **Diproduksi dulu** yang punya bahan |
| `quantity` | Ya | bilangan bulat, minimal 1 |
| `worker_name` | Ya | nama yang mengerjakan, maks. 100 karakter |
| `result_quantity` | Ya, saat selesai | bilangan bulat, 0 sampai jumlah rencana |
| `failure_note` | Kalau hasilnya kurang dari rencana | maks. 200 karakter |
| `reason` | Ya, saat membatalkan | maks. 200 karakter |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Bahan kurang | `Bahan belum cukup: {bahan} kurang {jumlah} {satuan}. Paling banyak bisa dibuat {jumlah} {satuan produk}` | 409 |
| 2 | Produk belum punya bahan | `{produk} belum punya bahan. Sambungkan bahannya di Inventory dulu` | 409 |
| 3 | Produk Dibuat saat dipesan | `{produk} dibuat saat dipesan, jadi tidak perlu diproduksi dulu` | 409 |
| 4 | Jumlah salah | `Jumlah harus bilangan bulat, minimal 1` | 400 |
| 5 | Nama pengerja kosong | `Nama yang mengerjakan wajib diisi` | 400 |
| 6 | Hasil melebihi rencana | `Hasilnya tidak boleh lebih dari rencana ({jumlah})` | 400 |
| 7 | Hasil kurang tanpa catatan | `Catatan yang gagal wajib diisi` | 400 |
| 8 | Sudah selesai atau dibatalkan | `Produksi ini sudah selesai`, `Produksi ini sudah dibatalkan` | 409 |
| 9 | Produksi usaha atau cabang lain | `Produksi tidak ditemukan` | 404 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `running` | Dikerjakan | `done` atau `cancelled` |
| `done` | Selesai | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **Dua orang memulai produksi dengan bahan yang sama**: yang kedua ditolak kalau sisa bahannya tidak cukup lagi.
- **Produknya sudah nonaktif tetapi masih ada Sales Order**: tetap bisa diproduksi, lewat **Buat Produksi** di detail SO itu.
- **Stok masuk tidak bisa dihapus**: masih dipakai produksi yang berjalan. Selesaikan atau batalkan produksinya dulu.
- **Menu tidak terlihat**: jenis usaha cabangnya masih **Layanan & Penjualan** (ubah di menu **Cabang**), atau role karyawan belum dicentang untuk **Produksi**.

```relasi
Produksi | membutuhkan | Stok masuk
Produksi | membutuhkan | Takaran produk
Produksi | menghasilkan | Stok produk
Produksi | menghasilkan | Harga modal
Sales Order | lalu | Produksi
Produksi | lalu | Delivery Order
Produksi | memanggil | POST /api/productions
```
