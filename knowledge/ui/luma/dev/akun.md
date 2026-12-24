# Akun: daftar, masuk, profil, keluar — Luma CRM

## Layar

| Layar | URL | Isi |
|---|---|---|
| Login | `/login` | "Masuk untuk melanjutkan ke Luma": **Email**, **Password**, tombol **Masuk**, tautan **Lupa password?** dan **Daftar di sini** |
| Lupa Password | `/lupa-password` | Tiga langkah: **Email** + **Kirim Kode**, **Kode OTP** + **Lanjut** (juga **Ganti email** dan **Kirim ulang kode**), **Password Baru** + **Ulangi Password Baru** + **Simpan Password** |
| Register | `/register` | "Daftarkan bisnis Anda, kelola dengan cerdas.": **Nama Toko**, **Alamat**, **Nama Lengkap**, **Username**, **Nomor Telepon / WhatsApp**, **Email**, **Password**, persetujuan syarat dan ketentuan, tombol **Daftar Sekarang**, tautan **Masuk disini** |
| Profil | `/profil` | Dibuka dari ikon profil di kanan atas. **Data Diri**: foto, **Nama Lengkap**, **Nomor HP**, tombol **Simpan Perubahan**. **Akun**: Email, Username, Role (hanya dibaca), tombol **Keluar**. **API Integrasi** (hanya Owner): **Buat x-api-key**, **Dokumentasi**, daftar key dengan tombol **Cabut**, dan **Salin Ulang Data** bila ada key uji coba. **Butuh Aplikasi Khusus?** (hanya Owner): **Konsultasi via WhatsApp** |
| Dokumentasi API | `/dokumentasi-api` | Panduan untuk developer aplikasi luar: cara memakai key, batas, error, dan daftar alamat API. Terbuka tanpa login |

## Cara pakai

**Mendaftarkan usaha baru**
1. Buka `/register`, isi semua kolom (username tanpa spasi/simbol, password minimal 8 karakter).
2. Centang persetujuan, klik **Daftar Sekarang**. Akun dibuat sebagai **Owner** beserta usaha (company pusat).
3. Aplikasi langsung masuk.

**Masuk**: buka `/login`, isi Email dan Password, klik **Masuk** → Dashboard.

**Lupa password**
1. Di `/login` klik **Lupa password?**, isi email yang dipakai untuk masuk, klik **Kirim Kode**.
2. Buka email dari LUMA (cek juga folder Spam), masukkan 6 angkanya, klik **Lanjut**. Kode berlaku 10 menit; kirim ulang bisa
   setelah 60 detik.
3. Isi password baru dua kali (minimal 8 karakter), klik **Simpan Password**, lalu masuk dengan password baru. Perangkat lain
   diminta login lagi.

**Karyawan / pengelola cabang** tidak mendaftar sendiri: akunnya dibuat Owner di menu **Karyawan** atau **Cabang**, lalu
login di `/login` dengan email dan password yang diberikan Owner.

**Mengubah profil sendiri**: klik ikon profil di kanan atas, ubah nama, nomor HP, atau foto (ikon kamera di foto: JPG, PNG, WEBP,
maksimal 5MB), lalu klik **Simpan Perubahan**. Email, username, dan role tidak bisa diubah di sini.

**Menghubungkan aplikasi lain (API integrasi)**, hanya Owner: Profil → **API Integrasi** → **Buat x-api-key**, isi **Nama Aplikasi**,
pilih **Jenis Key** (**Uji coba** atau **Data asli**), **Data yang Dibuka**, cabang, dan masa berlaku, klik **Buat Key**, lalu salin key-nya (hanya tampil sekali). **Cabut** untuk
mematikan key.

**Minta dibuatkan aplikasi khusus**, hanya Owner: Profil → **Butuh Aplikasi Khusus?** → **Konsultasi via WhatsApp**. WhatsApp tim Luma
terbuka dengan pesan yang sudah berisi nama dan usaha, tinggal dikirim. Cocok kalau belum punya developer sendiri.

