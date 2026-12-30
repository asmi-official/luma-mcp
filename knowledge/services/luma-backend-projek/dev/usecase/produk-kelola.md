# Kelola produk — luma-backend-projek

## Ringkas

Katalog produk per cabang: nama, kategori, satuan, harga beli (modal), harga jual, stok, foto, status aktif. SKU dibuat
otomatis dari naming series (`PROD/<tahun>/<company_code>/<7 digit>`). Produk bisa terikat ke satu promo
(`promo_id` + `promo_discount`), diatur dari menu **Event & Promo** (`promo-kelola`). Cabang yang memasok usaha lain juga
mengisi harga partai, minimal order, dan lama pengerjaan.

## Untuk user

Menu **Produk** (`/product`, "Kelola produk yang tersedia di bisnis Anda."): daftar dengan pencarian
"Cari nama produk atau SKU....", filter, ringkasan jumlah aktif dan nonaktif. **Tambah produk** (`/product/create`):

- **Informasi Dasar**: **Nama Produk** (contoh "Kopi Americano"), kategori (pilih dari menu **Kategori**),
  **Satuan** (pcs / porsi / gelas), **Deskripsi Produk**, **SKU** (dibuat otomatis oleh sistem).
- **Harga & Stok**: **Harga Modal (HPP)**, **Harga Jual**, **Stok Awal** (tidak boleh negatif). Untung atau rugi per satuan tampil di bawah harga jual.
- **Harga Modal (HPP)** ada dua cara:
  - **Isi sendiri**: ketik **Harga Beli (Modal)**. Cocok untuk barang yang dibeli sudah jadi.
  - **Otomatis dari bahan**: dihitung dari harga bahan di **Inventory & GR** x takarannya, ditambah **Biaya Lain** per satuan (boleh kosong, contoh gas dan ongkos kerja). Rinciannya tampil per bahan.
    - Dibuat saat dipesan: memakai bahan yang dibeli paling lama dulu. **Modal akan naik jadi ...** berarti belanja terakhir lebih mahal dan berlaku setelah stok lama habis.
    - Diproduksi dulu: semua biaya bahan dibagi hasil yang jadi, lalu dirata-rata dengan stok lama saat **Produksi** selesai. Harga bahan yang baru terhitung di produksi berikutnya.
    - **Modal belum bisa dihitung** / **Harga 1 bahan belum ada**: modal terakhir tetap dipakai. Isi harganya lewat **Isi harga ...**, yaitu **Total Belanja** di stok masuknya.
- **N produk bisa dihitung otomatis** di atas daftar: produk lama yang bahan dan harganya sudah lengkap. Klik **Lihat**, periksa modal lama dan barunya, lalu **Pakai untuk N Produk**. Tidak ada yang berubah sebelum dipilih. **Selisihnya besar, periksa takarannya dulu** tidak dicentang otomatis; biasanya takarannya salah ketik.
- Daftar **Produk** menampilkan modal (**Otomatis** atau **Diketik**) dan untung atau ruginya. Kasir tidak menampilkannya.
- **Cara Menyiapkan** menentukan apa yang berkurang saat terjual:
  - **Diproduksi dulu** (bawaan, contoh parfum, roti): punya stok sendiri, diisi langsung atau lewat **Produksi** (`produksi`).
  - **Dibuat saat dipesan** (contoh kopi, mie ayam): tidak punya stok sendiri. Bahannya di **Inventory** yang berkurang, dan daftar produk menampilkan **Bisa dibuat** berapa. Takarannya diisi di
    menu **Inventory & GR**; bahan habis berarti tidak bisa dijual.
- Isian harga mengikuti **Jenis Usaha** cabang (diatur Owner di menu **Cabang**):
  - **Layanan & Penjualan**: **Harga & Stok** seperti di atas.
  - **Supply Chain**: **Harga & Minimal Order**, berisi **Harga Modal (HPP)**, **Harga Partai** (harga per satuan untuk pesanan
    usaha lain), **Minimal Order**, **Satuan**, dan **Lama Pengerjaan** (hari, dari pesanan masuk sampai siap dikirim). Semuanya wajib.
  - **Keduanya**: **Harga & Stok** ditambah **Pesanan Supply Chain** (Harga Partai, Minimal Order, Lama Pengerjaan), yang boleh kosong.
  - Cara menyiapkan baru bisa diganti ke Dibuat saat dipesan setelah stoknya habis dan tidak ada produksi berjalan.
