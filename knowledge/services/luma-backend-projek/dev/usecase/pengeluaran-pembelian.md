# Pengeluaran / pembelian (belanja barang & biaya operasional) — luma-backend-projek

## Ringkas

Mencatat dokumen pembelian per cabang: tanggal belanja, supplier, catatan, rincian barang (nama, jumlah, satuan, harga
satuan), bukti belanja (foto struk / invoice), dan status `Draft` → `Selesai` atau `Void`. Nomor dokumen otomatis
`PBL/<tahun>/<company_code>/<7 digit>`. Subtotal dan total dihitung server.

## Untuk user

Menu **Pengeluaran** (`/pengeluaran`, "Catat belanja barang dan biaya operasional perusahaan di setiap cabang."). Daftar
dengan pencarian "Cari nomor pengeluaran, supplier, atau catatan...", filter periode (**Bulan Ini**, **Bulan Lalu**,
**90 Hari Terakhir**, **Semua periode**), ringkasan per status (**Draft**, **Selesai**, **Void**) dan total belanja.

**Catat Pengeluaran**: **Tanggal Belanja**, **Cabang**, **Supplier** (contoh "Toko Plastik Jaya"), catatan, rincian
barang (nama barang, jumlah, satuan, harga), dan **Invoice** (unggah, **Lihat invoice**, **Ganti invoice**,
**Hapus invoice**). **Edit Pengeluaran** hanya untuk yang masih **Draft**.

- "Pembelian dengan status Selesai tidak dapat diubah" / "... Void ...": dokumen sudah final atau dibatalkan.
- "Barang yang dibeli wajib diisi minimal 1": tambahkan minimal satu baris barang.
- Pengeluaran tidak menambah stok produk maupun barang di **Inventory**; catat barangnya terpisah di menu **Inventory & GR**.
- Tanda **Pembelian Bahan**: tercatat otomatis dari Purchase Order (`purchase-order`), tidak bisa diubah atau dihapus. Nomor PO di detailnya bisa diklik.
- Uang pengganti dari supplier (`debit-note`) tercatat bernilai minus dengan nomor debit note-nya, juga tidak bisa dihapus.
- Biaya yang ditanggung supplier, misalnya ongkir ke gudang, bisa ditagih dari **Debit & Credit Note**. Selama ditagih, pengeluarannya tidak bisa dihapus: `Pengeluaran ini sudah ditagih ke supplier lewat Debit Note, jadi tidak bisa dihapus`.
- Ongkir dari Delivery Order juga tercatat otomatis dan tidak bisa dihapus.
- Kotak **Mungkin sudah tercatat di Purchase Order** muncul saat nama barangnya mirip isi PO. Pembayaran PO masuk ke sini sendiri lewat tombol **Bayar** di PO-nya.
- Total bernilai minus: uang yang dikembalikan supplier, mengurangi total belanja.
- **Export** mengunduh daftar sesuai filter.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Catat (multipart, file `attachment`; `items` boleh JSON string) | `POST /api/purchases` | `purchases/service.ts` `createPurchaseService` |
| Daftar (`search`, `filter`, `sort`, paginasi) | `GET /api/purchases` | `getAllPurchasesService` |
| Detail (dengan rincian dan cabang) | `GET /api/purchases/{id}` | `getPurchaseByIdService` |
| Ubah | `PUT /api/purchases/{id}` | `updatePurchaseService` |
| Hapus (+ bukti + rincian) | `DELETE /api/purchases/{id}` | `deletePurchaseService` |

Butuh menu **Pengeluaran** di role. Karyawan hanya melihat cabang yang diberikan kepadanya.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `purchase_date` | Ya | `YYYY-MM-DD` | |
| `company_id` | Ya | pusat/cabang milik usaha | |
| `supplier_name`, `note` | Tidak | | |
| `status` | Tidak | `Draft` (default), `Selesai`, `Void` | |
| `items` | Ya | array minimal 1 | |
| `items[].item_name` | Ya | | nama barang |
| `items[].product_id` | Tidak | produk dari cabang yang sama | bila barang adalah produk terdaftar |
| `items[].quantity` | Ya | angka ≥ 0, boleh desimal (1.5 kg) | |
| `items[].unit` | Ya | | satuan |
| `items[].unit_price` | Ya | angka ≥ 0 | |
| `attachment` | Tidak | file, maks. 10 MB | `files` `ref_type = FILE_PURCHASE` |

