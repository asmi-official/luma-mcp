# Supplier: kontak dan rekening pemasok — luma-backend-projek

## Ringkas

Menu **Supplier** (di grup **Supply Chain**, tampil untuk semua jenis usaha) menyimpan tempat sebuah cabang membeli bahan: nama, penanggung jawab, nomor WhatsApp, email,
alamat, rekening bank, dan status aktif.
Supplier disimpan di tabel `companies` bersama cabang, dibedakan oleh `company_type` = `supplier`.

## Untuk user

1. Buka **Supplier** di grup **Supply Chain**. Kalau kotak **Bisnis** berisi **Semua Cabang**, pilih cabangnya dulu.
2. Klik **Tambah Supplier**. Isi **Nama Supplier**, **Nama Penanggung Jawab** (orang yang dihubungi untuk PO), **Nomor WhatsApp**,
   **Email (opsional)**, dan **Alamat**. Semuanya wajib kecuali email.
3. Isi **Rekening Bank**: **Nama Bank**, **Nomor Rekening**, dan **Atas Nama**. Ketiganya wajib.
4. Klik **Simpan**. Supplier baru langsung **Aktif**.

**Tidak dipakai lagi**: klik titik tiga, lalu **Nonaktifkan** (atau matikan **Supplier Aktif** di form **Ubah**). Datanya tetap ada dan bisa
diaktifkan lagi lewat **Aktifkan**. **Hapus** membuangnya dari daftar.
Supplier nonaktif tidak bisa dipilih di Purchase Order, dan supplier yang sudah punya Purchase Order hanya bisa dinonaktifkan.

**Hal lain**
- Menu titik tiga berisi **Chat WhatsApp** (ke penanggung jawab), **Ubah**, **Nonaktifkan** / **Aktifkan**, dan **Hapus**.
- Daftar bisa disaring dengan **Semua Status**, **Aktif**, atau **Nonaktif**.
- Setiap cabang punya daftar supplier sendiri. Cabangnya tidak bisa diganti setelah dibuat.
- Karyawan melihat menu ini setelah Owner menyalakannya di **Role Pengguna**, dan hanya supplier cabang yang boleh ia kelola.
- Isian **Supplier** di **Pengeluaran** yang dicatat sendiri masih diketik, tidak memilih dari daftar ini.
- Pesan bahan ke supplier lewat **Purchase Order** (`purchase-order`).

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, urut nama | `GET /api/suppliers` | `suppliers/service.ts` `getSuppliersService` |
| Detail | `GET /api/suppliers/{id}` | `getSupplierByIdService` |
| **Tambah Supplier** | `POST /api/suppliers` | `createSupplierService` |
| **Ubah**, **Nonaktifkan**, **Aktifkan** | `PUT /api/suppliers/{id}` | `updateSupplierService` |
| **Hapus** | `DELETE /api/suppliers/{id}` | `deleteSupplierService` |

Semuanya butuh menu `Supplier`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `company_id` | Tidak | cabang yang membeli; kosong = Pusat, atau cabang pertama yang boleh dikelola. Hanya saat menambah |
| `name` | Ya | maks. 150 karakter, tidak boleh sama dalam satu cabang (huruf besar/kecil dianggap sama) |
| `contact_name` | Ya | penanggung jawab, maks. 150 karakter |
| `phone` | Ya | nomor HP Indonesia; disimpan sebagai `08...` |
| `email` | Tidak | alamat email apa saja, maks. 255 karakter |
| `address` | Ya | maks. 500 karakter |
| `bank_name`, `bank_account_no`, `bank_account_name` | Ya | nama bank disimpan huruf kapital (`Bca` menjadi `BCA`); nomor rekening 5 sampai 30 digit |
| `active` | Tidak | `true` (bawaan) atau `false` |

Ubah: isian yang tidak dikirim tetap; yang wajib tidak bisa dikosongkan. Daftar menerima `company_id`, `search` (nama, penanggung jawab, nomor WhatsApp,
email, alamat), `active` (`true`/`false`), `page`, dan `limit`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Nama kosong | `Nama supplier wajib diisi` | 400 |
| 2 | Nama sudah dipakai di cabang itu | `Supplier dengan nama ini sudah ada di cabang ini` | 400 |
| 3 | Nomor WhatsApp kosong atau salah | `Nomor WhatsApp wajib diisi, mis. 081234567890` | 400 |
| 4 | Isian wajib lain kosong | `Nama penanggung jawab wajib diisi` / `Alamat wajib diisi` / `Nama bank wajib diisi` / `Nomor rekening wajib diisi` / `Nama pemilik rekening wajib diisi` | 400 |
| 5 | Nomor rekening salah | `Nomor rekening harus 5 sampai 30 digit angka` | 400 |
| 6 | Email salah | `Format email tidak valid` | 400 |
| 7 | `active` bukan true/false | `Status supplier harus aktif atau nonaktif` | 400 |
| 8 | Supplier tidak ada, atau milik usaha atau cabang lain | `Supplier tidak ditemukan` | 404 |
| 9 | Hapus supplier yang sudah punya PO | `Supplier ini sudah punya Purchase Order. Nonaktifkan saja supaya tidak bisa dipesan lagi` | 409 |
| 10 | Hapus supplier yang sudah punya kesepakatan | `Supplier ini sudah punya kesepakatan. Nonaktifkan saja supaya tidak bisa dipakai lagi` | 409 |

## Data yang dicek

`companies` dengan `company_type` = `supplier`: `company_name` (nama), `contact_name`, `phone`, `email`, `address`, `active`, `bank_*`, `header_id` (cabang yang membeli).
Daftar cabang, laporan, toko online, dan akses karyawan hanya membaca `company_type` = `branch`.

```relasi
Supply Chain | berisi | Supplier
Supplier | membuka | /data-master/supplier
Supplier | memanggil | POST /api/suppliers
Supplier | membutuhkan | Cabang
Supplier | diatur di | Role Pengguna
```
