# Master data serbaguna (flex params): kategori, menu, role, metode bayar — luma-backend-projek

## Ringkas

Tabel `flex_params` menyimpan banyak jenis master data, dibedakan oleh `type_param`. Baris bisa bertingkat lewat
`header_id` (`level` dihitung server). Jenis yang dipakai aplikasi:

| `type_param` | Isi | Dikelola di |
|---|---|---|
| `CATEGORY_OWNER` | Kategori produk milik usaha | Menu **Data Master → Kategori** |
| `ROLE_OWNER` | Role pengguna milik usaha | Menu **Data Master → Role Pengguna** (`role-pengguna`) |
| `MENU_APP_LUMA` | Menu sidebar aplikasi (bertingkat: grup → menu → submenu) | Diisi admin Luma |
| `PAYMENT_METHODS` | Jenis metode bayar (Tunai, QRIS, Virtual Account, E-Wallet) | Diisi admin Luma; dipakai `metode-pembayaran` |
| `SOCIAL_PLATFORMS` | Platform sosial media (Instagram, Facebook, TikTok, ...) | Diisi admin Luma; dipakai `pemasaran-akun-sosial-media` |
| `UNIT` | Satuan barang (kg, gram, liter, pcs, ...) dengan `conversion` ke satuan dasarnya (`header_id`) | Bawaan Luma, terkunci; dipakai `inventori-stok-masuk` |
| `TRANSACTION_SOURCE` | Asal transaksi (sekarang LUMA) | Bawaan Luma, terkunci; dipakai `transaksi-kasir` |
| `VA_BANK` | Bank Virtual Account + logo | Bawaan Luma, terkunci |
| `EWALLET` | E-wallet (GoPay, ShopeePay, OVO, DANA) + logo | Bawaan Luma, terkunci |
| `CONTENT_CATEGORIES` | Kategori konten pemasaran (bawaan Luma `owner_id` kosong, atau milik usaha) | Menu **Kategori Konten** (`pemasaran-kategori-konten`) |

Jenis yang namanya berakhiran `_OWNER` wajib punya `value_param` unik: role per usaha, kategori per cabang.

## Untuk user

Menu **Kategori** (`/data-master/kategori`, "Kelola kategori produk & layanan untuk katalog bisnis Anda."): kartu
kategori dengan ringkasan **Total Kategori**, **Kategori Aktif**, **Item Terkategori**. Tambah kategori: isi nama
(contoh "Kopi"), deskripsi, ikon dan warna, status Aktif/Nonaktif.

- Kategori milik satu cabang, seperti produknya. Karyawan butuh menu **Kategori** untuk mengubahnya.
- Kategori yang sama dipakai banyak cabang? Pakai **Salin ke Cabang** (`kategori-salin-cabang`), tidak perlu mengetik ulang.
- "Value param sudah digunakan untuk type param ini": nama kategori itu sudah ada di cabang ini, atau nama role itu sudah ada di
  usaha Anda.

## Pemicu

| Aksi | API | Login |
|---|---|---|
| Buat (opsional foto, field `photo`) | `POST /api/flex-params` | Ya |
| Buat banyak (`items` JSON array + file) | `POST /api/flex-params/bulk` | Ya |
| Salin kategori ke cabang lain | `POST /api/flex-params/categories/copy` (lihat `kategori-salin-cabang`) | Ya |
| Daftar (filter/sort/paginasi) | `GET /api/flex-params` | Ya |
| Daftar per jenis | `GET /api/flex-params/type/{type_param}` | Ya |
| Daftar per induk | `GET /api/flex-params/header/{header_id}` | Ya |
| Detail | `GET /api/flex-params/{id}` | Ya |
| Ubah (opsional ganti foto) | `PUT /api/flex-params/{id}` | Ya |
| Hapus (+ hapus foto) | `DELETE /api/flex-params/{id}` | Ya |

