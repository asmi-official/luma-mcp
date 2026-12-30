# Registrasi akun Owner — luma-backend-projek

## Ringkas

Mendaftarkan user baru. Bila role-nya `Owner`, server sekaligus membuat **company pusat** miliknya (dengan
`company_code` acak 4 karakter) dan langsung mengembalikan access token + refresh token, jadi user langsung masuk.

## Untuk user

Halaman **Register** (`/register`, judul "Daftarkan bisnis Anda, kelola dengan cerdas."). Isi **Nama Toko**,
**Alamat**, **Nama Lengkap**, **Username**, **Nomor Telepon / WhatsApp**, **Email**, **Password**, centang persetujuan
syarat dan ketentuan, lalu klik **Daftar Sekarang**. Setelah berhasil, aplikasi langsung masuk ke Dashboard.

- Kenapa ditolak "Email sudah terdaftar"? Email itu sudah dipakai akun lain (termasuk akun karyawan atau pengelola
  cabang). Gunakan email lain atau masuk dengan akun yang sudah ada.
- Kenapa "Nomor telepon sudah terdaftar"? Nomor HP juga harus unik di seluruh Luma.
- Username tidak boleh mengandung spasi atau simbol (dicek di layar), panjang 3–50 karakter.
- Password minimal 8 karakter. Nomor telepon hanya angka, 10–15 digit.

## Pemicu

`POST /api/users/register`, tanpa login. Route `src/services/users/route.ts`, controller `users/controller.ts`
(`register`), service `users/service.ts` (`registerService`), lalu `company/service.ts` (`createCompanyService`).

## Input

| Field | Tipe | Wajib | Aturan / format | Keterangan |
|---|---|---|---|---|
| `full_name` | string | Ya | 2–100 karakter | Nama lengkap |
| `username` | string | Ya | 3–50 karakter, unik | Di layar: tanpa spasi/simbol |
| `email` | string | Ya | format email, unik | |
| `phone` | string | Ya | angka saja, 10–15 digit, unik | |
| `password` | string | Ya | minimal 8 karakter | Disimpan sebagai hash bcrypt |
| `role` | string | Ya | — | Layar Register selalu mengirim `Owner`; daftar di toko online (`/toko/daftar`) mengirim `Pembeli` |
| `company_name` | string | Ya bila role `Owner` | — | Label layar: **Nama Toko** |
| `address` | string | Tidak | — | Alamat company pusat |
| `agree` | boolean | Ya | harus `true` | Persetujuan syarat dan ketentuan |

## Alur

1. Cek email belum dipakai, lalu nomor telepon belum dipakai.
2. Bila role `Owner` tanpa `company_name`, tolak.
3. Cek `agree === true`, lalu username belum dipakai.
4. Hash password, simpan user dengan `type_user = owner` (role `Owner`), `pembeli` (role `Pembeli`, dari toko online; username dibuat otomatis), atau `karyawan` (role lain).
5. Bila role `Owner`: buat baris `companies` sebagai **pusat** (`company_cabang = false`), `company_code` acak
   4 karakter dari `ABCDEFGHJKLMNPQRSTUVWXYZ23456789` (tanpa I, O, 0, 1), diulang sampai unik (maks. 10 kali),
   `owner_id = user_id` pendaftar.
6. Kembalikan `access_token` (berlaku 15 menit, `JWT_EXPIRES_IN`), `refresh_token` (7 hari, `JWT_REFRESH_EXPIRES_IN`)
   dan data user. Semua dalam satu transaksi: bila satu langkah gagal, tidak ada yang tersimpan.

## Validasi

