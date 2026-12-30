# Kelola cabang (dan akun pengelola cabang) — luma-backend-projek

## Ringkas

Owner menambah, melihat, mengubah, dan menghapus cabang. Cabang disimpan di tabel `companies` dengan
`company_cabang = true` dan `header_id` menunjuk ke company **pusat** milik Owner. Saat menambah atau mengubah cabang,
Owner bisa sekaligus membuat akun **pengelola cabang** (user dengan `type_user = pengelola_cabang`) untuk login.

## Untuk user

Menu **Cabang** (`/cabang`): daftar cabang dengan pencarian "Cari nama atau kode cabang...". Tombol **Tambah Cabang**
membuka form dua bagian:

- **Informasi Cabang**: **Nama Cabang**, **Kode Cabang** (dibuat otomatis oleh sistem), **Alamat**, **Nomor Telepon /
  WhatsApp**, **Jam Operasional (Buka)** dan **Jam Operasional (Tutup)**, **Jenis Usaha**
  (**Layanan & Penjualan**, **Supply Chain**, atau **Keduanya**; bawaannya Layanan & Penjualan), **Pajak Penjualan (%)** (boleh kosong = tanpa pajak).
- **Akses Cabang** ("Atur yang bertanggung jawab mengelola cabang ini."): nyalakan **Aktifkan akun pengelola**, lalu isi
  **Username**, **Nama Pengguna**, **Email**, **Nomor HP Pengelola**, **Password**, **Role**. Pengelola nanti login
  dengan email dan password ini.

Menu aksi per baris: **Lihat Detail**, **Ubah Cabang**, **Hapus Cabang**. Di **Ubah Cabang**, kosongkan Password
untuk mempertahankan password saat ini (isi untuk mereset). Pusat tampil juga di daftar, tetapi "Pusat dikelola
langsung oleh Owner, jadi tidak memiliki akun pengelola cabang."

- Hanya **Owner** yang bisa menambah, mengubah, dan menghapus cabang; karyawan dengan menu **Cabang** hanya melihat cabang yang
  diberikan kepadanya. Role lain mendapat "Hanya Owner yang dapat mengelola cabang".
- "Company pusat belum ada": akun Owner belum punya company pusat (normalnya dibuat saat registrasi). Hubungi Tim IT.
- "Email sudah terdaftar" / "Username sudah digunakan" / "Nomor telepon sudah terdaftar" untuk pengelola: data itu
  sudah dipakai akun lain di Luma.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Tambah | `POST /api/cabangs` | `company/router-cabang.ts`, `company/service.ts` `createCabangService` |
| Daftar | `GET /api/cabangs` | `getAllCabangsService` (paginasi, `search`, `filter`, `sort`) |
| Detail | `GET /api/cabangs/{id}` | `getCabangByIdService` |
| Angka hari ini tiap cabang | `GET /api/cabangs/today-totals` | `company/summary.ts` `getCabangTodayTotalsService` |
| Ringkasan satu cabang | `GET /api/cabangs/{id}/summary` | `company/summary.ts` `getCabangSummaryService` |
| Ubah | `PUT /api/cabangs/{id}` | `updateCabangService` |
| Hapus | `DELETE /api/cabangs/{id}` | `deleteCabangService` (soft delete) |

Semua butuh login. Daftar terbuka untuk semua akun (dipakai pilihan cabang di form), tetapi karyawan hanya menerima cabangnya;
detail, ringkasan, dan angka hari ini butuh menu **Cabang**.

## Input (tambah)

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `company_name` | Ya | tidak kosong | Nama Cabang |
| `address` | Ya | tidak kosong | |
| `phone` | Ya | tidak kosong | |
| `open_time`, `close_time` | Ya | `HH:mm` atau `HH:mm:ss`, disimpan `HH:mm:ss` | |
| `tax_rate` | Tidak | 0 sampai 100, paling banyak 2 angka desimal | Pajak penjualan dalam persen, bawaan 0 |
| `business_type_id` | Tidak | id flex_params `BUSINESS_TYPE` | Jenis Usaha, bawaan `Layanan & Penjualan` |
| `bank_name`, `bank_account_no`, `bank_account_name` | Tidak | diisi ketiganya atau dikosongkan semua; nama bank disimpan huruf kapital (`Bca` menjadi `BCA`); nomor 5 sampai 30 digit | Rekening Pembayaran untuk transfer Sales Order, tampil di form untuk cabang Supply Chain dan Keduanya |
| `manager` | Tidak | objek; bila dikirim semua field-nya wajib | Akun pengelola |
| `manager.username`, `manager.full_name`, `manager.email`, `manager.password`, `manager.role`, `manager.phone` | Ya (dalam `manager`) | email/username/phone unik di `users` | `role` = nama role dari menu Role Pengguna |