Sumber: `flex-params/route.ts`, `flex-params/controller.ts`, `flex-params/service.ts`.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `type_param` | Ya | jenis master |
| `value_param` | Ya | nama/nilai (mis. "Kopi", "Kasir") |
| `description` | Tidak | |
| `header_id` | Tidak | induk; harus ada; tidak boleh dirinya sendiri |
| `icon`, `color_icon`, `color_bg_icon` | Tidak | tampilan kartu/menu |
| `active` | Tidak | |

`owner_id` dan `level` tidak dikirim client: owner dari requester (Owner → dirinya, lainnya → `header_id`), level =
level induk + 1 (tanpa induk = 1).

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | `header_id` tidak ada | `Validasi gagal` + `header_id tidak ditemukan` | 400 | `flex-params/service.ts` |
| 2 | `header_id` = dirinya | `Validasi gagal` + `header_id tidak boleh mengacu pada dirinya sendiri` | 400 | `flex-params/service.ts` |
| 3 | Nama dobel (jenis `*_OWNER`) | `Value param sudah digunakan untuk type param ini` (field `value_param`) | 409 | `flex-params/service.ts` |
| 4 | Data tidak ada | `Flex param tidak ditemukan` | 404 | `flex-params/service.ts`, `controller.ts` |
| 5 | Bulk: `items` bukan JSON array | `Validasi gagal` + `items harus berupa JSON array yang valid` | 400 | `flex-params/controller.ts` |
| 6 | Bulk: `items` kosong | `Validasi gagal` + `items wajib diisi minimal 1 data` | 400 | `flex-params/controller.ts` |
| 7 | Field model kosong | `Validasi gagal` + `Type param wajib diisi` / `Value param wajib diisi` / ... | 400 | `flex-params/model.ts` |
| 8 | Membuat, mengubah, atau menghapus master yang dipakai semua usaha (selain `*_OWNER`) | `Data master ini dipakai semua usaha, jadi tidak dapat diubah lewat API` | 403 | `flex-params/service.ts` |
| 9 | Karyawan tanpa menu Kategori, atau mengubah jenis lain | `Role Anda tidak punya akses untuk mengubah data ini` | 403 | `flex-params/service.ts` |

## Aturan bisnis

- Foto disimpan sebagai dokumen `files` (`ref_type = FILE_FLEX_PARAM`); hapus flex param ikut menghapus fotonya.
- Daftar berisi master bersama dan data milik usaha sendiri; kategori karyawan hanya dari cabang yang boleh dikelolanya. Data usaha
  lain dibalas `Flex param tidak ditemukan`.
- Mengganti nama kategori produk ikut mengganti nama kategori di produknya.
- Kategori Konten diubah lewat `pemasaran-kategori-konten`, bukan alamat ini.
- Sidebar aplikasi mengambil semua menu `MENU_APP_LUMA` yang `active = true` (maks. 100) dan menyusunnya per
  `header_id`, lalu hanya menampilkan menu yang boleh dibuka role; bila kosong, memakai susunan menu bawaan.

## Respons

`Flex param berhasil dibuat` (201), `<n> flex param berhasil dibuat` (bulk), `Berhasil mengambil data flex params`,
`Berhasil mengambil flex params by type`, `Berhasil mengambil flex params by header id`, `Berhasil mengambil flex param`,
`Flex param berhasil diupdate`, `Flex param berhasil dihapus`.

## Data yang dicek

`flex_params` (`type_param`, `value_param`, `owner_id`, `company_id`, `source_param_id`, `conversion`, `header_id`, `level`, `active`, `photo_url`).

```relasi
Kategori | membuka | /data-master/kategori
Kategori — tombol Tambah Kategori | memanggil | POST /api/flex-params
Value param sudah digunakan untuk type param ini | ditolak bila | Aturan: nama role unik per usaha, nama kategori unik per cabang
Kategori produk | sama dengan | CATEGORY_OWNER
Role Pengguna | sama dengan | ROLE_OWNER
Menu aplikasi | sama dengan | MENU_APP_LUMA
Flex params | berisi | Satuan
Flex params | berisi | Kategori produk
Flex params | berisi | Role Pengguna
Flex params | berisi | Menu aplikasi
```
