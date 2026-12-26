# Kategori konten (gaya caption) — luma-backend-projek

## Ringkas

Kategori konten mengarahkan **gaya caption** yang ditulis AI (formal, promo, edukasi, ...); tidak memengaruhi gambar.
Disimpan sebagai `flex_params` `CONTENT_CATEGORIES`: **bawaan Luma** (`owner_id` kosong, untuk semua usaha, tidak bisa
diubah) dan **buatan usaha**. Deskripsi kategori adalah arahan yang dibaca AI.

## Untuk user

Menu **Pemasaran → Kategori Konten** (`/pemasaran/kategori-konten`): "Kategori mengarahkan gaya caption (formal, promo,
edukasi...). Kategori tidak memengaruhi gambar." Tambah: nama (contoh "Promo Lebaran") dan arahan (contoh "hangat dan
kekeluargaan, sebut diskon 20%, tanpa bahasa gaul"). "Tambah di sini, atau ketik nama kategori baru langsung saat
membuat konten: kategori itu otomatis tersimpan."

- Kategori bawaan Luma tampil di semua cabang; kategori buatan sendiri milik satu cabang.
- Membuat/mengubah kategori: **Owner**, atau role yang diberi menu **Kategori Konten** di **Role Pengguna**.
  Lainnya: "Kamu tidak punya akses menu Kategori Konten untuk membuat atau mengubah kategori".
- "Kategori bawaan Luma tidak bisa diubah".
- "Kategori sudah ada": nama itu sudah ada (bawaan atau buatan usaha, tanpa beda huruf besar/kecil).

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar (bawaan dulu, + `can_manage`) | `GET /api/marketing-content-categories` | `marketing-content-categories/service.ts` |
| Tambah | `POST /api/marketing-content-categories` | idem |
| Ubah (nama, arahan, `active`) | `PUT /api/marketing-content-categories/{id}` | idem |
| Hapus | `DELETE /api/marketing-content-categories/{id}` | idem |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Tanpa akses menu | `Kamu tidak punya akses menu Kategori Konten untuk membuat atau mengubah kategori` | 403 |
| 2 | Nama kosong / > 100 | `Validasi gagal` + `Nama kategori wajib diisi` / `Maksimal 100 karakter` | 400 |
| 3 | Arahan bukan teks / > 500 | `Validasi gagal` + `Harus berupa teks` / `Maksimal 500 karakter` | 400 |
| 4 | Nama sudah ada | `Kategori sudah ada` (field `name`: `Kategori "<nama>" sudah ada`) | 409 |
| 5 | Kategori tidak ada / milik usaha lain | `Kategori tidak ditemukan` | 404 |
| 6 | Ubah kategori bawaan | `Kategori bawaan Luma tidak bisa diubah` | 403 |
| 7 | `active` bukan boolean | `Validasi gagal` + `active harus true atau false` | 400 |

Sumber: `marketing-content-categories/service.ts`.

## Data yang dicek

`flex_params` (`type_param = CONTENT_CATEGORIES`, `owner_id` null = bawaan, `value_param`, `description`, `active`).

```relasi
Kategori Konten | membuka | /pemasaran/kategori-konten
Kategori konten | sama dengan | CONTENT_CATEGORIES
Kategori konten | diatur di | Kategori Konten
Kamu tidak punya akses menu Kategori Konten untuk membuat atau mengubah kategori | ditolak bila | Aturan: kategori konten butuh akses menu Kategori Konten
Aturan: kategori konten butuh akses menu Kategori Konten | diatur di | Role Pengguna
Kategori bawaan Luma tidak bisa diubah | ditolak bila | Aturan: kategori bawaan Luma hanya baca
Kategori konten | dibedakan dengan | Kategori produk
```