Ubah: semua field opsional; `manager` berisi field yang mau diganti saja. Bila cabang belum punya pengelola,
`manager` diperlakukan sebagai pembuatan akun baru (semua field wajib).

## Alur

1. Validasi field wajib (tambah), lalu pastikan requester ber-role `Owner`.
2. Cari company pusat Owner (`company_cabang = false`, `owner_id` = Owner). Tidak ada → 404.
3. Buat `company_code` acak unik 4 karakter, simpan cabang dengan `header_id` = id pusat, `owner_id` = Owner.
4. Bila `manager` dikirim: buat user `type_user = pengelola_cabang`, `company_id` = cabang, `header_id` = Owner.
5. Daftar: semua company milik Owner (pusat + cabang). Untuk cabang saja kirim filter `company_cabang = true`.
   `search` mencari di nama dan kode (tidak peduli huruf besar/kecil).
6. Detail: pusat maupun cabang bisa dibuka asal milik Owner yang sama; akun pengelola (tanpa password) ikut dikembalikan.
7. Hapus: `deleted_by` diisi email Owner lalu baris di-soft-delete (`deleted_at`).

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field cabang kosong | `Validasi gagal` + `Nama cabang wajib diisi` / `Alamat wajib diisi` / `Nomor telepon wajib diisi` / `Jam buka wajib diisi` / `Jam tutup wajib diisi` | 400 | `company/service.ts` |
| 2 | Bukan Owner | `Hanya Owner yang dapat mengelola cabang` | 403 | `company/service.ts` |
| 3 | Owner tanpa pusat | `Company pusat belum ada, buat company terlebih dahulu` | 404 | `company/service.ts` |
| 4 | Format jam salah | `Validasi gagal` + `Format jam harus HH:mm atau HH:mm:ss` | 400 | `company/service.ts` |
| 5 | Field pengelola kosong | `Validasi gagal` + `Username wajib diisi` / `Nama pengguna wajib diisi` / `Email wajib diisi` / `Password wajib diisi` / `Role wajib diisi` / `Nomor telepon pengelola wajib diisi` (field `manager.*`) | 400 | `company/service.ts` |
| 6 | Email pengelola dipakai | `Email sudah terdaftar` (field `manager.email`) | 409 | `company/service.ts` |
| 7 | Username pengelola dipakai | `Username sudah digunakan` (field `manager.username`) | 409 | `company/service.ts` |
| 8 | HP pengelola dipakai | `Nomor telepon sudah terdaftar` (field `manager.phone`) | 409 | `company/service.ts` |
| 9 | Cabang bukan milik Owner / tidak ada | `Cabang tidak ditemukan` | 404 | `company/service.ts` |
| 10 | Kirim `manager` untuk pusat | `Pusat tidak memiliki akun pengelola cabang` (field `manager`: `Akses pengelola hanya tersedia untuk cabang, bukan pusat`) | 400 | `company/service.ts` |
| 11 | Kode gagal dibuat 10 kali | `Gagal membuat kode perusahaan, silakan coba lagi` | 500 | `company/service.ts` |
| 12 | Data baru tanpa cabang yang bisa dipakai | `Validasi gagal` + `Cabang wajib dipilih` | 400 | `access/service.ts` |
| 13 | Memindahkan data ke cabang lain | `Validasi gagal` + `Cabang tidak dapat diubah setelah dibuat` | 400 | `access/service.ts` |
| 14 | Pajak salah | `Validasi gagal` + `Pajak harus angka 0 sampai 100, paling banyak 2 angka di belakang koma` | 400 | `company/tax.ts` |
| 16 | Jenis usaha diganti ke Layanan & Penjualan selagi ada SO, piutang, return penjualan, atau produksi yang berjalan | `Validasi gagal` + `Jenis usaha belum bisa diganti karena {nomor} masih berjalan. Selesaikan atau batalkan dulu` | 400 | `company/running-supply.ts` |
| 15 | Jenis usaha bukan pilihan yang ada | `Validasi gagal` + `Jenis usaha tidak valid` / `Jenis usaha tidak ditemukan` | 400 | `company/business-type.ts` |

## Aturan bisnis

- Satu cabang punya paling banyak satu akun pengelola (dicari dari `users.type_user = pengelola_cabang` dan
  `company_id` = cabang).
- Data cabang milik Owner lain dijawab "tidak ditemukan" (404), bukan "tidak punya akses".
- Password pengelola hanya diganti bila dikirim; tidak pernah dikembalikan di respons.
- `company_cabang`, `header_id`, `owner_id`, `company_code` tidak bisa diubah lewat body.
- Produk, kategori, promo, stok masuk, dan data pemasaran masing-masing milik satu cabang dan tidak bisa dipindah. Tanpa pilihan
  cabang, data baru masuk ke Pusat.
