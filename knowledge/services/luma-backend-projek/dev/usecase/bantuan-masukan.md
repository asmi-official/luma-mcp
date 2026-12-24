# Bantuan & Masukan (laporan ke tim Luma) — luma-backend-projek

## Ringkas

Pengguna mengirim laporan ke tim Luma: bug, kendala teknis, permintaan fitur, atau masukan lain, dengan satu lampiran. Setiap
laporan mendapat nomor `FB/<tahun>/<kode>/<7 digit>` dan riwayat status. Status dan tanggapan diisi tim Luma.

## Untuk user

Menu **Bantuan & Feedback** (`/bantuan`, judul "Bantuan & Masukan"). Bisa dibuka semua karyawan tanpa diatur di role.

**Mengirim laporan**: klik **Tambah Masukan**, isi **Tipe Laporan** (Bug, Kendala Teknis, Permintaan Fitur, Masukan Lainnya),
**Judul Laporan**, **Modul Terkait**, **Detail Laporan**, dan **Lampiran** (wajib: JPG, PNG, WEBP, atau PDF, maksimal 5 MB).

**Memantau**: cari "Cari ID, judul, atau modul...", saring status, kategori, dan waktu. Detail laporan menampilkan
**Riwayat Status** dan **Tanggapan Tim**. Urutannya: dikirim, ditinjau, dikerjakan, lalu selesai atau ditolak.

- Laporan yang sudah dikirim tidak bisa diubah atau dihapus. Kirim laporan baru bila ada yang kurang.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Kirim (multipart, file `attachment`) | `POST /api/feedbacks` | `feedbacks/service.ts` `createFeedbackService` |
| Daftar (`search`, `filter`, `sort`, `start_date`, `end_date` maks. 90 hari) | `GET /api/feedbacks` | `getAllFeedbacksService` |
| Detail | `GET /api/feedbacks/{id}` | `getFeedbackByIdService` |

Semua butuh login; daftar berisi laporan satu usaha.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `type` | Ya | `bug`, `technical`, `feature`, `other` |
| `title` | Ya | maks. 150 karakter |
| `module` | Ya | maks. 100 karakter |
| `details` | Ya | maks. 2000 karakter |
| `attachment` | Ya | JPG/PNG/WEBP/PDF, maks. 5 MB |

## Alur

1. Semua kolom dicek sekaligus.
2. Nomor laporan dari naming series `FEEDBACK`; lampiran disimpan sebagai dokumen `FILE_FEEDBACK`.
3. Laporan disimpan `submitted` dan langsung menjadi baris pertama riwayat status.
4. Daftar membawa jumlah laporan per status, dihitung tanpa filter status.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Kolom kosong | `Validasi gagal` + `Tipe laporan wajib dipilih` / `Judul laporan wajib diisi` / `Modul terkait wajib dipilih` / `Detail laporan wajib diisi` / `Lampiran wajib diunggah` | 400 | `feedbacks/service.ts` |
| 2 | Terlalu panjang | `Validasi gagal` + `Judul laporan maksimal 150 karakter` / `Modul terkait maksimal 100 karakter` / `Detail laporan maksimal 2000 karakter` | 400 | idem |
| 3 | Lampiran terlalu besar | `Validasi gagal` + `Ukuran lampiran maksimal 5 MB` | 400 | `feedbacks/router.ts` |
| 4 | Jenis lampiran salah | `Validasi gagal` + `Tipe file tidak didukung: <mime>. Gunakan JPG, PNG, WEBP, atau PDF` | 400 | `config/multer.ts` |
| 5 | Laporan tidak ada / usaha lain | `Laporan tidak ditemukan` | 404 | `feedbacks/service.ts` |

## Perubahan status

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `feedbacks` | `status` | — → `submitted` | Kirim |
| `feedbacks` | `status` | `submitted` → `reviewing` → `in_progress` → `resolved` / `rejected` | Diubah tim Luma langsung |

## Respons

`Laporan berhasil dikirim` (201), `Berhasil mengambil data laporan`, `Berhasil mengambil detail laporan`.

## Data yang dicek

`feedbacks`, `feedback_status_histories`, `feedback_responses`, `files` (`ref_type = FILE_FEEDBACK`).

```relasi
Bantuan & Feedback | membuka | /bantuan
Bantuan & Feedback — tombol Tambah Masukan | memanggil | POST /api/feedbacks
Laporan masukan | berisi | Riwayat status laporan
Laporan masukan | ditangani oleh | Tim Luma
Bantuan & Feedback | sama dengan | Bantuan & Masukan
```
