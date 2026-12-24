# Company (pusat) — luma-backend-projek

## Ringkas

API dasar tabel `companies`. Company pusat dibuat otomatis saat Owner registrasi (`akun-register`); cabang dikelola
lewat `/api/cabangs` (`cabang-kelola`). Endpoint `/api/companies` dipakai untuk membaca dan mengubah company.

## Untuk user

Tidak ada menu khusus "Company" di aplikasi: nama toko diisi saat **Register**, pusat tampil di menu **Cabang**.

## Pemicu

| Aksi | API | Login | Sumber |
|---|---|---|---|
| Buat company | `POST /api/companies` | Ya, Owner | `company/controller.ts` `createCompany` |
| Daftar | `GET /api/companies` | Ya | `getAllCompaniesService`: usaha sendiri, cabang yang boleh dikelola (filter/sort/paginasi) |
| Detail | `GET /api/companies/{id}` | Ya | `getCompanyByIdService`: usaha sendiri |
| Ubah | `PUT /api/companies/{id}` | Ya, Owner pemilik | `updateCompanyService` |
| Hapus | `DELETE /api/companies/{id}` | Ya, Owner pemilik | `deleteCompanyService` (soft delete) |

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Buat oleh bukan Owner | `Hanya owner yang dapat membuat company` | 403 | `company/controller.ts` |
| 2 | Company tidak ada, atau milik usaha lain | `Company tidak ditemukan` | 404 | `company/controller.ts`, `company/service.ts` |
| 3 | Ubah oleh bukan Owner pemilik | `Hanya owner pemilik company yang dapat mengupdate data ini` | 403 | `company/service.ts` |
| 4 | Nama kosong (model) | `Validasi gagal` + `Nama perusahaan wajib diisi` / `Nama perusahaan tidak boleh kosong` | 400 | `company/model.ts` |
| 5 | Kode gagal dibuat | `Gagal membuat kode perusahaan, silakan coba lagi` | 500 | `company/service.ts` |
| 6 | Hapus oleh bukan Owner pemilik | `Hanya owner pemilik company yang dapat menghapus data ini` | 403 | `company/service.ts` |

## Aturan bisnis

- `company_code` (4 karakter A–Z/2–9 tanpa I/O/0/1) dibuat server dan unik; tidak bisa diubah lewat body.
- Ubah hanya menyentuh `company_name`, `company_cabang`, `header_id`, `updated_by`.
- `owner_id` diturunkan dari requester: Owner → dirinya; role lain → `header_id` miliknya.

## Respons

`Company berhasil dibuat` (201), `Berhasil mengambil data companies`, `Berhasil mengambil company`,
`Company berhasil diupdate`, `Company berhasil dihapus`.

## Data yang dicek

`companies` (`company_name`, `company_code`, `company_cabang`, `user_id`, `owner_id`, `header_id`, `deleted_at`).

```relasi
Company pusat | sama dengan | Pusat
Company pusat | berisi | Cabang
Kode perusahaan | bagian dari | Company pusat
Kode perusahaan | sama dengan | company_code
```