- Pajak berlaku untuk penjualan cabang itu setelah disimpan. Setiap cabang, termasuk Pusat, diatur sendiri; hanya Owner.
- Jenis usaha diatur sendiri-sendiri untuk tiap cabang, termasuk Pusat, dan bisa diubah lewat **Ubah Cabang**. Mengganti ke Layanan & Penjualan ditolak selama masih ada SO, piutang, return penjualan, atau produksi yang berjalan, karena menunya akan hilang. PO, return ke supplier, dan hutang tidak menahan, karena menunya ada di semua jenis usaha. Layanan & Penjualan =
  melayani pembeli langsung lewat Kasir; Supply Chain = memasok pesanan jumlah besar ke usaha lain, misalnya maklon atau
  distributor; Keduanya = dua-duanya. Isian produk mengikutinya (`produk-kelola`). Cabang
  Supply Chain tidak bisa berjualan di Kasir dan menu QR-nya kosong; data produknya tetap, jadi kembali seperti semula saat jenisnya diganti.
- Menghapus cabang tidak menghapus akun pengelolanya.
- Angka di daftar dan **Lihat Detail** memakai WIB. Penjualan = transaksi Lunas menurut waktu lunasnya, termasuk pajak.
  Pengeluaran = yang berstatus Selesai menurut tanggalnya (Draft dan Void tidak dihitung). Arus bersih = penjualan dikurangi
  pengeluaran sejak tanggal 1 bulan ini.
- Stok menipis = produk aktif yang punya harga jual, dengan stok 10 atau kurang; lima yang paling sedikit ditampilkan. Bahan baku tidak dihitung.
- Kartu Transaksi dan Pengeluaran di detail hanya tampil bila pengguna punya menu Riwayat Transaksi dan Pengeluaran.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `companies` | baris baru, `company_cabang = true` | — → ada | Tambah |
| `users` | baris baru `type_user = pengelola_cabang` | — → ada | Tambah/ubah dengan `manager` baru |
| `companies` | `deleted_at`, `deleted_by` | null → terisi | Hapus |

## Kasus

| Kasus | Hasil | Yang bisa dilakukan user |
|---|---|---|
| Tambah sukses | 201 `Cabang berhasil dibuat` | — |
| Bukan Owner | 403 | Minta Owner yang menambah |
| Email pengelola dipakai | 409 | Pakai email lain |
| Reset password pengelola | `PUT` dengan `manager.password` saja | — |
| Ubah pusat dengan data pengelola | 400 | Pusat dikelola Owner langsung |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/cabangs -H 'Authorization: Bearer <token Owner>' -H 'Content-Type: application/json' -d '{
  "company_name": "Toko Budi Cabang Depok", "address": "Jl. Margonda 10", "phone": "081298765432",
  "open_time": "08:00", "close_time": "21:00",
  "manager": {"username": "pengelola_depok", "full_name": "Sari", "email": "sari@contoh.id",
              "password": "rahasia123", "role": "Kepala Toko", "phone": "081211112222"} }'
```

## Respons

```json
{"status":"success","message":"Cabang berhasil dibuat","data":{"id":"<uuid>","company_name":"Toko Budi Cabang Depok",
 "company_code":"K7QD","company_cabang":true,"open_time":"08:00:00","close_time":"21:00:00","header_id":"<id pusat>",
 "owner_id":"<id owner>","manager":{"id":"<uuid>","username":"pengelola_depok","type_user":"pengelola_cabang"}}}
```

Pesan lain: `Berhasil mengambil data cabang` (daftar, berpaginasi), `Berhasil mengambil detail cabang`,
`Cabang berhasil diupdate`, `Cabang berhasil dihapus`.

## Data yang dicek

`companies` (`company_cabang`, `header_id`, `owner_id`, `company_code`, `open_time`, `close_time`, `business_type_id`, `deleted_at`),
`users` (`type_user = pengelola_cabang`, `company_id` = id cabang).

## Catatan / belum jelas

- Kartu dan daftar di Detail Cabang tidak menampilkan bahan baku (menu Inventory), hanya stok produk.

```relasi
Cabang | membuka | /cabang
Cabang — tombol Tambah Cabang | memanggil | POST /api/cabangs
Cabang — tombol Ubah Cabang | memanggil | PUT /api/cabangs/{id}
Cabang — tombol Hapus Cabang | memanggil | DELETE /api/cabangs/{id}
Cabang | bagian dari | Company pusat
Pengelola cabang | bagian dari | Cabang
Hanya Owner yang dapat mengelola cabang | ditolak bila | Aturan: hanya Owner yang mengelola cabang
Company pusat belum ada, buat company terlebih dahulu | ditolak bila | Aturan: cabang harus menempel ke company pusat
Aturan: cabang harus menempel ke company pusat | membutuhkan | Company pusat
Pusat tidak memiliki akun pengelola cabang | ditolak bila | Aturan: pusat dikelola Owner langsung
Pengelola cabang | dibedakan dengan | Karyawan
```
