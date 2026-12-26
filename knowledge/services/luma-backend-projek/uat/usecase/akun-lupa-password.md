# Lupa password — luma-backend-projek

## Ringkas

Pengguna yang lupa password meminta kode OTP 6 angka ke emailnya, lalu memakainya untuk membuat password baru. Berlaku untuk
semua akun: Owner, pengelola cabang, dan karyawan yang akses loginnya aktif.

## Untuk user

Halaman **Login** → **Lupa password?** → isi email → **Kirim Kode** → isi **Kode OTP** dari email → **Lanjut** → isi password baru
dua kali → **Simpan Password** → masuk dengan password baru.

- Kode berlaku 10 menit, hanya sekali pakai, dan yang berlaku hanya kode dari email terbaru.
- Email tidak masuk: cek folder Spam, pastikan alamatnya benar, lalu **Kirim ulang kode** setelah 60 detik.
- Jangan berikan kode ke siapa pun, termasuk yang mengaku dari LUMA.
- Tidak merasa meminta kode: abaikan emailnya, password tidak berubah.
- Tidak bisa membuka emailnya lagi: karyawan minta Owner mereset lewat menu **Karyawan**, pengelola cabang lewat menu **Cabang**.

## Pemicu

- `POST /api/password-resets`, `/verify`, `/confirm` (semuanya tanpa login): `password-resets/controller.ts` →
  `password-resets/service.ts` `requestCodeService`, `verifyCodeService`, `resetPasswordService`.

## Input

| Endpoint | Field | Wajib | Keterangan |
|---|---|---|---|
| semua | `email` | Ya | dicocokkan persis seperti saat login |
| `/verify`, `/confirm` | `code` | Ya | 6 angka dari email |
| `/confirm` | `password` | Ya | minimal 8 karakter |

## Alur

1. Kirim kode: akun dicari dari email, jeda dan batas harian dicek, hash kode disimpan di `password_resets`, lalu email dikirim lewat
   SMTP (`clients/mail.ts`, tampilannya di `password-resets/email.ts`). Email gagal dikirim → kodenya dihapus, jadi boleh langsung
   dicoba lagi.
2. Cek kode (`/verify`): dibandingkan dengan kode terbaru. Kode belum dipakai, jadi masih bisa dipakai di langkah berikutnya.
3. Ganti password (`/confirm`): kode dicek lagi, semua kode akun itu dihapus, password disimpan, dan `users.password_changed_at` diisi.

## Validasi

| No | Kondisi yang dicek | Bila gagal: pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Email kosong | `Email wajib diisi` (field `email`) | 400 | `password-resets/service.ts` |
| 2 | Email tidak ada | `Email tidak terdaftar` (field `email`) | 400 | `password-resets/service.ts` |
| 3 | Karyawan nonaktif | `Akses login karyawan sedang dinonaktifkan` (field `email`) | 400 | `password-resets/service.ts` |
| 4 | Kode terakhir kurang dari 60 detik | `Tunggu {n} detik sebelum meminta kode lagi` | 429 | `password-resets/service.ts` |
| 5 | Sudah 10 kode dalam 24 jam | `Sudah terlalu banyak meminta kode hari ini. Coba lagi besok` | 429 | `password-resets/service.ts` |
| 6 | Akun pengirim belum diisi di server | `Pengiriman email belum aktif. Hubungi admin LUMA` | 503 | `clients/mail.ts` |
| 7 | Server email menolak atau tidak menjawab | `Email gagal dikirim. Coba lagi beberapa saat lagi` | 502 | `clients/mail.ts` |
| 8 | Kode kosong | `Kode wajib diisi` (field `code`) | 400 | `password-resets/service.ts` |
| 9 | Kode salah atau lewat 10 menit | `Kode salah atau sudah tidak berlaku` (field `code`) | 400 | `password-resets/service.ts` |
| 10 | Sudah 5 kali salah | `Terlalu banyak kode yang salah. Minta kode baru` (field `code`) | 400 | `password-resets/service.ts` |
| 11 | Password kosong / kurang dari 8 | `Password wajib diisi` / `Password minimal 8 karakter` (field `password`) | 400 | `password-resets/service.ts`, `karyawan/validation.ts` |
| 12 | Kode dipakai permintaan lain bersamaan | `Kode sudah dipakai` | 400 | `password-resets/service.ts` |

## Aturan bisnis

- Setelah password diganti, refresh token lama ditolak. Perangkat lain keluar paling lama 15 menit kemudian, saat access token-nya habis.
- Reset password oleh Owner dari menu Karyawan atau Cabang juga mengeluarkan perangkat lama dengan cara yang sama.

## Kasus

| Kasus | Kondisi | Hasil | Yang bisa dilakukan user |
|---|---|---|---|
| Sukses | Kode benar, password sah | 200 `Password berhasil diganti` | Login dengan password baru |
| Kode terkirim | Email terdaftar | 200 `Kode sudah dikirim ke email Anda` | Buka email |
| Kode habis waktu | > 10 menit | 400 | **Kirim ulang kode** |
| Terlalu sering | Jeda atau batas harian | 429 | Tunggu |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/password-resets -H 'Content-Type: application/json' -d '{"email":"budi@contoh.id"}'
curl -X POST http://localhost:4000/api/password-resets/confirm -H 'Content-Type: application/json' \
  -d '{"email":"budi@contoh.id","code":"482915","password":"rahasiaBaru1"}'
```

## Respons

```json
{"status":"success","message":"Kode sudah dikirim ke email Anda","data":{"resend_after":60,"expires_in":600}}
```

## Data yang dicek

`users` (`email`, `password_changed_at`), `karyawans` (`user_id`, `active`), `password_resets`.

```relasi
Halaman Lupa Password — tombol Kirim Kode | memanggil | POST /api/password-resets
Halaman Lupa Password — tombol Lanjut | memanggil | POST /api/password-resets/verify
Halaman Lupa Password — tombol Simpan Password | memanggil | POST /api/password-resets/confirm
Kode salah atau sudah tidak berlaku | muncul saat | Kode OTP lewat 10 menit atau salah
Akses login karyawan sedang dinonaktifkan | ditolak bila | Aturan: karyawan nonaktif tidak bisa login
```
