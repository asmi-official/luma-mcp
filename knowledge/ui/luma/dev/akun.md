# Akun: daftar, masuk, sesi — Luma CRM

## Layar

| Layar | URL | Isi |
|---|---|---|
| Login | `/login` | "Masuk untuk melanjutkan ke Luma": **Email**, **Password**, tombol **Masuk**, tautan **Daftar di sini** |
| Register | `/register` | "Daftarkan bisnis Anda, kelola dengan cerdas.": **Nama Toko**, **Alamat**, **Nama Lengkap**, **Username**, **Nomor Telepon / WhatsApp**, **Email**, **Password**, persetujuan syarat dan ketentuan, tombol **Daftar Sekarang**, tautan **Masuk disini** |

## Cara pakai

**Mendaftarkan usaha baru**
1. Buka `/register`, isi semua kolom (username tanpa spasi/simbol, password minimal 8 karakter).
2. Centang persetujuan, klik **Daftar Sekarang**. Akun dibuat sebagai **Owner** beserta usaha (company pusat).
3. Aplikasi langsung masuk.

**Masuk**: buka `/login`, isi Email dan Password, klik **Masuk** → Dashboard.

**Karyawan / pengelola cabang** tidak mendaftar sendiri: akunnya dibuat Owner di menu **Karyawan** atau **Cabang**, lalu
login di `/login` dengan email dan password yang diberikan Owner.

## Tombol dan API

| Layar — tombol | API |
|---|---|
| Register — **Daftar Sekarang** | `POST /api/users/register` (role selalu `Owner`) |
| Login — **Masuk** | `POST /api/users/login` |
| (otomatis saat sesi habis) | `POST /api/users/refresh-token` |
| (memuat profil) | `GET /api/users/profile` |

## Pesan di layar

- Di bawah kolom: `Username tidak boleh mengandung spasi atau simbol lain`, `Format nomor telepon tidak valid`,
  `Format email tidak valid`, `Password minimal 8 karakter` (dicek di layar), serta pesan dari server per kolom
  (mis. `Email sudah terdaftar`).
- Login gagal: pesan server (`Email tidak terdaftar`, `Password salah`, `Akses login karyawan sedang dinonaktifkan`),
  atau `Email atau password salah` bila server tidak memberi pesan.

Detail aturan: `luma-backend-projek/usecase/akun-register`, `luma-backend-projek/usecase/akun-login`.

```relasi
Halaman Register — tombol Daftar Sekarang | memanggil | POST /api/users/register
Halaman Login — tombol Masuk | memanggil | POST /api/users/login
Halaman Register | membuka | /register
Halaman Login | membuka | /login
Halaman Login | sama dengan | Login Luma
```
