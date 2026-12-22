# Penyesuaian stok (inventory) — luma-backend-projek

## Ringkas

Mencatat dokumen penyesuaian stok per produk per cabang: jenis (tambah/kurangi), jumlah, alasan, catatan, status
dokumen `Draft` atau `Selesai`. **Catatan ini tidak mengubah `products.stock`**: tabel `inventories` murni riwayat;
stok produk diatur di menu **Produk**.

## Untuk user

Menu **Inventory** (`/inventory`, "Catat dan pantau penyesuaian stok produk di setiap cabang."). Ringkasan di atas:
**Total Dokumen** ("Seluruh penyesuaian stok"), **Draft** ("Masih bisa diubah"), **Selesai** ("Sudah final, tidak bisa
diubah"), **Produk Disesuaikan** ("Produk dengan penyesuaian stok"). Pencarian "Cari produk, SKU, cabang, atau alasan...".

Membuat penyesuaian: pilih **Cabang** dan produk ("Cari nama produk atau SKU"), **Jenis** (**Tambah Stok** /
**Kurangi Stok**), jumlah **Penyesuaian**, **Alasan** (Stock Opname, Restock, Barang Rusak, Barang Kedaluwarsa, Barang
Hilang, Lainnya), **Catatan** (opsional). Layar menampilkan **Stok Saat Ini** dan **Stok Setelah Penyesuaian** sebagai
perkiraan. Simpan sebagai draft, atau **Selesaikan penyesuaian stok?** untuk memfinalkan.

Per cabang juga ada riwayat di **Cabang → Lihat Detail → inventory** (tab **Overview** / **Riwayat Stok**).

- Stok produk tidak berubah setelah penyesuaian? Benar, penyesuaian hanya dicatat; ubah stok produk di menu **Produk**.
- "Dokumen yang sudah selesai tidak dapat diubah": dokumen sudah final. Buat dokumen penyesuaian baru.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Catat | `POST /api/inventories` | `inventory/service.ts` `createInventoryService` |
| Daftar (`search`, `filter`, `sort`, paginasi) | `GET /api/inventories` | `getAllInventoriesService` |
| Detail | `GET /api/inventories/{id}` | `getInventoryByIdService` |
| Ubah / selesaikan | `PUT /api/inventories/{id}` | `updateInventoryService` |
| Hapus (soft delete) | `DELETE /api/inventories/{id}` | `deleteInventoryService` |

Semua butuh login; data dibatasi ke usaha requester.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `company_id` | Ya | pusat/cabang milik usaha | |
| `product_id` | Ya | produk milik usaha | |
| `type_of_adjustment` | Ya | teks bebas | layar mengirim `Tambah Stok` / `Kurangi Stok` |
| `stock` | Ya | bilangan bulat ≥ 0 | jumlah penyesuaian (selalu positif; arah dari jenis) |
| `reason` | Ya | | alasan |
| `notes` | Tidak | | |
| `status_document` | Tidak | `Draft` (default) / `Selesai` | |

## Alur

1. Kumpulkan semua field wajib yang kosong dalam satu error.
2. Produk dan cabang harus milik usaha (milik usaha lain dianggap tidak ada).
3. Simpan dengan `status_document` (default `Draft`).
4. Daftar: `search` mencari di alasan, catatan, nama/SKU produk, nama cabang; respons membawa `count_document_draft`,
   `count_document_selesai`, `count_product` (dihitung tanpa filter status).
5. Ubah: ditolak bila dokumen sudah `Selesai`; ganti produk/cabang dicek kepemilikannya; mengirim
   `status_document = Selesai` memfinalkan dokumen.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field kosong | `Validasi gagal` + `Produk wajib diisi` / `Cabang wajib diisi` / `Tipe penyesuaian wajib diisi` / `Alasan wajib diisi` / `Jumlah stok wajib diisi` | 400 | `inventory/service.ts` |
| 2 | Jumlah bukan bulat | `Validasi gagal` + `Jumlah stok harus berupa angka bulat` | 400 | idem |
| 3 | Jumlah negatif | `Validasi gagal` + `Jumlah stok tidak boleh negatif` | 400 | idem |
| 4 | Produk tidak ada / beda usaha | `Produk tidak ditemukan` | 404 | idem |
| 5 | Cabang tidak ada / beda usaha | `Cabang tidak ditemukan` | 404 | idem |
| 6 | Dokumen tidak ada | `Data inventory tidak ditemukan` | 404 | idem |
| 7 | Ubah dokumen Selesai | `Dokumen yang sudah selesai tidak dapat diubah` (field `status_document`: `Dokumen dengan status Selesai tidak dapat diubah`) | 400 | idem |
| 8 | Status tidak dikenal | `Status dokumen harus salah satu dari: Draft, Selesai` | 400 | `inventory/model.ts` |

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `inventories` | `status_document` | `Draft` → `Selesai` | Ubah dengan status Selesai |
| `products` | `stock` | tidak berubah | — |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/inventories -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{
  "company_id":"<id cabang>","product_id":"<id produk>","type_of_adjustment":"Kurangi Stok",
  "stock":3,"reason":"Barang Rusak","notes":"Kemasan sobek","status_document":"Draft"}'
```

## Respons

`Penyesuaian stok berhasil dicatat` (201, dengan produk dan cabang), `Berhasil mengambil data inventory` (+ ringkasan),
`Berhasil mengambil detail inventory`, `Data inventory berhasil diupdate`, `Data inventory berhasil dihapus`.

## Data yang dicek

`inventories` (`owner_id`, `company_id`, `product_id`, `type_of_adjustment`, `stock`, `reason`, `status_document`).

## Catatan / belum jelas

- Menyelesaikan penyesuaian tidak menambah/mengurangi stok produk; apakah memang direncanakan begitu perlu dicek tim.

```relasi
Inventory | membuka | /inventory
Inventory | memanggil | POST /api/inventories
Inventory | memanggil | PUT /api/inventories/{id}
Penyesuaian stok | membutuhkan | Produk
Penyesuaian stok | membutuhkan | Cabang
Penyesuaian stok Draft | lalu | Penyesuaian stok Selesai
Dokumen yang sudah selesai tidak dapat diubah | ditolak bila | Aturan: dokumen penyesuaian Selesai final
Penyesuaian stok | dibedakan dengan | Stok produk
Penyesuaian stok | sama dengan | Inventory
```
