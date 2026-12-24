# Promo dan event diskon — luma-backend-projek

## Ringkas

Promo memberi diskon ke produk tertentu dalam periode tanggal (dan opsional jam). Tiga tipe: **persentase**, **potongan
nominal**, **harga spesial**. Status promo (`Aktif`, `Terjadwal`, `Nonaktif`, `Selesai`) diselaraskan otomatis oleh
worker tiap 5 menit. Produk yang ikut promo menyimpan `promo_id` dan `promo_discount` sendiri.

## Untuk user

Menu **Event Promo** (`/data-master/event-promo`, judul "Promo & Event", "Buat dan kelola promo, voucher, serta
kampanye diskon"). Daftar dengan pencarian "Cari nama promo....", ringkasan jumlah per status. **Tambah Promo**:

- **Informasi Promo**: **Nama Promo** (contoh "Weekend Hemat"), **Deskripsi**.
- **Aturan Promo**: **Jenis Promo** (**Diskon** persen atau nominal, **Harga Spesial**) dan **Nilai**.
- **Periode Promo**: **Tanggal Mulai**, **Tanggal Berakhir**, opsional **Jam Mulai** dan **Jam Berakhir**
  (kosong = berlaku sepanjang hari).
- **Produk yang Dipromosikan**: pilih minimal satu produk (bisa dengan nilai diskon per produk).

Aksi per baris: lihat detail, ubah, nonaktifkan/aktifkan kembali, hapus.

- "Tanggal mulai tidak boleh sebelum hari ini": promo tidak bisa dibuat mundur.
- "Promo yang sudah selesai tidak dapat diubah": masa promo sudah lewat; buat promo baru.
- "Ada produk yang masih terikat promo lain yang sedang berjalan": produk itu masih ikut promo lain berstatus Aktif
  atau Terjadwal (nama promonya disebut di pesan). Keluarkan dulu dari promo itu, atau tunggu promo itu selesai /
  nonaktifkan.
- Harga promo dipakai otomatis di **Kasir** selama promonya berjalan.
- Promo milik satu cabang dan hanya bisa berisi produk cabang itu.
- Tanggal dan jam promo memakai WIB.
- Promo tidak langsung aktif di jam mulai? Status diperbarui setiap 5 menit, jadi bisa terlambat sampai 5 menit.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Tambah | `POST /api/promos` | `promos/service.ts` `createPromoService` |
| Daftar (`search`, `filter`, `sort`, paginasi) | `GET /api/promos` | `getAllPromosService` |
| Promo aktif | `GET /api/promos/active` | `getActivePromosService` |
| Detail | `GET /api/promos/{id}` | `getPromoByIdService` |
| Ubah + sinkron produk | `PUT /api/promos/{id}` | `updatePromoService` |
| Nonaktif / aktif kembali | `PATCH /api/promos/{id}/toggle-active` | `togglePromoActiveService` |
| Hapus | `DELETE /api/promos/{id}` | `deletePromoService` |
| Selaraskan status (otomatis) | worker `promo-status`, tiap 5 menit | `worker/promos/worker.ts`, `syncPromoStatusService` |

Membaca: semua akun usaha (dipakai Kasir). Mengubah: butuh menu **Event Promo**. Karyawan hanya melihat cabangnya.

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `company_id` | Tidak | cabang milik usaha | kosong = Pusat; tidak bisa diubah |
| `name` | Ya | unik per cabang | |
| `discount_type` | Ya (tambah) | `percentage`, `fixed`, `special_price` | |
| `discount_value` | Ya (tambah) | ≥ 0; persentase ≤ 100 | persen / nominal potongan / harga tetap |
| `discount_text`, `discount_description`, `description` | Tidak | | teks tampilan |
| `start_date`, `end_date` | Ya | `YYYY-MM-DD`; mulai ≥ hari ini; selesai ≥ mulai | |
| `start_time`, `end_time` | Tidak | `HH:mm` / `HH:mm:ss` | kosong = sepanjang hari |
| `status` | Tidak | `Aktif`, `Terjadwal`, `Nonaktif`, `Selesai` | kosong = dihitung dari periode |
| `products` | Ya | array minimal 1 `{id, promo_discount?}` | daftar lengkap (sinkron penuh) |

## Alur

1. Cek nama, tanggal, minimal satu produk, aturan per tipe diskon; nama belum dipakai di cabang itu.
2. Status awal: dari input, atau dari periode (sudah lewat → `Selesai`, belum mulai → `Terjadwal`, sedang
   berjalan → `Aktif`).
3. Simpan promo, lalu **sinkron produk**: semua produk harus dari cabang yang sama; produk yang sedang ikut promo lain berstatus
   `Aktif`/`Terjadwal` ditolak; produk lama yang tidak ada di daftar dilepas (`promo_id`/`promo_discount` dikosongkan);
   produk di daftar diberi `promo_id` dan `promo_discount` (kosong → null).
4. Ubah: promo `Selesai` tidak bisa diubah; `start_date` baru tidak boleh sebelum hari ini; sinkron produk lagi.
5. Toggle: `Nonaktif` → status dari periode; status lain → `Nonaktif`.
6. Hapus: lepas semua produk dari promo lalu soft delete.
7. Worker (tiap 5 menit, semua usaha): `Terjadwal` → `Aktif` bila tanggal dan jam berjalan; `Aktif` → `Terjadwal` bila
   tanggal berlaku tapi jam di luar rentang; `Aktif` → `Selesai` bila `end_date` lewat. `Nonaktif` tidak disentuh.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Nama kosong | `Validasi gagal` + `Nama promo wajib diisi` | 400 | `promos/validation.ts` |
| 2 | Tanggal kosong | `Validasi gagal` + `Tanggal mulai wajib diisi` / `Tanggal selesai wajib diisi` | 400 | idem |
| 3 | Mulai sebelum hari ini | `Validasi gagal` + `Tanggal mulai tidak boleh sebelum hari ini` | 400 | idem |
| 4 | Selesai sebelum mulai | `Validasi gagal` + `Tanggal selesai tidak boleh sebelum tanggal mulai` | 400 | idem |
| 5 | Tanpa produk | `Validasi gagal` + `Produk promo wajib diisi minimal 1` | 400 | idem |
| 6 | Tipe kosong | `Validasi gagal` + `Tipe diskon wajib diisi` | 400 | idem |
| 7 | Nilai kosong per tipe | `Nilai diskon persentase wajib diisi` / `Nilai diskon nominal wajib diisi` / `Harga spesial wajib diisi untuk tipe harga spesial` | 400 | idem |
| 8 | Nilai di luar batas | `Diskon persentase tidak boleh lebih dari 100%` / `Diskon persentase tidak boleh negatif` / `Diskon nominal tidak boleh negatif` / `Harga spesial tidak boleh negatif` | 400 | idem |
| 9 | Format jam salah | `Validasi gagal` + `Format jam harus HH:mm atau HH:mm:ss` (field `time`) | 400 | idem |
| 10 | Nama dipakai | `Nama promo sudah digunakan` (field `name`) | 409 | idem |
| 11 | Promo tidak ada / beda usaha | `Promo tidak ditemukan` | 404 | idem |
| 12 | Ubah promo Selesai | `Promo yang sudah selesai tidak dapat diubah` (field `status`: `Promo dengan status Selesai tidak dapat diubah`) | 400 | idem |
| 13 | Produk tidak ada / beda cabang | `Produk tidak ditemukan: <id>, <id>` | 404 | `products/service.ts` |
| 14 | Produk di promo lain yang berjalan | `Ada produk yang masih terikat promo lain yang sedang berjalan` + per produk `<nama produk> sedang dipakai promo "<nama promo>" (<status>)` | 409 | `products/service.ts` |
| 15 | `products` bukan array | `Validasi gagal` + `products harus berupa array` | 400 | `products/service.ts` |
| 16 | Tipe/status tidak dikenal (model) | `Tipe diskon harus 'percentage', 'fixed', atau 'special_price'` / `Status harus salah satu dari: Aktif, Terjadwal, Nonaktif, Selesai` | 400 | `promos/model.ts` |

## Aturan bisnis

- Satu produk hanya boleh terikat satu promo yang sedang berjalan (`Aktif` atau `Terjadwal`); promo `Selesai` atau
  `Nonaktif` tidak menghalangi.
- Promo minimal punya satu produk.
- Promo `Selesai` tidak bisa diubah, tetapi bisa dinonaktifkan/dihapus.
- `GET /api/promos/active` mengembalikan promo yang aktif dan dalam periode untuk usaha requester.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `promos` | `status` | — → dari periode / input | Tambah |
| `promos` | `status` | `Terjadwal` → `Aktif` → `Selesai`; `Aktif` ↔ `Terjadwal` (jam) | Worker tiap 5 menit |
| `promos` | `status` | ↔ `Nonaktif` | Toggle |
| `products` | `promo_id`, `promo_discount` | null ↔ terisi | Sinkron produk, hapus promo |

## Contoh request

```bash
curl -X POST http://localhost:4000/api/promos -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d '{
  "name":"Weekend Hemat","discount_type":"percentage","discount_value":20,
  "start_date":"2026-12-27","end_date":"2026-12-28","start_time":"08:00","end_time":"12:00",
  "products":[{"id":"<id produk>"},{"id":"<id produk 2>","promo_discount":15}]}'
```

## Respons

`Promo berhasil dibuat` (201, promo + produknya), `Berhasil mengambil data promo` dengan `total_promo`,
`total_aktif`, `total_terjadwal`, `total_selesai`, `total_nonaktif`; `Berhasil mengambil promo aktif`,
`Berhasil mengambil detail promo`, `Promo berhasil diupdate`, `Status promo berhasil diubah menjadi <status>`,
`Promo berhasil dihapus`.

## Data yang dicek

`promos` (`owner_id`, `status`, `discount_type`, `discount_value`, `start_date`, `end_date`, `start_time`, `end_time`),
`products` (`promo_id`, `promo_discount`).

## Catatan / belum jelas

- Promo `Terjadwal` yang tanggal selesainya lewat tanpa pernah `Aktif` tidak diubah worker menjadi `Selesai`.

```relasi
Event & Promo | membuka | /data-master/event-promo
Event & Promo — tombol Tambah Promo | memanggil | POST /api/promos
Promo | berisi | Produk
Kasir | membaca dari | Promo
Promo Terjadwal | lalu | Promo Aktif
Promo Aktif | lalu | Promo Selesai
Promo Aktif | lalu | Promo Terjadwal
Ada produk yang masih terikat promo lain yang sedang berjalan | ditolak bila | Aturan: satu produk hanya satu promo berjalan
Promo yang sudah selesai tidak dapat diubah | ditolak bila | Aturan: promo Selesai tidak bisa diubah
Tanggal mulai tidak boleh sebelum hari ini | ditolak bila | Aturan: promo tidak boleh dimulai di masa lalu
Promo | sama dengan | Event Promo
Harga Spesial | sama dengan | special_price
```