| No | Kondisi yang dicek | Bila gagal: pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Email sudah dipakai | `Email sudah terdaftar` (field `email`) | 409 | `users/service.ts` |
| 2 | Nomor telepon sudah dipakai | `Nomor telepon sudah terdaftar` (field `phone`) | 409 | `users/service.ts` |
| 3 | Role `Owner` tanpa nama perusahaan | `Validasi gagal` + `Nama perusahaan wajib diisi untuk role owner` | 400 | `users/service.ts` |
| 4 | `agree` bukan `true` | `Validasi gagal` + `Anda harus menyetujui syarat dan ketentuan` | 400 | `users/service.ts` |
| 5 | Username sudah dipakai | `Username sudah digunakan` (field `username`) | 409 | `users/service.ts` |
| 6 | Field kosong/format salah (model) | `Validasi gagal` + pesan per field, mis. `Username harus antara 3-50 karakter`, `Format email tidak valid`, `Nomor telepon hanya boleh angka`, `Nomor telepon harus antara 10-15 digit`, `Nama lengkap harus antara 2-100 karakter` | 400 | `users/model.ts` |
| 7 | Kode perusahaan gagal dibuat 10 kali | `Gagal membuat kode perusahaan, silakan coba lagi` | 500 | `company/service.ts` |

Batas password minimal 8 karakter hanya dicek di layar Register. Validasi `len [8,255]` di model dijalankan pada hasil
hash bcrypt (selalu 60 karakter), jadi lewat API password pendek tetap diterima.

## Aturan bisnis

- Email, username, dan nomor telepon unik di seluruh tabel `users` (owner, pengelola cabang, karyawan).
- Owner selalu punya tepat satu company pusat dari registrasi; cabang dibuat belakangan di menu **Cabang**.
- `company_code` dibuat server, tidak bisa dikirim client; dipakai sebagai bagian nomor dokumen (mis. SKU produk).

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `users` | baris baru | — → ada | Selalu |
| `companies` | baris baru (pusat) | — → ada, `company_cabang = false` | Role `Owner` |

## Kasus

| Kasus | Kondisi / input | Hasil | Yang bisa dilakukan user |
|---|---|---|---|
| Sukses | Data valid, role `Owner` | 201 `Registrasi berhasil`, token + user | Langsung masuk Dashboard |
| Email dipakai | Email sudah ada | 409 `Email sudah terdaftar` | Pakai email lain atau Masuk |
| HP dipakai | Nomor sudah ada | 409 `Nomor telepon sudah terdaftar` | Pakai nomor lain |
| Username dipakai | | 409 `Username sudah digunakan` | Ganti username |
| Tidak setuju S&K | `agree` false | 400 | Centang persetujuan |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/users/register -H 'Content-Type: application/json' -d '{
  "full_name": "Budi Santoso", "username": "budisantoso", "email": "budi@contoh.id",
  "phone": "081234567890", "password": "rahasia123", "role": "Owner",
  "company_name": "Toko Budi", "address": "Jl. Merdeka 1", "agree": true }'
```

## Respons

Sukses (201):
```json
{"status":"success","message":"Registrasi berhasil","data":{"access_token":"<jwt>","refresh_token":"<jwt>",
 "user":{"id":"<uuid>","username":"budisantoso","email":"budi@contoh.id","full_name":"Budi Santoso","role":"Owner"}}}
```

Error (409):
```json
{"status":"fail","message":"Email sudah terdaftar","errors":[{"field":"email","message":"Email sudah terdaftar"}]}
```

## Data yang dicek

Tabel `users` (kolom `email`, `username`, `phone`, `role`, `type_user`) dan `companies` (`user_id` = id user baru,
`company_cabang = false`, `company_code`, `owner_id`).

```relasi
Halaman Register — tombol Daftar Sekarang | memanggil | POST /api/users/register
luma-backend-projek/usecase/akun-register | menghasilkan | Company pusat
Email sudah terdaftar | ditolak bila | Aturan: email user unik di seluruh Luma
Nomor telepon sudah terdaftar | ditolak bila | Aturan: nomor telepon user unik di seluruh Luma
Username sudah digunakan | ditolak bila | Aturan: username unik di seluruh Luma
Owner | sama dengan | Pemilik usaha
```
