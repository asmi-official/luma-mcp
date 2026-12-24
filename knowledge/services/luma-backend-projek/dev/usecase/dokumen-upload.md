# Upload dokumen / file — luma-backend-projek

## Ringkas

Semua file (foto profil, foto produk, foto flex param, bukti belanja, aset pemasaran) disimpan di disk server
(`PATH_FILE_UPLOAD`, default `files/`) dengan nama acak `<uuid>.<ekstensi>` dan dicatat di tabel `files`. Alamatnya
`{BASE_URL}/files/<nama-file>` (dibuka tanpa login). Modul lain memanggil service dokumen ini; endpoint
`/api/documents` juga bisa dipakai langsung.

## Untuk user

Tidak ada menu khusus; dipakai saat mengunggah foto atau lampiran di menu lain.

- File ditolak? Tipe yang diterima untuk dokumen umum: gambar JPEG/PNG/GIF/WEBP/SVG, PDF, Word, Excel, PowerPoint,
  TXT, CSV, ZIP, RAR; maksimal **10 MB**. Untuk **Pustaka Aset** pemasaran: JPG, PNG, WEBP, GIF, MP4, MOV, WEBM,
  maksimal **100 MB**.
- Foto tidak tampil? Alamat file memakai `BASE_URL` server; bila salah diatur, tautan foto rusak (Tim IT).

## Pemicu

| Aksi | API | Field file |
|---|---|---|
| Upload 1 | `POST /api/documents/upload` | `file` |
| Upload banyak (maks. 10) | `POST /api/documents/bulk-upload` | `files` |
| Ubah banyak | `PUT /api/documents/bulk-update` | `files` + `ids` |
| Buat/ubah banyak (ada id → ubah) | `POST /api/documents/bulk-upsert` | `files` |
| Detail | `GET /api/documents/{id}` | |
| Ganti file | `PUT /api/documents/{id}` | `file` |
| Hapus (soft delete + hapus file fisik) | `DELETE /api/documents/{id}` | |

Semua butuh login. Sumber: `documents/route.ts`, `documents/service.ts`, `config/multer.ts`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Tanpa file | `Validasi gagal` + `File wajib diupload` | 400 | `documents/controller.ts` |
| 2 | Bulk tanpa file | `Validasi gagal` + `Minimal 1 file wajib diupload` / `Minimal 1 file wajib dikirim` | 400 | idem |
| 3 | Bulk update tanpa ids | `Validasi gagal` + `ids wajib diisi` | 400 | idem |
| 4 | Dokumen tidak ada, atau milik usaha lain | `Dokumen tidak ditemukan` | 404 | `documents/service.ts` |
| 5 | Tipe file ditolak | `Tipe file tidak didukung: <mime>` (aset: `... Gunakan JPG, PNG, WEBP, GIF, MP4, MOV, atau WEBM`) | 500 (halaman error bawaan Express) | `config/multer.ts` |
| 6 | File > batas | pesan multer `File too large` | 500 (halaman error bawaan Express) | `config/multer.ts` |

## Aturan bisnis

- `ref_id` + `ref_type` menautkan file ke pemiliknya: `FILE_USER`, `FILE_PRODUCT`, `FILE_FLEX_PARAM`,
  `FILE_PURCHASE`, `FILE_MARKETING_CONTENT`, dan aset pemasaran.
- Mengganti file menghapus file lama dari disk; menghapus dokumen menghapus file fisiknya.

## Respons

`Dokumen berhasil diupload` (201), `<n> dokumen berhasil diupload`, `<n> dokumen berhasil diupdate`,
`<a> dokumen dibuat, <b> dokumen diupdate`, `Berhasil mengambil dokumen`, `Dokumen berhasil diupdate`,
`Dokumen berhasil dihapus`.

## Data yang dicek

`files` (`file_url`, `ref_id`, `ref_type`, `deleted_at`).

## Catatan / belum jelas

- Penolakan tipe/ukuran file oleh multer tidak diubah ke format JSON `{status, message}`; aplikasi menerima halaman
  error bawaan. Perlu dicek tim.

```relasi
Tipe file tidak didukung: %s | muncul saat | Upload file dengan tipe di luar daftar
File | sama dengan | Dokumen
Produk | berisi | File
Pembelian | berisi | File
```
