# Inventory: stok masuk barang dan bahan — luma-backend-projek

## Ringkas

Mencatat belanja barang atau bahan per cabang: nama, satuan, jumlah, dan **produk mana saja yang memakainya** beserta takaran
per satu produk. Satu belanja = satu baris; belanja lagi dengan nama yang sama menjadi baris baru, bukan ditambahkan ke yang
lama. Barang yang masuk lebih dulu dipakai lebih dulu.

## Untuk user

Menu **Inventory & GR** (`/inventory`, "Catat belanjaan dan produk yang memakainya di setiap cabang."). Pencarian "Cari nama
barang...". Status barang: **Baru** (belum dipakai), **Dipakai**, **Habis**.

**Mencatat belanja**
1. Klik **Tambah Stok Masuk**.
2. Pilih **Cabang**, isi **Nama Barang** (contoh "Beras"), **Satuan**, dan **Jumlah** (contoh 100 kg). **Total Belanja** (boleh kosong) adalah angka di nota,
   untuk menghitung modal produk; tidak otomatis masuk **Pengeluaran**. Harga per satuannya langsung tampil, dan **Belanja Lagi** membandingkannya dengan belanja sebelumnya.
3. Pilih produk yang memakainya dan **Takaran** per satu produk (contoh Nasi Goreng 150 gram). **Tambah Produk** untuk
   produk berikutnya. Minimal satu produk.
4. Simpan.

Menu aksi: **Lihat Detail** (semua produk pemakai, **Jumlah Masuk**, **Urutan Pakai**: "Dipakai lebih dulu", "Antrean ke-2",
"Sudah habis"), **Belanja Lagi** (mengisi form dari barang yang sama), **Ubah**, **Hapus**.

- Barang yang dibeli per karton tetap dihitung per satuan kecil. Detailnya menulis **Satuan Besar** (contoh 1 karton = 48 pcs) dan sisanya dalam karton, contoh "9 karton + 43 pcs".
- Barang dari **Purchase Order** masuk sendiri ke sini saat **Terima Barang** disimpan; jangan dicatat lagi. Nama, jumlah, dan harganya terkunci (harga dari PO, barang bonus ikut membagi) dan tidak bisa dihapus; catatan dan produk pemakainya bisa diubah. Barang rusak dikembalikan lewat **Return**.
- Kotak **Mungkin sudah tercatat di Purchase Order** muncul saat nama barangnya mirip isi PO. Lanjutkan hanya kalau itu belanja yang lain.
- Sisa barang berkurang saat **Produksi** dimulai (`produksi`), atau saat produk **Dibuat saat dipesan** terjual di Kasir dan menu QR atau dikirim lewat DO. Untuk produk **Diproduksi dulu** yang berkurang saat terjual adalah stok **Produk**.
- Barang gratis promo yang dipilih **Dari Inventory** (`promo-supplier`) juga mengurangi sisanya saat DO terbit, dan menambahnya saat supplier mengganti dengan barang.
- Stok masuk yang dipakai produksi berjalan tidak bisa dihapus.
- "Satuan harus sejenis dengan ...": barang dalam kg hanya bisa ditakar dengan satuan berat (gram, ons, kg).
- "Produk sudah ada di daftar": satu produk cukup sekali per belanja; ubah takarannya saja.
- "Pilih minimal 1 produk yang memakai barang ini": buat produknya dulu di menu **Produk** pada cabang yang sama.
- Cabang dan satuan tidak bisa diganti setelah dicatat; hapus lalu catat ulang.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Catat | `POST /api/inventories/batches` | `inventory/service.ts` `createBatchService` |
| Daftar (`search`, `filter`, `sort`, paginasi) | `GET /api/inventories/batches` | `getAllBatchesService` |
| Detail | `GET /api/inventories/batches/{id}` | `inventory/service.ts` |
| Ubah | `PUT /api/inventories/batches/{id}` | idem |
| Hapus (soft delete) | `DELETE /api/inventories/batches/{id}` | idem |
| (otomatis) PO yang mirip | `GET /api/inventories/batches/similar-orders` | `purchase-orders` |

Butuh menu **Inventory & GR** di role. Karyawan hanya melihat cabang yang diberikan kepadanya.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `company_id` | Ya | cabang milik usaha; tidak bisa diubah |
| `name` | Ya | maks. 255 karakter |
| `unit_id` | Ya | satuan dari master `UNIT`; tidak bisa diubah |
| `stock` | Ya | angka lebih dari 0, boleh desimal |
| `total_cost` | Tidak | rupiah, bilangan bulat, minimal 0; kosong = belum tahu. Disimpan sebagai `unit_cost`, harga per 1 satuan stok |
| `notes` | Tidak | |
| `items[]` | Ya | minimal 1: `product_id` (cabang yang sama), `quantity` (takaran per 1 produk), `unit_id` (sejenis dengan satuan barang) |

