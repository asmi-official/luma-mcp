# Salin produk ke cabang lain — luma-backend-projek

## Ringkas

Menyalin produk satu cabang ke satu atau banyak cabang sekaligus, beserta foto, kategori, satuan, harga, stok, dan deskripsinya.
Salinan menyimpan id produk asalnya (`products.source_product_id`), jadi menyalin lagi memperbarui produk yang sama dan tidak
membuatnya dobel, walau namanya sudah diganti.

## Untuk user

Menu **Produk**, buka cabang asalnya, lalu **Salin ke Cabang**. Untuk satu produk: menu aksi > **Salin ke Cabang Lain**.
Tombolnya hanya muncul kalau cabang yang bisa dibuka lebih dari satu.

- **Kategorinya harus sudah ada di cabang tujuan.** Salin kategorinya dulu di **Data Master → Kategori > Salin ke Cabang**
  (`kategori-salin-cabang`). Produk yang kategorinya belum ada di sana dilewati: tidak dibuat dan tidak diperbarui. Laporannya
  menyebut kategori mana yang belum ada di tiap cabang dan berapa produknya, dengan tautan **Buka Kategori**.
- **Tidak perlu menunggu.** Form langsung tertutup dan pengguna bebas membuka menu lain. Halaman **Produk** menampilkan kartu loading
  dengan persennya sampai 100%, lalu satu baris kabar selesai. **Lihat Detail**, di baris itu atau di lonceng notifikasi, membuka form
  **Salin ke Cabang** dengan hasil per cabang, kategori yang belum ada, dan tombol **Buka Kategori** di atasnya (tutup dengan X). Kuning berarti ada yang dilewati, hijau selesai, merah gagal.
- Selama masih berjalan, tombolnya menjadi **Sedang Menyalin** dan salin produk berikutnya menunggu. Salin kategori tidak ikut menunggu.
- **Produk yang disalin**: **Semua produk** atau **Pilih produk**. **Ke cabang**: boleh lebih dari satu;
  mulai 6 cabang ada kotak **Cari cabang...**.
- **Produk yang sudah ada di sana**: **Perbarui** menyamakan nama, foto, kategori, satuan, dan deskripsi dengan cabang asal.
  **Lewati** hanya memasukkan produk baru.
- **Harga produk yang sudah ada** (muncul bila **Perbarui**): **Harga cabang tetap** untuk harga yang beda tiap wilayah, atau
  **Samakan harga** (harga jual, modal, dan partai ikut cabang asal; harga yang kosong di asal tidak mengosongkan harga di cabang tujuan; modal yang otomatis di cabang tujuan tidak diganti).
- Produk yang baru di cabang tujuan tersalin lengkap dengan harga dan stoknya. Stok produk yang sudah ada tidak pernah berubah.
- Yang tidak ikut: promo, bahan di **Inventory**, pengeluaran, dan riwayat penjualan, karena tiap cabang punya sendiri. Role
  berlaku untuk seluruh usaha, jadi tidak perlu disalin. SKU cabang tujuan dibuat baru.
- Perubahan tidak otomatis ikut ke cabang lain: ubah di satu cabang, lalu salin lagi dengan **Perbarui**.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Salin | `POST /api/products/copy` | `products/copy.ts` `startProductCopyService`, `copy-jobs/service.ts` `runCopyJob`, `utils/copy-plan.ts` `planCopies` |
| Persen yang berjalan | `GET /api/copy-jobs/running` | `copy-jobs/service.ts` `getRunningCopiesService` |
| Hasil satu salinan | `GET /api/copy-jobs/{id}` | `copy-jobs/service.ts` `getCopyService` |

Butuh menu **Produk**. Karyawan hanya bisa menyalin dari dan ke cabang yang dikelolanya.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `from_company_id` | Ya | cabang yang boleh dikelola | cabang asal |
| `company_ids` | Ya | minimal 1, berbeda dari asal | cabang tujuan |
| `product_ids` | Tidak | minimal 1 bila dikirim, milik cabang asal | tidak dikirim = semua produk |
| `update_existing` | Tidak | default false | true = perbarui yang sudah ada |
| `update_price` | Tidak | default false | harga produk yang sudah ada ikut disamakan |

## Alur

1. Cek cabang asal, cabang tujuan, dan produknya, catat salinannya, lalu balas. Langkah berikutnya berjalan di latar belakang.
2. Di tiap cabang tujuan, produk dicocokkan dari produk asalnya, lalu dari namanya untuk produk yang dibuat sendiri.
3. Kategori dicocokkan dari kategori asalnya, lalu dari namanya. Kategori tidak pernah dibuat di sini; produk yang kategorinya
   belum ada di cabang tujuan dilewati.
