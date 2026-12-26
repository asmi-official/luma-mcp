# Kelola karyawan dan akses login — luma-backend-projek

## Ringkas

Mencatat karyawan (nama, email, HP, ID karyawan, cabang tempat kerja, role) di tabel `karyawans`. Karyawan bisa
diberi **akses login** ke Luma: server membuat akun `users` (`type_user = karyawan`) dan status akses disimpan di
`karyawans.active`. Satu karyawan bisa mengelola beberapa cabang. Akses bisa dimatikan/dinyalakan, password direset, dan karyawan dihapus.

## Untuk user

Menu **Karyawan** (`/karyawan`, "Kelola karyawan dan akses mereka ke Luma."). Daftar dengan pencarian
"Cari nama, email, atau ID karyawan..." dan filter role, cabang, status. Ringkasan jumlah aktif/nonaktif di atas.

**Tambah karyawan** (`/karyawan/create`), dua bagian:
- **Informasi Karyawan**: **Nama Lengkap**, **Email**, **Nomor HP**, **ID Karyawan** (kosongkan agar dibuat otomatis),
  **Role** (dari menu **Role Pengguna**), dan **Cabang**: boleh lebih dari satu (**Pilih semua**). "Karyawan hanya bisa membuka
  data cabang yang dipilih di sini."
- **Akses Luma** ("Atur apakah karyawan dapat masuk dan menggunakan Luma."): bila dinyalakan, isi **Username** dan
  **Password**; karyawan login dengan **Email Login** + password ini.

Menu aksi per baris: **Lihat Detail**, **Kelola Akses** (aktif/nonaktif dan **Reset Password**), ubah, **Hapus Karyawan**.

Menu yang bisa dibuka karyawan mengikuti role-nya; cabang yang bisa dibuka mengikuti pilihan **Cabang** di sini.

- "Karyawan ini punya akses ke cabang yang tidak Anda kelola. Minta Owner yang mengaturnya." / "Role ini punya akses melebihi
  akses Anda. Minta Owner yang mengaturnya.": karyawan tidak bisa memberi atau mengatur akses yang lebih besar dari miliknya.

- "Akses login karyawan sedang dinonaktifkan" saat login: aksesnya dimatikan di sini; nyalakan lagi lewat Kelola Akses.
- "Akun login karyawan belum dibuat": karyawan ini belum pernah diberi akses; buka Ubah, nyalakan Akses Luma, isi
  Username dan Password.
- "Email sudah terdaftar" / "Nomor HP sudah terdaftar" / "Username sudah digunakan": dipakai akun lain di Luma.
- "Email karyawan sudah digunakan" / "ID karyawan sudah digunakan": sudah dipakai karyawan lain di usaha yang sama.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar | `GET /api/karyawan` | `karyawan/service.ts` `getAllKaryawansService` |
| Tambah | `POST /api/karyawan` | `createKaryawanService` |
| Detail | `GET /api/karyawan/{id}` | `getKaryawanByIdService` |
| Ubah | `PUT /api/karyawan/{id}` | `updateKaryawanService` |
| Akses aktif/nonaktif | `PATCH /api/karyawan/{id}/toggle-active` | `toggleKaryawanActiveService` |
| Ganti password | `PATCH /api/karyawan/{id}/reset-password` | `resetKaryawanPasswordService` |
| Hapus | `DELETE /api/karyawan/{id}` | `deleteKaryawanService` |

Butuh menu **Karyawan** di role (membaca daftar juga boleh dengan menu **Cabang**). Data selalu dibatasi ke usaha (owner) requester: Owner → dirinya; user lain → `header_id`-nya, dan hanya karyawan di cabang yang boleh ia kelola.

