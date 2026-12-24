# Profil user yang login — luma-backend-projek

## Ringkas

Membaca dan mengubah profil sendiri (nama lengkap, nomor telepon, foto). Foto diunggah sebagai file dan disimpan di
tabel `files` dengan `ref_type = FILE_USER`.

## Untuk user

Profil dipakai aplikasi untuk menampilkan nama dan foto di bagian atas layar. Yang disediakan untuk diubah sendiri:
nama lengkap, nomor telepon, dan foto, di halaman **Profil** (ikon profil di kanan atas). Email, username, dan role dikelola Owner (menu **Karyawan** / **Cabang**).

- "Nomor telepon sudah terdaftar": nomor itu dipakai akun lain di Luma.

## Pemicu

- `GET /api/users/profile` (login): `users/controller.ts` `getProfile`.
- `PUT /api/users/profile` (login, multipart, field file `photo`): `users/service.ts` `updateProfileService`.

## Input (PUT)

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `full_name` | string | Tidak | 2–100 karakter |
| `phone` | string | Tidak | angka, 10–15 digit, unik |
| `photo` | file | Tidak | maks. 10 MB (`config/multer.ts`) |

## Alur

1. Cari user dari token; tidak ada → 404.
2. Bila `phone` berubah, cek belum dipakai user lain.
3. Foto: sudah punya foto → file lama diganti (dokumen yang sama diperbarui, file lama dihapus dari disk); belum →
   dokumen baru dibuat. `photo_id` dan `photo_url` user diisi dari dokumen.
4. Karyawan: nama dan nomor telepon di menu **Karyawan** ikut diubah.
5. Simpan perubahan dan kembalikan profil terbaru (tanpa password).

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | User tidak ada | `User tidak ditemukan` | 404 | `users/service.ts`, `users/controller.ts` |
| 2 | Nomor telepon dipakai user lain | `Nomor telepon sudah terdaftar` (field `phone`) | 409 | `users/service.ts` |
| 3 | Format field salah | `Validasi gagal` + pesan model (mis. `Nomor telepon harus antara 10-15 digit`) | 400 | `users/model.ts` |
| 4 | Akun tidak tertaut usaha (aksi yang butuh data usaha) | `Akun Anda belum terhubung ke usaha mana pun` | 403 | `access/service.ts` |

## Respons

`GET` (`Berhasil mengambil profil`) juga membawa `menus`: daftar menu yang boleh dibuka, atau `null` untuk Owner (semua).

```json
{"status":"success","message":"Profil berhasil diupdate","data":{"id":"<uuid>","username":"budisantoso",
 "email":"budi@contoh.id","phone":"081234567890","role":"Owner","type_user":"owner","full_name":"Budi S",
 "photo_id":"<uuid>","photo_url":"http://localhost:4000/files/<nama-file>","company_id":null,"header_id":null}}
```

## Data yang dicek

`users` (`full_name`, `phone`, `photo_id`, `photo_url`), `files` (`ref_id` = id user, `ref_type = FILE_USER`),
`karyawans` (`name`, `phone`).

```relasi
Menu aplikasi | dicek oleh | GET /api/users/profile
Nomor telepon sudah terdaftar | ditolak bila | Aturan: nomor telepon user unik di seluruh Luma
```
