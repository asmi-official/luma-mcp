# Login dan perpanjang sesi — luma-backend-projek

## Ringkas

Login dengan email + password mengembalikan `access_token` (15 menit) dan `refresh_token` (7 hari). Akun yang
terhubung ke data karyawan hanya bisa login bila akses karyawannya aktif. Access token yang habis diperbarui lewat
refresh token tanpa login ulang.

## Untuk user

Halaman **Login** (`/login`, "Masuk untuk melanjutkan ke Luma"): isi **Email** dan **Password**, klik **Masuk**. Berhasil →
Dashboard. Belum punya akun → **Daftar di sini**.

- "Email tidak terdaftar": email itu belum punya akun Luma. Cek ejaan atau daftar.
- "Password salah": ulangi password, atau klik **Lupa password?** untuk menggantinya dengan kode dari email (`akun-lupa-password`).
  Karyawan juga bisa minta Owner mereset password lewat menu **Karyawan**, pengelola cabang lewat menu **Cabang**.
- "Akses login karyawan sedang dinonaktifkan": Owner mematikan akses login karyawan ini di menu **Karyawan**.
  Minta Owner mengaktifkannya kembali.
- Sesi berakhir sendiri: aplikasi memperbarui token otomatis; bila refresh token juga habis (7 hari), login ulang.

## Pemicu

- `POST /api/users/login` (tanpa login): `users/controller.ts` `login` → `users/service.ts` `loginService`.
- `POST /api/users/refresh-token` (tanpa login): `users/controller.ts` `refreshToken` → `users/service.ts` `refreshTokenService`.
- Semua endpoint lain memakai header `Authorization: Bearer <access_token>` (`middlewares/authenticate.ts`).

## Input

| Endpoint | Field | Wajib | Keterangan |
|---|---|---|---|
| login | `email` | Ya | dicocokkan persis (huruf besar/kecil berpengaruh) |
| login | `password` | Ya | dibandingkan dengan hash bcrypt |
| refresh-token | `refresh_token` | Ya | refresh token dari login/register |

## Alur

1. Cari user berdasarkan email; tidak ada → 401.
2. Bandingkan password; salah → 401.
3. Bila user punya baris `karyawans` (akun karyawan): akses `active = false` → 401; aktif → `last_login` diperbarui.
   Owner dan pengelola cabang tanpa baris karyawan selalu boleh login.
4. Buat token berisi `user_id`, `email`, `role`, `username`.
5. Refresh: verifikasi refresh token dengan `JWT_REFRESH_SECRET`; akunnya sudah tidak ada atau tokennya terbit sebelum
   `users.password_changed_at` → 401; selain itu terbitkan access token baru (refresh token tidak diganti).
6. Di frontend (`lib/axios.ts`), respons 401 memicu panggilan `/users/refresh-token` lalu request diulang.

## Validasi

| No | Kondisi yang dicek | Bila gagal: pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Email tidak ada | `Email tidak terdaftar` (field `email`) | 401 | `users/service.ts` |
| 2 | Password salah | `Password salah` (field `password`) | 401 | `users/service.ts` |
| 3 | Karyawan nonaktif | `Akses login karyawan sedang dinonaktifkan` | 401 | `users/service.ts` |
| 4 | Body refresh tanpa token | `Refresh token tidak ditemukan` (field `refresh_token`: `refresh_token wajib disertakan di body`) | 401 | `users/controller.ts` |
| 5 | Header Authorization tidak ada / bukan Bearer | `Token tidak ditemukan` (field `authorization`) | 401 | `middlewares/authenticate.ts` |
| 6 | Access token kedaluwarsa | `Token sudah expired` (field `token`: `Silakan login kembali`) | 401 | `middlewares/authenticate.ts` |
| 7 | Access token rusak/dimanipulasi | `Token tidak valid` (field `token`: `Token tidak valid atau telah dimanipulasi`) | 401 | `middlewares/authenticate.ts` |
| 8 | Akun dihapus, atau refresh token terbit sebelum password diganti | `Sesi sudah berakhir. Silakan login kembali` | 401 | `users/service.ts` |

## Aturan bisnis

- Role di token diambil dari `users.role` saat login. Refresh menyalin role dari refresh token lama, jadi perubahan
  role baru berlaku setelah login ulang.
- Status aktif karyawan dicek hanya saat login; token yang sudah terbit tetap berlaku sampai kedaluwarsa.

## Kasus

| Kasus | Kondisi | Hasil | Yang bisa dilakukan user |
|---|---|---|---|
| Sukses | Email & password benar | 200 `Login berhasil` | — |
| Email salah | | 401 `Email tidak terdaftar` | Cek email / daftar |
| Password salah | | 401 `Password salah` | Ulangi / **Lupa password?** / minta reset ke Owner |
| Karyawan dinonaktifkan | `karyawans.active = false` | 401 | Minta Owner mengaktifkan |
| Token habis | access token > 15 menit | 401 `Token sudah expired` → frontend refresh otomatis | — |
| Refresh token habis | > 7 hari | refresh gagal | Login ulang |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/users/login -H 'Content-Type: application/json' \
  -d '{"email":"budi@contoh.id","password":"rahasia123"}'
curl -X POST http://localhost:4000/api/users/refresh-token -H 'Content-Type: application/json' \
  -d '{"refresh_token":"<refresh_token>"}'
```

## Respons

```json
{"status":"success","message":"Login berhasil","data":{"access_token":"<jwt>","refresh_token":"<jwt>",
 "user":{"id":"<uuid>","username":"budisantoso","email":"budi@contoh.id","full_name":"Budi Santoso","role":"Owner"}}}
```
```json
{"status":"success","message":"Access token berhasil diperbarui","data":{"access_token":"<jwt>"}}
```

## Data yang dicek

`users` (`email`, `role`, `password_changed_at`), `karyawans` (`user_id`, `active`, `last_login`).

## Catatan / belum jelas

- Refresh token yang rusak atau kedaluwarsa tidak dijawab sebagai 401 yang jelas; perlu dicek tim.

```relasi
Halaman Login — tombol Masuk | memanggil | POST /api/users/login
Akses login karyawan sedang dinonaktifkan | ditolak bila | Aturan: karyawan nonaktif tidak bisa login
Aturan: karyawan nonaktif tidak bisa login | diatur di | Karyawan
Token sudah expired | muncul saat | Access token lebih dari 15 menit
Access token lebih dari 15 menit | lalu | POST /api/users/refresh-token
```