## Alur

1. Cek nama, cabang, satuan, jumlah. Satuan harus dari master bawaan Luma.
2. Simpan ke `inventories` dengan `remaining_stock` = `stock`.
3. Simpan produk pemakai ke `inventory_items`. Daftar yang dikirim adalah daftar lengkap: produk di luar daftar dilepas.
4. Saat dibaca, `queue_position` dihitung per cabang dan nama barang: 1 = dipakai sekarang, 2 dan seterusnya = menunggu,
   kosong = habis.
5. Ubah jumlah: yang sudah terpakai (`stock` - `remaining_stock`) dipertahankan, jadi jumlah baru tidak boleh lebih kecil
   dari itu.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Nama kosong / terlalu panjang | `Validasi gagal` + `Nama barang wajib diisi` / `Nama barang maksimal 255 karakter` | 400 | `inventory/service.ts` |
| 2 | Jumlah atau takaran salah | `Validasi gagal` + `Jumlah harus berupa angka` / `Jumlah harus lebih dari 0` / `Jumlah tidak boleh negatif` / `Jumlah terlalu besar` | 400 | `utils/quantity.ts` |
| 3 | Tanpa produk | `Validasi gagal` + `Pilih minimal 1 produk yang memakai barang ini` | 400 | `inventory/service.ts` |
| 4 | Produk tidak ada atau dari cabang lain | `Validasi gagal` + `Produk tidak ditemukan` | 400 | idem |
| 5 | Produk dobel | `Validasi gagal` + `Produk sudah ada di daftar` | 400 | idem |
| 6 | Satuan tidak ada | `Validasi gagal` + `Satuan tidak ditemukan` | 400 | idem |
| 7 | Satuan takaran tidak sejenis | `Validasi gagal` + `Satuan harus sejenis dengan <satuan>` | 400 | idem |
| 8 | Takaran di bawah ketelitian stok | `Validasi gagal` + `Takaran terlalu kecil` | 400 | idem |
| 9 | Ganti satuan / cabang | `Validasi gagal` + `Satuan tidak dapat diubah setelah dibuat` / `Cabang tidak dapat diubah setelah dibuat` | 400 | idem |
| 10 | Jumlah baru di bawah yang terpakai | `Validasi gagal` + `Jumlah tidak boleh kurang dari yang sudah terpakai (<jumlah>)` | 400 | idem |
| 11 | Cabang tidak ada / di luar akses | `Cabang tidak ditemukan` | 404 | idem |
| 12 | Barang tidak ada / di luar akses | `Stok masuk tidak ditemukan` | 404 | idem |
| 14 | Total belanja negatif atau berkoma | `Validasi gagal` + `Total belanja harus dalam rupiah, minimal 0` | 400 | idem |
| 13 | Mengubah nama, jumlah, atau harga, atau menghapus, barang dari PO | `Stok masuk ini berasal dari {nomor PO}, jadi ...` | 409 | idem |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/inventories/batches -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{
  "company_id":"<id cabang>","name":"Beras","unit_id":"<id kg>","stock":100,
  "items":[{"product_id":"<id nasi goreng>","quantity":150,"unit_id":"<id gram>"}]}'
```

## Respons

`Stok masuk berhasil dicatat` (201), `Berhasil mengambil data stok masuk`, `Berhasil mengambil detail stok masuk`,
`Stok masuk berhasil diupdate`, `Stok masuk berhasil dihapus`.

## Data yang dicek

`inventories` (`company_id`, `name`, `unit_id`, `stock`, `remaining_stock`, `unit_cost`), `inventory_items` (`product_id`, `quantity`,
`unit_id`), `flex_params` (`type_param = UNIT`, `conversion`).

```relasi
Inventory | membuka | /inventory
Inventory — tombol Tambah Stok Masuk | memanggil | POST /api/inventories/batches
Inventory | memanggil | PUT /api/inventories/batches/{id}
Stok masuk | membutuhkan | Produk
Stok masuk | membutuhkan | Cabang
Stok masuk | berisi | Takaran produk
Pilih minimal 1 produk yang memakai barang ini | ditolak bila | Aturan: stok masuk harus dipakai minimal satu produk
Aturan: stok masuk harus dipakai minimal satu produk | membutuhkan | Produk
Harga bahan | bagian dari | Stok masuk
Total Belanja | menghasilkan | Harga bahan
Stok masuk | lalu | Produksi
Stok masuk | dibedakan dengan | Stok produk
```