## Input (tambah)

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `namaLengkap` | Ya | tidak kosong | |
| `email` | Ya | format `x@y.z`, disimpan huruf kecil | Juga email login |
| `nomorHp` | Ya | 10–15 digit angka | |
| `idKaryawan` | Tidak | unik per usaha | Kosong → otomatis `EMP/<tahun>/<company_code>/<7 digit>` |
| `cabangId` | Ya | company milik usaha (pusat atau cabang) | cabang utama tempat bekerja |
| `cabangIds` | Tidak | id cabang milik usaha | cabang yang boleh dikelola; `cabangId` selalu ikut |
| `role` | Ya | tidak kosong, bukan Owner | Nama role |
| `flexParamsRoleId` | Tidak | id role `ROLE_OWNER` milik usaha | Bila diisi, nama role diambil dari master |
| `loginAccess` | Tidak | boolean (`"false"`, `"0"`, `""` = false) | |
| `username`, `password` | Ya bila `loginAccess` | password minimal 8 karakter | |

Daftar: query `search`, `role`, `cabangId`/`branchId`, `status` (`active`/`inactive`), `sort` (`name`,
`employee_id`, `role`, `active`, `last_login`, `created_at`), `order` (`asc`/`desc`), `page`, `limit`.

## Alur

1. Rapikan input (trim, email huruf kecil), cek field wajib, format email/HP, dan username/password bila akses login.
2. Tentukan usaha dan `company_code` requester; pastikan cabang milik usaha itu.
3. Bila `flexParamsRoleId` dikirim: harus role `ROLE_OWNER` milik usaha; nama role memakai `value_param`-nya.
4. ID karyawan: dari input, atau dibuat lewat naming series `KARYAWAN` (urut per usaha + tahun + kode company).
5. Cek ID karyawan dan email unik di antara karyawan usaha.
6. Bila akses login: cek email/username/HP belum dipakai di `users`, buat user `type_user = karyawan`,
   `header_id` = owner.
7. Simpan `karyawans` dengan `active = loginAccess`, `user_id` = akun (atau null), dan cabang yang boleh dikelola di
   `karyawan_branches`.
8. Ubah: semua field opsional; bila sudah punya akun, akun ikut diperbarui (nama, email, HP, role, username,
   password bila dikirim); bila belum punya dan akses dinyalakan, akun dibuat.
9. Toggle: membalik `active`. Reset password: hanya untuk karyawan yang punya akun.
10. Hapus: akun login (bila ada) dan baris karyawan di-soft-delete.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field wajib kosong | `Validasi gagal` + `Nama lengkap wajib diisi` / `Email wajib diisi` / `Nomor HP wajib diisi` / `Cabang wajib diisi` / `Role wajib diisi` / `ID karyawan wajib diisi` (ubah) | 400 | `karyawan/service.ts` |
| 2 | Email salah format | `Validasi gagal` + `Format email tidak valid` | 400 | `karyawan/service.ts` |
| 3 | HP salah format | `Validasi gagal` + `Nomor HP harus 10-15 digit angka` | 400 | `karyawan/service.ts` |
| 4 | Akses login tanpa username/password | `Username wajib diisi saat akses login aktif` / `Password wajib diisi saat akses login aktif` | 400 | `karyawan/service.ts` |
| 5 | Password < 8 | `Validasi gagal` + `Password minimal 8 karakter` | 400 | `karyawan/service.ts` |
| 6 | Username dikosongkan saat ubah akun | `Validasi gagal` + `Username tidak boleh kosong` | 400 | `karyawan/service.ts` |
| 7 | Cabang bukan milik usaha | `Cabang tidak ditemukan` | 404 | `karyawan/service.ts` |
| 8 | Role master bukan milik usaha | `Role tidak ditemukan` | 404 | `karyawan/service.ts` |
| 9 | ID karyawan dipakai | `ID karyawan sudah digunakan` (field `idKaryawan`) | 409 | `karyawan/service.ts` |
| 10 | Email dipakai karyawan lain | `Email karyawan sudah digunakan` (field `email`) | 409 | `karyawan/service.ts` |
| 11 | Email/username/HP dipakai akun lain | `Email sudah terdaftar` / `Username sudah digunakan` / `Nomor HP sudah terdaftar` (field `nomorHp`: `Nomor HP sudah dipakai akun lain`) | 409 | `karyawan/service.ts` |
| 12 | Karyawan tidak ada / beda usaha | `Karyawan tidak ditemukan` | 404 | `karyawan/service.ts` |
| 13 | Toggle aktif tanpa akun | `Akun login karyawan belum dibuat` | 400 | `karyawan/service.ts` |
| 14 | Reset password tanpa akun | `Karyawan belum memiliki akses login` | 400 | `karyawan/service.ts` |
| 15 | Akun tidak tertaut usaha | `Akun Anda belum terhubung ke usaha mana pun` | 403 | `access/service.ts` |
| 16 | Daftar cabang salah | `Validasi gagal` + `Cabang yang boleh dikelola tidak valid` | 400 | `karyawan/service.ts` |
| 17 | Nama role Owner | `Validasi gagal` + `Nama role Owner tidak boleh dipakai` | 400 | `access/service.ts` |
| 18 | Melebihi akses pemberi | `Karyawan ini punya akses ke cabang yang tidak Anda kelola. Minta Owner yang mengaturnya.` / `Role ini punya akses melebihi akses Anda. Minta Owner yang mengaturnya.` | 403 | `access/service.ts` |