- **Satuan Besar** (boleh kosong, hanya di cabang **Supply Chain** dan **Keduanya**): untuk barang yang dijual ke usaha lain per karton, dus, atau karung.
  - Tekan **Satuan Besar** di bawah stok, pilih **Nama** (karton, dus, karung, dan lainnya), lalu isi **Isinya**, contoh 1 karton = 24 botol.
  - **Usaha lain boleh membeli per**: **Karton saja** atau **Karton atau botol**. Isi **Harga per karton**, dan **Harga per botol** kalau botol lepas juga boleh. Kedua harganya sendiri-sendiri, jadi karton bisa lebih murah.
  - **Karton saja**: **Minimal Order** diisi dalam karton, dan customer tidak bisa memesan botol lepas.
  - Stok, takaran, produksi, HPP, Kasir, dan menu QR tetap per botol. Detail produk menulis stoknya juga dalam karton, contoh "246 botol" dan "10 karton + 6 botol".
  - Isi kartonnya berubah? Ganti saja. Stok tidak berubah, dan pesanan yang sudah terbit tetap memakai isi yang lama.
- Mengubah **Stok** produk yang punya bahan butuh **Alasan Koreksi Stok**, karena hasil produksi dicatat di menu **Produksi** supaya bahannya ikut terpotong. Yang mengubah dan alasannya tersimpan.
- **Foto Produk** dan **Status Produk** (Aktif / Nonaktif).

- Setiap produk milik satu cabang. Pilih cabangnya di sidebar dulu; saat **Semua Cabang** dipilih, halaman meminta **Pilih
  Cabang** untuk menambah produk. Cabang produk tidak bisa diganti.
- Menu yang sama dipakai banyak cabang? Pakai **Salin ke Cabang** (`produk-salin-cabang`), tidak perlu mengetik ulang.
- Produk di cabang **Supply Chain** tidak tampil di **Kasir** dan menu QR. Daftar produknya menampilkan Harga Partai dan Minimal
  Order, bukan harga jual dan stok. Isian yang sudah disimpan tidak hilang saat jenis usaha cabang diganti.
- Produk yang tidak dijual lagi: **Nonaktifkan**. Tidak tampil di Kasir, menu QR, toko online, dan **Buat SO**, tetapi Sales Order yang sudah masuk tetap bisa diproduksi dan dikirim.
- "Nama produk sudah digunakan": nama itu sudah dipakai produk lain di cabang yang sama.
- "Kategori tidak ditemukan": kategori yang dipilih sudah dihapus; pilih kategori lain atau buat di menu **Kategori**.
- Stok berubah sendiri? Stok produk berkurang saat terjual di **Kasir** dan menu QR dan saat **Delivery Order** terbit, dan bertambah saat **Produksi** selesai atau penjualannya dibatalkan. Mencatat belanja di menu **Inventory & GR** tidak mengubahnya.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Tambah (multipart, field foto `photo`) | `POST /api/products` | `products/service.ts` `createProductService` |
| Daftar (`page`, `limit`, `filter`, `sort`, `order`, `search`) | `GET /api/products` | `getAllProductsService` |
| Detail | `GET /api/products/{id}` | `getProductByIdService` |
| Analitik penjualan | `GET /api/products/{id}/sales-analytics` | `products/sales-analytics.ts` `getProductSalesAnalyticsService` |
| Produk lama yang modalnya bisa dihitung otomatis | `GET /api/products/auto-costs?company_id=` | `products/auto-costs.ts` `getCostSuggestionsService` |
| **Pakai untuk N Produk** | `POST /api/products/auto-costs` | `products/auto-costs.ts` `applyAutoCostsService` |
| Salin ke cabang lain | `POST /api/products/copy` | `products/copy.ts` `startProductCopyService` (lihat `produk-salin-cabang`) |
| Ubah (multipart) | `PUT /api/products/{id}` | `updateProductService` |
| Bahan per satu produk | `GET /api/products/{id}/materials` | `products/makeable.ts` `readRecipe` |
| Hapus (soft delete) | `DELETE /api/products/{id}` | `deleteProductService` |