4. Foto digandakan, jadi menghapus satu produk tidak menghilangkan foto di cabang lain.
5. Produk baru dibuat, produk yang sudah ada diperbarui (bila `update_existing`) atau dilewati.
6. Notifikasi "sedang disalin" berganti menjadi hasilnya.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Cabang tujuan kosong | `Validasi gagal` + `Pilih minimal 1 cabang` | 400 | `access/copy-branches.ts` |
| 2 | Tujuan sama dengan asal | `Validasi gagal` + `Cabang tujuan harus berbeda dari cabang asal` | 400 | `access/copy-branches.ts` |
| 3 | `product_ids` kosong | `Validasi gagal` + `Pilih minimal 1 produk` | 400 | `access/copy-branches.ts` |
| 4 | Cabang asal tidak punya produk | `Validasi gagal` + `Cabang asal belum punya produk` | 400 | `products/copy.ts` |
| 5 | Lebih dari 1.000 salinan sekali kirim | `Validasi gagal` + `Sekali salin maksimal 1.000 produk. Kurangi produk atau cabangnya.` | 400 | `products/copy.ts` |
| 6 | Cabang bukan miliknya | `Cabang tidak ditemukan` | 404 | `access/copy-branches.ts` |
| 7 | Produk bukan dari cabang asal | `Produk tidak ditemukan` | 404 | `products/copy.ts` |
| 8 | Salin produk lain di usaha ini masih berjalan | `Salin produk sebelumnya masih berjalan. Tunggu sampai selesai, lalu coba lagi.` | 409 | `copy-jobs/service.ts` |

## Aturan bisnis

- Satu kali salin adalah satu transaksi database: kalau satu produk gagal disimpan, seluruh salinan di semua cabang dibatalkan
  dan notifikasinya menjadi **Produk gagal disalin**. Server yang dimulai ulang di tengah jalan juga membatalkannya.
- Produk selalu punya kategori milik cabangnya sendiri, karena itu yang kategorinya belum ada dilewati.
- Salinan dari salinan tetap menunjuk produk paling awal, jadi menyalin bolak-balik antar cabang tidak membuat dobel.
- Nama yang di cabang tujuan sedang dipakai produk lain tidak ditimpa: produk yang diperbarui tetap memakai nama lamanya,
  dan produk baru dengan nama itu dilewati.
- Status Aktif/Nonaktif ikut saat dibuat, tetapi tidak diubah saat diperbarui.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `products` | baris baru, `source_product_id` | — → ada | Produk belum ada di cabang tujuan |
| `products` | nama, kategori, satuan, deskripsi, foto | lama → sama dengan asal | `update_existing` |
| `products` | `cost_price`, `sell_price` | lama → sama dengan asal | `update_existing` dan `update_price` |
| `notifications` | `type` | — → `PRODUCT_COPY_RUNNING` | Salinan mulai |
| `notifications` | `type`, `details` | `PRODUCT_COPY_RUNNING` → `PRODUCT_COPY_DONE` / `PRODUCT_COPY_SKIPPED` / `PRODUCT_COPY_FAILED` | Selesai / ada kategori yang belum ada / gagal |
| `files` | foto | — → ada / diganti | Produk punya foto |
| `naming_series` | `seq` (`PRODUCT`) | bertambah sebanyak produk baru | Produk baru |

## Contoh request

```json
{"from_company_id":"<pusat>","company_ids":["<cabang A>","<cabang B>"],"update_existing":true,"update_price":false}
```

## Respons

Balasan langsung, sebelum salinannya selesai (HTTP 202):

```json
{"status":"success","message":"Produk sedang disalin. Hasilnya muncul di notifikasi.","data":{"id":"<id salinan>"}}
```

Hasilnya, dari `GET /api/copy-jobs/<id salinan>` atau `details` notifikasinya:

```json
{"status":"success","message":"Berhasil mengambil salinan","data":{"id":"<id salinan>","kind":"PRODUCT","status":"skipped","message":"Dari Pusat ke 1 cabang: 12 produk baru, 5 diperbarui, 3 dilewati. 3 di antaranya karena kategorinya belum ada di cabang tujuan.",
 "source_name":"Pusat","results":[{"company_id":"<cabang A>","company_name":"Cabang A",
 "copied":12,"updated":5,"skipped":3,"without_category":3,"missing_categories":[{"name":"Minuman","products":3}]}]}}
```

`status`: `running` (dengan `progress` persen), `done`, `skipped` (selesai, ada yang kategorinya belum ada), atau `failed` (alasannya di `message`, tidak ada yang berubah).

`skipped` = semua yang dilewati; `without_category` = di antaranya yang dilewati karena kategorinya belum ada di cabang itu, dirinci di `missing_categories`.

## Data yang dicek

`products` (`company_id`, `source_product_id`, `name`), `flex_params` (kategori), `files` (`ref_type = FILE_PRODUCT`).

```relasi
Produk — tombol Salin Produk | memanggil | POST /api/products/copy
Salin produk | menyimpan data di | products
Salin produk | menyimpan data di | notifications
Salin produk | membutuhkan | Cabang
Salin produk | membutuhkan | Kategori produk
Produk hasil salin | bagian dari | Produk
```
