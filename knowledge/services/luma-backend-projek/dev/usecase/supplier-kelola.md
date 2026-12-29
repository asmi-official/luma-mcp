# Supplier: kontak dan rekening pemasok — luma-backend-projek

## Ringkas

Menu **Supplier** (di **Data Master**) menyimpan tempat sebuah cabang membeli bahan: nama, nomor WhatsApp, alamat, dan rekening bank.
Supplier disimpan di tabel `companies` bersama cabang, dibedakan oleh `company_type` = `supplier`.

## Untuk user

1. Buka **Data Master → Supplier**. Kalau kotak **Bisnis** berisi **Semua Cabang**, pilih cabangnya dulu.
2. Klik **Tambah Supplier**. Isi **Nama Supplier**, **Nomor WhatsApp**, dan **Alamat**. Hanya nama yang wajib.
3. Isi **Rekening Bank** kalau sudah ada: **Nama Bank**, **Nomor Rekening**, dan **Atas Nama**. Ketiganya diisi, atau kosong semua.
4. Klik **Simpan**.

**Hal lain**
- Menu titik tiga berisi **Chat WhatsApp** (kalau nomornya terisi), **Ubah**, dan **Hapus**.
- Setiap cabang punya daftar supplier sendiri. Cabangnya tidak bisa diganti setelah dibuat.
- Karyawan melihat menu ini setelah Owner menyalakannya di **Role Pengguna**, dan hanya supplier cabang yang boleh ia kelola.
- Isian **Supplier** di **Pengeluaran** masih diketik sendiri, belum memilih dari daftar ini.
- Belum ada: Purchase Order (PO) ke supplier.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, urut nama | `GET /api/suppliers` | `suppliers/service.ts` `getSuppliersService` |
| Detail | `GET /api/suppliers/{id}` | `getSupplierByIdService` |
| **Tambah Supplier** | `POST /api/suppliers` | `createSupplierService` |
| **Ubah** | `PUT /api/suppliers/{id}` | `updateSupplierService` |
| **Hapus** | `DELETE /api/suppliers/{id}` | `deleteSupplierService` |

Semuanya butuh menu `Supplier`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `company_id` | Tidak | cabang yang membeli; kosong = Pusat, atau cabang pertama yang boleh dikelola. Hanya saat menambah |
| `name` | Ya | maks. 150 karakter, tidak boleh sama dalam satu cabang (huruf besar/kecil dianggap sama) |
| `phone` | Tidak | nomor HP Indonesia; disimpan sebagai `08...` |
| `address` | Tidak | maks. 500 karakter |
| `bank_name`, `bank_account_no`, `bank_account_name` | Tidak | ketiganya atau tidak sama sekali; nomor rekening 5 sampai 30 digit |

Ubah: isian yang tidak dikirim tetap; yang dikirim kosong dihapus. Daftar menerima `company_id`, `search` (nama, nomor WhatsApp,
alamat), `page`, dan `limit`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Nama kosong | `Nama supplier wajib diisi` | 400 |
| 2 | Nama sudah dipakai di cabang itu | `Supplier dengan nama ini sudah ada di cabang ini` | 400 |
| 3 | Nomor WhatsApp salah | `Nomor WhatsApp wajib diisi, mis. 081234567890` | 400 |
| 4 | Rekening tidak lengkap | `Nama bank wajib diisi` / `Nomor rekening wajib diisi` / `Nama pemilik rekening wajib diisi` | 400 |
| 5 | Nomor rekening salah | `Nomor rekening harus 5 sampai 30 digit angka` | 400 |
| 6 | Supplier tidak ada, atau milik usaha atau cabang lain | `Supplier tidak ditemukan` | 404 |

## Data yang dicek

`companies` dengan `company_type` = `supplier`: `company_name` (nama), `phone`, `address`, `bank_*`, `header_id` (cabang yang membeli).
Daftar cabang, laporan, toko online, dan akses karyawan hanya membaca `company_type` = `branch`.

```relasi
Data Master | berisi | Supplier
Supplier | membuka | /data-master/supplier
Supplier | memanggil | POST /api/suppliers
Supplier | membutuhkan | Cabang
Supplier | diatur di | Role Pengguna
```
