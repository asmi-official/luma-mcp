# User karyawan lewat /api/users — luma-backend-projek

## Ringkas

Endpoint lama untuk membuat, membaca, dan menghapus **akun user** karyawan langsung di tabel `users`, tanpa baris
`karyawans`. Aplikasi web memakai menu **Karyawan** (`karyawan-kelola`), bukan endpoint ini.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buat user karyawan | `POST /api/users` | `users/service.ts` `createEmployeeService` |
| Detail | `GET /api/users/{id}` | `getEmployeeByIdService` |
| Hapus | `DELETE /api/users/{id}` | `deleteEmployeeService` |

Semua butuh login.

## Input (buat)

`full_name`, `username`, `email`, `phone`, `password`, `role`, `company_id` (company milik Owner), `header_id`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Requester bukan Owner (buat) | `Hanya owner yang dapat membuat user karyawan` | 403 | `users/service.ts` |
| 2 | Company tidak ada | `Company tidak ditemukan` | 404 | `users/service.ts` |
| 3 | Company bukan milik Owner | `Company tersebut bukan milik Anda` | 403 | `users/service.ts` |
| 4 | Email/HP/username dipakai | `Email sudah terdaftar` / `Nomor telepon sudah terdaftar` / `Username sudah digunakan` | 409 | `users/service.ts` |
| 5 | User tidak ada (detail/hapus) | `User tidak ditemukan` | 404 | `users/service.ts` |
| 6 | Beda grup usaha (detail/hapus) | `User tersebut bukan karyawan di grup usaha yang sama dengan Anda` | 403 | `users/service.ts` |
| 7 | Requester bukan Owner (hapus) | `Hanya owner yang dapat menghapus user karyawan` | 403 | `users/service.ts` |

## Respons

`User karyawan berhasil dibuat` (201), `Berhasil mengambil data karyawan`, `User karyawan berhasil dihapus`.

## Data yang dicek

`users` (`type_user = karyawan`, `company_id`, `header_id`).

```relasi
POST /api/users | dibedakan dengan | POST /api/karyawan
```