**Keluar**: ikon profil → **Keluar** → **Ya, Keluar**. Hanya keluar di perangkat itu.

## Tombol dan API

| Layar — tombol | API |
|---|---|
| Register — **Daftar Sekarang** | `POST /api/users/register` (role selalu `Owner`) |
| Login — **Masuk** | `POST /api/users/login` |
| Lupa Password — **Kirim Kode**, **Kirim ulang kode** | `POST /api/password-resets` |
| Lupa Password — **Lanjut** | `POST /api/password-resets/verify` |
| Lupa Password — **Simpan Password** | `POST /api/password-resets/confirm` |
| (otomatis saat sesi habis) | `POST /api/users/refresh-token` |
| (memuat profil) | `GET /api/users/profile` |
| Profil — **Simpan Perubahan** | `PUT /api/users/profile` |
| Profil — (memuat API Integrasi) | `GET /api/api-keys` |
| Profil — **Buat Key** | `POST /api/api-keys` |
| Profil — **Ya, Cabut** | `DELETE /api/api-keys/{id}` |
| Profil — **Ya, Salin Ulang** | `POST /api/api-keys/sandbox/reset` |
| Profil — **Keluar** | tidak memanggil server; sesi di perangkat dihapus |

## Pesan di layar

- Di bawah kolom: `Username tidak boleh mengandung spasi atau simbol lain`, `Format nomor telepon tidak valid`,
  `Format email tidak valid`, `Password minimal 8 karakter` (dicek di layar), serta pesan dari server per kolom
  (mis. `Email sudah terdaftar`).
- Login gagal: pesan server (`Email tidak terdaftar`, `Password salah`, `Akses login karyawan sedang dinonaktifkan`),
  atau `Email atau password salah` bila server tidak memberi pesan.

- Lupa Password: `Masukkan 6 angka dari email`, `Password tidak sama`, dan pesan server (lihat usecase). Berhasil: `Password
  berhasil diganti. Silakan masuk dengan password baru.` di halaman Login.
- Profil: `Profil tersimpan`, `Nama lengkap minimal 2 karakter`, `Nomor HP harus 10-15 digit angka`,
  `Foto harus JPG, PNG, atau WEBP`, `Ukuran foto maksimal 5MB`, dan `Nomor telepon sudah terdaftar` dari server.

Detail aturan: `luma-backend-projek/usecase/akun-profil`, `luma-backend-projek/usecase/akun-register`, `luma-backend-projek/usecase/akun-login`,
`luma-backend-projek/usecase/akun-lupa-password`,
`luma-backend-projek/usecase/api-integrasi`.

```relasi
Halaman Register — tombol Daftar Sekarang | memanggil | POST /api/users/register
Halaman Login — tombol Masuk | memanggil | POST /api/users/login
Halaman Lupa Password — tombol Kirim Kode | memanggil | POST /api/password-resets
Halaman Lupa Password — tombol Lanjut | memanggil | POST /api/password-resets/verify
Halaman Lupa Password — tombol Simpan Password | memanggil | POST /api/password-resets/confirm
Halaman Lupa Password | membuka | /lupa-password
Halaman Register | membuka | /register
Halaman Login | membuka | /login
Halaman Profil — tombol Simpan Perubahan | memanggil | PUT /api/users/profile
Halaman Profil | membuka | /profil
Halaman Profil — tombol Buat Key | memanggil | POST /api/api-keys
Halaman Profil — tombol Ya, Cabut | memanggil | DELETE /api/api-keys/{id}
Halaman Profil — tombol Ya, Salin Ulang | memanggil | POST /api/api-keys/sandbox/reset
Dokumentasi API | membuka | /dokumentasi-api
Logout | sama dengan | Keluar di halaman Profil
Halaman Login | sama dengan | Login Luma
```