Membaca: semua akun usaha (dipakai Kasir dan form lain). Mengubah dan membuka analitik penjualan: butuh menu **Produk**. Karyawan hanya melihat cabangnya.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `company_id` | Tidak | cabang milik usaha | kosong = Pusat; tidak bisa diubah |
| `name` | Ya | unik per cabang | |
| `category` | Ya | | nama kategori (teks) |
| `category_id` | Ya | id `flex_params` yang ada | kategori `CATEGORY_OWNER` dari cabang yang sama |
| `unit` | Ya | | satuan |
| `cost_price` | Tidak | angka, default 0 | DECIMAL(12,2). Diabaikan saat mengubah produk yang modalnya otomatis |
| `auto_cost` | Tidak | `true` / `false` | `true` = Otomatis dari bahan. Kosong = belum pernah dipilih, jadi ditawarkan |
| `extra_cost` | Tidak | rupiah, bilangan bulat, minimal 0 | Biaya Lain per satuan |
| `sell_price` | Tidak | angka, default 0 | DECIMAL(12,2). 0 = hanya dijual partai: tidak ada di menu QR dan ditolak di Kasir |
| `stock` | Tidak | bilangan bulat, default 0 | stok awal; diabaikan untuk produk Dibuat saat dipesan |
| `made_to_order` | Tidak | default false | `true` = Dibuat saat dipesan |
| `bulk_price` | Tidak | lebih dari 0 | Harga Partai, DECIMAL(12,2). Ini dan dua isian berikut: dikosongkan = null, tidak dikirim = tidak berubah |
| `pack_unit`, `pack_size` | Tidak | nama maks. 50 karakter; isi bilangan bulat, minimal 2 | Satuan besar, contoh karton isi 24. Diisi atau dikosongkan berdua |
| `pack_price` | Tidak | lebih dari 0 | Harga partai per satuan besar. `bulk_price` kosong dengan `pack_price` terisi = dijual per satuan besar saja |
| `min_order` | Tidak | bilangan bulat, minimal 1 | Minimal Order, selalu dalam satuan kecil |
| `lead_time_days` | Tidak | bilangan bulat, minimal 1 | Lama Pengerjaan (hari) |
| `description` | Tidak | | |
| `active` | Tidak | default true | |
| `photo` | Tidak | file, maks. 10 MB | disimpan sebagai `files` `ref_type = FILE_PRODUCT` |

## Alur

1. Cek `name`, `category`, `category_id`, `unit` terisi; kategori ada.
2. Tentukan usaha dan `company_code` requester; nama produk belum dipakai di cabang itu.
3. SKU dari naming series `PRODUCT` (urut per usaha + tahun + kode company).
4. Foto (bila ada) diunggah jadi dokumen; produk disimpan.
5. Daftar: `search` mencari di nama dan SKU (tanpa beda huruf besar/kecil); respons membawa `total_active` dan
   `total_inactive` (dihitung tanpa filter status).
6. Ubah: nama baru dicek unik; foto diganti atau ditambah. Hapus: foto ikut dihapus, produk di-soft-delete.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field wajib kosong | `Validasi gagal` + `Nama produk wajib diisi` / `Kategori wajib diisi` / `Category ID wajib diisi` / `Satuan wajib diisi` | 400 | `products/service.ts` |
| 2 | Kategori tidak ada / dari cabang lain | `Kategori tidak ditemukan` | 404 | `products/service.ts` |
| 3 | Nama dipakai | `Nama produk sudah digunakan` (field `name`) | 409 | `products/service.ts` |
| 4 | Produk tidak ada / beda usaha | `Produk tidak ditemukan` | 404 | `products/service.ts` |
| 5 | Diskon promo negatif | `Validasi gagal` + `Diskon promo tidak boleh negatif` | 400 | `products/model.ts` |
| 6 | Ganti cabang | `Validasi gagal` + `Cabang tidak dapat diubah setelah dibuat` | 400 | `access/service.ts` |
| 7 | Harga partai 0, negatif, atau bukan angka | `Validasi gagal` + `Harga partai harus lebih dari 0` | 400 | `products/supply.ts` |
| 8 | Minimal order bukan bilangan bulat ≥ 1 | `Validasi gagal` + `Minimal order harus bilangan bulat, paling sedikit 1` | 400 | `products/supply.ts` |
| 9 | Lama pengerjaan bukan bilangan bulat ≥ 1 | `Validasi gagal` + `Lama pengerjaan harus bilangan bulat, paling sedikit 1 hari` | 400 | `products/supply.ts` |
| 11 | Diganti ke Dibuat saat dipesan selagi stoknya ada | `Produk ini masih punya stok {jumlah} {satuan}. Cara menyiapkan bisa diganti sesudah stoknya habis.` | 409 | `products/guards.ts` |
| 12 | Stok produk yang punya bahan diubah tanpa alasan | `Validasi gagal` + `Alasan koreksi stok wajib diisi` | 400 | `products/guards.ts` |
| 13 | Hapus produk yang ada di Sales Order berjalan | `Produk ini masih ada di {nomor SO} yang belum selesai. Nonaktifkan saja produknya.` | 409 | `products/guards.ts` |
| 14 | Hapus produk yang sedang diproduksi | `Produk ini masih diproduksi. Selesaikan atau batalkan produksinya dulu.` | 409 | `products/guards.ts` |
| 15 | Biaya lain negatif atau berkoma | `Validasi gagal` + `Biaya lain harus dalam rupiah, minimal 0` | 400 | `products/service.ts` |
| 16 | Satuan besar tidak lengkap | `Validasi gagal` + `Nama satuan besar wajib diisi` / `Isi 1 {satuan besar} wajib diisi` / `Isi satuan besarnya dulu` (harga tanpa satuan besar) | 400 | `products/supply.ts` |
| 17 | Isi atau harga satuan besar salah | `Validasi gagal` + `Isi satuan besar harus bilangan bulat, paling sedikit 2` / `Harga satuan besar harus lebih dari 0` | 400 | `products/supply.ts` |
| 18 | Nama satuan besar sama dengan satuannya | `Validasi gagal` + `Satuan besar harus berbeda dari satuannya` | 400 | `products/supply.ts` |
| 10 | Diganti ke Dibuat saat dipesan selagi produksinya berjalan | `Produk ini masih diproduksi. Selesaikan atau batalkan produksinya dulu.` | 409 | `products/service.ts` |

