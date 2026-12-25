# Brief brand dan pustaka aset pemasaran — luma-backend-projek

## Ringkas

**Brief** adalah data brand yang dibaca AI sebelum membuat gambar dan menulis caption: nama brand, deskripsi, target
pembeli, warna brand, hashtag, catatan untuk AI, dan aset gambar (**logo** / **foto produk** /
**contoh gaya**). Isi brief diberi `version`
yang naik setiap kali isinya berubah. **Pustaka Aset** adalah folder berisi gambar/video contoh (referensi gaya) yang
bisa dipilih saat membuat konten.

## Untuk user

Menu **Pemasaran → Brief & Aset** (`/pemasaran/brief`): "Isi data brand, foto produk, dan target pembeli sekali saja. AI
memakainya untuk setiap konten promosi." Form brief:
- **Tentang Brand**: nama brand, deskripsi, target pembeli.
- **Tampilan Brand**: warna ("Warna dipakai AI untuk latar, tulisan, dan dekorasi gambar.").
- **Logo, Foto Produk & Contoh Gaya**: unggah gambar, atau pilih produk yang sudah punya foto ("Cari produk yang punya
  foto..."). **Contoh Gaya** berisi 1 sampai 3 poster brand sendiri; AI meniru gayanya di setiap gambar supaya seragam.
- **Catatan untuk AI** ("Dibaca AI sebelum membuat gambar dan menulis caption."). Gaya bahasa caption diatur lewat
  **Kategori Konten** saat membuat konten.

Brief bisa **Aktifkan** / **Nonaktifkan**, **Edit**, **Hapus**.

Menu **Pemasaran → Pustaka Aset** (`/pemasaran/pustaka-aset`): "Buat folder dulu, mis. Referensi Promo atau Feed Lebaran,
lalu unggah gambar dan video contoh ke dalamnya." Aksi aset: **Ganti Nama**, **Pindahkan**, **Hapus**; filter **Gambar** /
**Video**.

- "Nama brand sudah dipakai": brand dengan nama itu sudah ada di usaha Anda.
- Data pemasaran milik satu cabang: pilih cabangnya di sidebar dulu (**Pilih Cabang**). Cabang tidak bisa diganti setelah dibuat.
- Brief hanya bisa memakai foto produk cabang yang sama; aset mengikuti cabang foldernya.
- "Produk <nama> belum punya foto": tambahkan foto di menu **Produk** dulu.
- "Folder masih berisi <n> aset": pindahkan atau hapus asetnya dulu.
- File aset: JPG, PNG, WEBP, GIF, MP4, MOV, WEBM, maks. 100 MB. Aset brief (logo/foto produk) harus gambar.

## Pemicu

| Aksi | API |
|---|---|
| Brief: tambah / daftar / detail / ubah / hapus | `POST`/`GET /api/marketing-briefs`, `GET`/`PUT`/`DELETE /api/marketing-briefs/{id}` |
| Aset brief: tambah (file `file` atau `product_id`) | `POST /api/marketing-briefs/{id}/assets` |
| Aset brief: ubah / hapus | `PUT`/`DELETE /api/marketing-briefs/{id}/assets/{assetId}` |
| Folder: daftar / tambah / ganti nama / hapus | `GET`/`POST /api/marketing-asset-folders`, `PUT`/`DELETE /api/marketing-asset-folders/{id}` |
| Aset pustaka: daftar (`folder_id`, `media_type`, `search`) / unggah / ubah (nama, folder) / hapus | `GET`/`POST /api/marketing-assets`, `PUT`/`DELETE /api/marketing-assets/{id}` |

Semua butuh login; data dibatasi ke usaha. Sumber: `marketing-briefs/service.ts`, `marketing-assets/service.ts`.

## Input brief

| Field | Wajib | Aturan |
|---|---|---|
| `brand_name` | Ya | maks. 150, unik per cabang (tidak peduli huruf besar/kecil) |
| `company_id` | Tidak | cabang milik usaha; kosong = Pusat; tidak bisa diubah |
| `description` | Tidak | maks. 3000 |
| `target_audience` | Tidak | maks. 500 |
| `brand_colors` | Tidak | daftar hex (`#4e5bd6`), maks. 30 |
| `hashtags` | Tidak | daftar teks, maks. 30; disimpan tanpa spasi dan diawali `#` |
| `notes` | Tidak | maks. 2000 |
| `is_active` | Tidak | |

Aset brief: `kind` (`logo` / `foto_produk` / `contoh_gaya`), `name` (maks. 150), `product_id`, `position` (bulat ≥ 0), `is_active`.

## Aturan bisnis

- **Contoh Gaya** (`contoh_gaya`): poster brand sendiri. Maks. 3 pertama dikirim ke pembuat gambar untuk setiap gambar,
  slide, dan Story brief itu, supaya latar, huruf, ilustrasi, dan hiasannya terlihat satu seri; teks dan objeknya tetap
  baru. Hasilnya mirip, tidak persis sama. Tidak dipakai untuk video.
- `version` naik hanya bila isi (nama, deskripsi, target, warna, hashtag, catatan) benar-benar berubah; aktif/nonaktif
  tidak dihitung. Konten yang dibuat AI mencatat versi brief yang dipakai.
- Aset brief dari produk meminjam foto produk (tidak menyalin); file milik aset sendiri dihapus saat aset dihapus atau
  diganti, foto produk tidak disentuh.
- Menghapus brief ikut menghapus aset-asetnya.
- Folder yang masih berisi aset tidak bisa dihapus. Thumbnail hanya untuk video dan harus gambar.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Nama brand kosong | `Validasi gagal` + `Nama brand wajib diisi` | 400 | `marketing-briefs/service.ts` |
| 2 | Teks terlalu panjang | `Validasi gagal` + `Maksimal <n> karakter` | 400 | idem |
| 3 | Daftar bukan teks / > 30 | `Validasi gagal` + `Harus berupa daftar teks` / `Maksimal 30 isian` | 400 | idem |
| 4 | Warna salah | `Validasi gagal` + `Warna "<nilai>" tidak valid, gunakan format hex seperti #4e5bd6` | 400 | idem |
| 5 | Nama brand dipakai | `Nama brand sudah dipakai` (field `brand_name`: `Nama brand sudah dipakai brief lain`) | 409 | idem |
| 6 | Brief tidak ada | `Brief tidak ditemukan` | 404 | idem |
| 7 | Jenis aset salah | `Validasi gagal` + `Jenis aset harus salah satu dari: logo, foto_produk, contoh_gaya` | 400 | idem |
| 8 | Aset bukan gambar / tanpa sumber | `Validasi gagal` + `Aset harus berupa gambar` / `Unggah gambar atau pilih produk` | 400 | idem |
| 9 | Produk tidak ada / tanpa foto | `Validasi gagal` + `Produk tidak ditemukan` / `Produk <nama> belum punya foto` | 400 | idem |
| 10 | Lepas produk tanpa gambar pengganti | `Validasi gagal` + `Unggah gambar pengganti sebelum melepas produk` | 400 | idem |
| 11 | Urutan salah | `Validasi gagal` + `Urutan harus bilangan bulat 0 atau lebih` | 400 | idem |
| 12 | Aset tidak ada | `Aset tidak ditemukan` | 404 | `marketing-briefs/service.ts`, `marketing-assets/service.ts` |
| 13 | Folder kosong / tidak ada | `Validasi gagal` + `Folder wajib dipilih` / `Folder tidak ditemukan`; `Folder tidak ditemukan` (404) | 400/404 | `marketing-assets/service.ts` |
| 14 | Nama folder dipakai | `Nama folder sudah dipakai` (field `name`: `Nama folder sudah dipakai folder lain`) | 409 | idem |
| 15 | Hapus folder berisi aset | `Folder masih berisi aset` (`Folder masih berisi <n> aset. Pindahkan atau hapus asetnya dulu.`) | 409 | idem |
| 16 | Unggah tanpa file / tipe salah | `Validasi gagal` + `Pilih gambar atau video` / `Aset harus berupa gambar atau video` | 400 | idem |
| 17 | Thumbnail salah | `Validasi gagal` + `Thumbnail hanya untuk video dan harus berupa gambar` | 400 | idem |
| 18 | Filter jenis salah | `Validasi gagal` + `Jenis aset harus image atau video` | 400 | idem |
| 19 | Pindah aset ke folder cabang lain | `Validasi gagal` + `Folder ini milik cabang lain` | 400 | idem |
| 20 | Role tanpa menu Brief & Aset / Pustaka Aset | `Role Anda tidak punya akses ke menu ini` | 403 | `middlewares/require-menu.ts` |

## Respons

Brief: `Brief berhasil dibuat` (201), `Berhasil mengambil data brief` (+ `summary`), `Berhasil mengambil detail brief`,
`Brief berhasil diupdate`, `Brief berhasil dihapus`; aset brief: `Aset berhasil ditambahkan`, `Aset berhasil diupdate`,
`Aset berhasil dihapus`. Pustaka: `Berhasil mengambil data folder`, `Folder berhasil dibuat` / `diupdate` / `dihapus`,
`Berhasil mengambil data aset`, `Aset berhasil diunggah`, `Aset berhasil diupdate`, `Aset berhasil dihapus`.

## Data yang dicek

`marketing_briefs` (`owner_id`, `brand_name`, `version`, `is_active`, `brand_colors`, `hashtags`),
`marketing_brief_assets` (`brief_id`, `kind`, `product_id`, `file_url`, `position`, `is_active`),
`marketing_asset_folders`, `marketing_assets` (`folder_id`, `media_type`, `file_url`, `thumbnail_file_id`).

```relasi
Brief & Aset | membuka | /pemasaran/brief
Pustaka Aset | membuka | /pemasaran/pustaka-aset
Brief | berisi | Aset brief
Aset brief | membutuhkan | Produk
Pustaka Aset | berisi | Folder aset
Folder aset | berisi | Aset pemasaran
Konten pemasaran | membutuhkan | Brief
Konten pemasaran | membaca dari | Aset pemasaran
Folder masih berisi aset | ditolak bila | Aturan: folder berisi aset tidak bisa dihapus
Nama brand sudah dipakai | ditolak bila | Aturan: nama brand unik per cabang
Brief | sama dengan | Brief brand
```
