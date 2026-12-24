# Salin kategori ke cabang lain — luma-backend-projek

## Ringkas

Menyalin kategori produk satu cabang ke satu atau banyak cabang sekaligus: nama, deskripsi, ikon, dan warnanya. Salinan
menyimpan id kategori asalnya (`flex_params.source_param_id`), jadi menyalin lagi memperbarui kategori yang sama dan tidak
membuatnya dobel, walau namanya sudah diganti.

## Untuk user

Menu **Data Master → Kategori**, buka cabang asalnya, lalu **Salin ke Cabang**. Untuk satu kategori: menu aksi di kartunya >
**Salin ke Cabang Lain**. Tombolnya hanya muncul kalau cabang yang bisa dibuka lebih dari satu.

- **Kategori yang disalin**: **Semua kategori** atau **Pilih kategori** (daftar centang dengan kotak **Cari nama kategori...**). **Ke cabang**: boleh lebih dari satu; mulai 6 cabang
  ada kotak **Cari cabang...**.
- **Kategori yang sudah ada di sana**: **Perbarui** menyamakan nama, deskripsi, dan ikon. **Lewati** hanya memasukkan kategori baru.
- Produknya tidak ikut. Setelah kategorinya ada di cabang tujuan, salin produknya dengan **Salin ke Cabang** di menu **Produk**
  (`produk-salin-cabang`). Produk yang kategorinya belum ada di sana dilewati.
- Perubahan tidak otomatis ikut ke cabang lain: ubah di satu cabang, lalu salin lagi dengan **Perbarui**.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Salin | `POST /api/flex-params/categories/copy` | `flex-params/copy-categories.ts` `copyCategoriesService`, `utils/copy-plan.ts` `planCopies` |

Butuh menu **Kategori**. Karyawan hanya bisa menyalin dari dan ke cabang yang dikelolanya.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `from_company_id` | Ya | cabang yang boleh dikelola | cabang asal |
| `company_ids` | Ya | minimal 1, berbeda dari asal | cabang tujuan |
| `category_ids` | Tidak | minimal 1 bila dikirim, milik cabang asal | tidak dikirim = semua kategori |
| `update_existing` | Tidak | default false | true = perbarui yang sudah ada |

## Alur

1. Cek cabang asal, cabang tujuan, dan kategorinya.
2. Di tiap cabang tujuan, kategori dicocokkan dari kategori asalnya, lalu dari namanya untuk kategori yang dibuat sendiri.
3. Yang belum ada dibuat; yang sudah ada diperbarui (bila `update_existing`) atau dilewati.
4. Nama kategori di produk cabang tujuan ikut disamakan bila kategorinya berganti nama.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Cabang tujuan kosong | `Validasi gagal` + `Pilih minimal 1 cabang` | 400 | `access/copy-branches.ts` |
| 2 | Tujuan sama dengan asal | `Validasi gagal` + `Cabang tujuan harus berbeda dari cabang asal` | 400 | `access/copy-branches.ts` |
| 3 | `category_ids` kosong | `Validasi gagal` + `Pilih minimal 1 kategori` | 400 | `access/copy-branches.ts` |
| 4 | Cabang asal tidak punya kategori | `Validasi gagal` + `Cabang asal belum punya kategori` | 400 | `flex-params/copy-categories.ts` |
| 5 | Lebih dari 1.000 salinan sekali kirim | `Validasi gagal` + `Sekali salin maksimal 1.000 kategori. Kurangi kategori atau cabangnya.` | 400 | `flex-params/copy-categories.ts` |
| 6 | Cabang bukan miliknya | `Cabang tidak ditemukan` | 404 | `access/copy-branches.ts` |
| 7 | Kategori bukan dari cabang asal | `Kategori tidak ditemukan` | 404 | `flex-params/copy-categories.ts` |
| 8 | Role tanpa menu Kategori | `Role Anda tidak punya akses ke menu ini` | 403 | `middlewares/require-menu.ts` |

## Aturan bisnis

- Salinan dari salinan tetap menunjuk kategori paling awal.
- Nama yang di cabang tujuan sedang dipakai kategori lain tidak ditimpa: kategori yang diperbarui tetap memakai nama lamanya,
  dan kategori baru dengan nama itu dilewati.
- Status Aktif/Nonaktif ikut saat dibuat, tetapi tidak diubah saat diperbarui.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `flex_params` | baris baru, `source_param_id` | — → ada | Kategori belum ada di cabang tujuan |
| `flex_params` | nama, deskripsi, ikon, warna | lama → sama dengan asal | `update_existing` |
| `products` | `category` | nama lama → nama baru | Kategorinya berganti nama |

## Contoh request

```json
{"from_company_id":"<pusat>","company_ids":["<cabang A>","<cabang B>"],"update_existing":true}
```

## Respons

```json
{"status":"success","message":"Kategori berhasil disalin","data":[{"company_id":"<cabang A>","company_name":"Cabang A",
 "copied":3,"updated":1,"skipped":0}]}
```

## Data yang dicek

`flex_params` (`type_param = CATEGORY_OWNER`, `company_id`, `source_param_id`, `value_param`), `products` (`category_id`, `category`).

```relasi
Kategori — tombol Salin Kategori | memanggil | POST /api/flex-params/categories/copy
Salin kategori | menyimpan data di | flex_params
Salin kategori | membutuhkan | Cabang
Kategori hasil salin | bagian dari | Kategori produk
```