## Aturan bisnis

- Nama produk unik per cabang; SKU tidak bisa diketik (selalu dari sistem).
- Modal otomatis dihitung ulang setiap harga, takaran, atau sisa bahannya berubah. Penjualan yang sudah tercatat tidak ikut berubah.
- Gaji bulanan dan sewa tidak termasuk modal produk.
- Satu produk hanya boleh ikut satu promo yang sedang berjalan (lihat `promo-kelola`).
- Produk yang dihapus tidak muncul lagi di daftar, tetapi nomor SKU-nya tidak dipakai ulang.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `products` | baris baru | — → ada | Tambah |
| `naming_series` | `seq` (`PRODUCT`) | n → n+1 | Tambah |
| `files` | foto | — → ada / diganti / dihapus | Tambah, ubah, hapus |
| `products` | `stock` | berkurang | Transaksi Kasir atau QR lunas, Delivery Order terbit |
| `products` | `stock` | bertambah | Produksi selesai, transaksi atau Delivery Order dibatalkan |
| `products` | `cost_price` | lama → hasil hitungan | Modal otomatis: harga, takaran, atau sisa bahan berubah, dan produksi selesai |
| `products` | `deleted_at` | null → terisi | Hapus |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/products -H 'Authorization: Bearer <token>' \
  -F name='Kopi Americano' -F category='Kopi' -F category_id='<id kategori>' -F unit='gelas' \
  -F cost_price=8000 -F sell_price=18000 -F stock=50 -F photo=@americano.jpg
```

## Respons

```json
{"status":"success","message":"Produk berhasil dibuat","data":{"id":"<uuid>","sku":"PROD/2026/K7QD/0000001",
 "name":"Kopi Americano","category":"Kopi","unit":"gelas","cost_price":8000,"sell_price":18000,"stock":50,
 "active":true,"promo_id":null,"photo_url":"http://localhost:4000/files/<file>"}}
```

Daftar: `Berhasil mengambil data produk` dengan `total_active`, `total_inactive`, `data`, `meta`. Lainnya:
`Berhasil mengambil detail produk`, `Produk berhasil diupdate`, `Produk berhasil dihapus`.

## Data yang dicek

`products` (`owner_id`, `company_id`, `sku`, `name`, `category_id`, `stock`, `active`, `promo_id`, `promo_discount`),
`naming_series` (`type_naming_series = PRODUCT`), `flex_params` (kategori).

```relasi
Produk | membuka | /product
Produk — tombol Tambah Produk | memanggil | POST /api/products
Produk | membutuhkan | Kategori produk
Kategori produk | diatur di | Kategori
Harga partai | bagian dari | Produk
Minimal order | bagian dari | Produk
Lama pengerjaan | bagian dari | Produk
Satuan besar | bagian dari | Produk
Satuan besar | sama dengan | Karton
Harga modal | bagian dari | Produk
Harga modal | sama dengan | HPP
Harga modal | membutuhkan | Harga bahan
Nama produk sudah digunakan | ditolak bila | Aturan: nama produk unik per cabang
SKU | bagian dari | Produk
SKU | sama dengan | Kode produk
```