## Aturan bisnis

- Email karyawan dan ID karyawan unik per usaha; email, username, HP akun login unik di seluruh Luma.
- Status akses (`karyawans.active`) dicek saat login (`akun-login`).
- Karyawan bisa ditempatkan di pusat maupun cabang, dan mengelola lebih dari satu cabang.
- Filter cabang di daftar menampilkan semua karyawan yang mengelola cabang itu.
- Ringkasan daftar menghitung aktif/nonaktif dengan filter yang sama kecuali filter status.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `karyawans` | `active` | false ↔ true | Tambah (= loginAccess), ubah, toggle |
| `users` | baris baru `type_user = karyawan` | — → ada | Akses login pertama kali |
| `naming_series` | `seq` (`KARYAWAN`) | n → n+1 | ID karyawan otomatis |
| `karyawans`, `users` | `deleted_at` | null → terisi | Hapus |
| `karyawans` | `last_login` | → waktu login | Login sukses |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/karyawan -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{
  "namaLengkap":"Andi","email":"andi@contoh.id","nomorHp":"081233334444","cabangId":"<id cabang>",
  "role":"Kasir","flexParamsRoleId":"<id role>","loginAccess":true,"username":"andi_kasir","password":"rahasia123"}'
```

## Respons

```json
{"status":"success","message":"Karyawan berhasil ditambahkan","data":{"id":"<uuid>","userId":"<uuid>","namaLengkap":"Andi",
 "email":"andi@contoh.id","nomorHp":"081233334444","idKaryawan":"EMP/2026/K7QD/0000001","role":"Kasir",
 "cabangId":"<id>","cabang":"Toko Budi Cabang Depok","aksesCabang":[{"id":"<id>","name":"Toko Budi Cabang Depok"}],"loginAccess":true,"active":true,"lastLogin":null}}
```

Pesan lain: `Berhasil mengambil data karyawan` (daftar + ringkasan aktif/nonaktif), `Berhasil mengambil detail karyawan`,
`Karyawan berhasil diubah`, `Karyawan berhasil diaktifkan` / `Karyawan berhasil dinonaktifkan`,
`Password karyawan berhasil diubah`, `Karyawan berhasil dihapus`.

## Data yang dicek

`karyawans` (`owner_id`, `branch_id`, `employee_id`, `email`, `role`, `flex_params_role_id`, `active`, `user_id`,
`last_login`), `karyawan_branches` (`karyawan_id`, `company_id`), `users` (akun login), `naming_series` (`type_naming_series = KARYAWAN`).

```relasi
Karyawan | membuka | /karyawan
Karyawan — tombol Tambah Karyawan | memanggil | POST /api/karyawan
Karyawan — tombol Kelola Akses | memanggil | PATCH /api/karyawan/{id}/toggle-active
Karyawan — tombol Hapus Karyawan | memanggil | DELETE /api/karyawan/{id}
Karyawan | membutuhkan | Cabang
Karyawan | membutuhkan | Role Pengguna
Akses cabang karyawan | diatur di | Karyawan
Akun login karyawan belum dibuat | ditolak bila | Aturan: akses login butuh akun karyawan
Akses login karyawan sedang dinonaktifkan | diatur di | Karyawan
ID karyawan sudah digunakan | ditolak bila | Aturan: ID karyawan unik per usaha
ID karyawan | sama dengan | Employee ID
```