Ubah: `items` tidak dikirim = rincian tetap; dikirim = rincian lama diganti seluruhnya.

## Alur

1. Cek tanggal, cabang, minimal 1 barang; cabang milik usaha dan produk di rincian dari cabang itu.
2. Nomor dari naming series `PURCHASE` (prefix `PBL`).
3. Bukti diunggah jadi dokumen (bila ada).
4. Rincian: `subtotal = quantity × unit_price`, `total_amount = Σ subtotal` (2 desimal).
5. Ubah: hanya status `Draft`; rincian dikirim → dihapus lalu ditulis ulang dan total dihitung ulang; bukti baru
   menggantikan yang lama.
6. Hapus: bukti, rincian, lalu dokumen di-soft-delete.
7. Daftar: `search` di nomor, supplier, catatan; respons membawa `count_draft`, `count_selesai`, `count_void`,
   `total_belanja` (dihitung tanpa filter status).

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field dokumen kosong | `Validasi gagal` + `Tanggal belanja wajib diisi` / `Cabang wajib diisi` / `Barang yang dibeli wajib diisi minimal 1` | 400 | `purchases/service.ts` |
| 2 | `items` bukan JSON array | `Validasi gagal` + `items harus berupa JSON array yang valid` | 400 | `purchases/controller.ts` |
| 3 | Nama barang / satuan kosong | `Validasi gagal` + `Nama barang wajib diisi` / `Satuan wajib diisi` (field `items[i].…`) | 400 | `purchases/service.ts` |
| 4 | Jumlah/harga bukan angka atau negatif | `Validasi gagal` + `Nilai harus berupa angka` / `Nilai tidak boleh negatif` | 400 | idem |
| 5 | Cabang bukan milik usaha / di luar akses | `Cabang tidak ditemukan` | 404 | idem |
| 6 | Produk rincian tidak ada | `Produk tidak ditemukan: <id>` | 404 | idem |
| 7 | Dokumen tidak ada | `Pembelian tidak ditemukan` | 404 | idem |
| 8 | Ubah selain Draft | `Pembelian dengan status <Selesai/Void> tidak dapat diubah` (field `status`: `Hanya pembelian berstatus Draft yang dapat diubah`) | 400 | idem |
| 10 | Hapus ongkir dari DO | `Pengeluaran ini ongkir dari Delivery Order, jadi tidak bisa dihapus` | 409 | idem |
| 9 | Hapus yang tercatat dari PO | `Pengeluaran ini tercatat dari Purchase Order, jadi tidak bisa dihapus` | 409 | idem |
| 10 | Status tidak dikenal | `Status harus salah satu dari: Draft, Selesai, Void` | 400 | `purchases/model.ts` |

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `purchases` | `status` | `Draft` → `Selesai` / `Void` | Ubah |
| `purchase_items` | baris | diganti seluruhnya | Ubah dengan `items` |
| `naming_series` | `seq` (`PURCHASE`) | n → n+1 | Catat |
| `products` | `stock` | tidak berubah | — |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/purchases -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{
  "purchase_date":"2026-12-22","company_id":"<id cabang>","supplier_name":"Toko Plastik Jaya",
  "items":[{"item_name":"Gelas plastik 16oz","quantity":10,"unit":"pak","unit_price":25000}]}'
```

## Respons

`Pembelian berhasil dicatat` (201, `purchase_number` `PBL/2026/K7QD/0000001`, `total_amount` "250000.00", rincian),
`Berhasil mengambil data pembelian` (+ `count_draft`, `count_selesai`, `count_void`, `total_belanja`),
`Berhasil mengambil detail pembelian`, `Pembelian berhasil diupdate`, `Pembelian berhasil dihapus`.

## Data yang dicek

`purchases` (`purchase_number`, `purchase_date`, `company_id`, `status`, `total_amount`, `attachment_url`),
`purchase_items` (`purchase_id`, `item_name`, `product_id`, `quantity`, `unit_price`, `subtotal`).

```relasi
Pengeluaran | membuka | /pengeluaran
Pengeluaran | memanggil | POST /api/purchases
Pengeluaran | sama dengan | Pembelian
Pembelian | berisi | Rincian barang pembelian
Pembelian | membutuhkan | Cabang
Pembelian Draft | lalu | Pembelian Selesai
Pembelian Draft | lalu | Pembelian Void
Pembelian dengan status %s tidak dapat diubah | ditolak bila | Aturan: hanya pembelian Draft yang bisa diubah
```
