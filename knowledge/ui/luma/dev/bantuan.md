# Bantuan & Feedback — Luma CRM

## Bantuan & Masukan (`/bantuan`)

"Mengalami kendala atau punya ide untuk LUMA? Beri tahu kami agar kami dapat terus meningkatkan pengalaman bisnis Anda." Terbuka
untuk semua karyawan.

**Cara mengirim laporan**
1. Klik **Tambah Masukan**.
2. Isi **Tipe Laporan** (Bug, Kendala Teknis, Permintaan Fitur, Masukan Lainnya), **Judul Laporan**, **Modul Terkait**, **Detail
   Laporan**.
3. Unggah **Lampiran** (wajib; JPG, PNG, WEBP, PDF, maks. 5 MB), lalu kirim.
4. Pantau di daftar: cari "Cari ID, judul, atau modul...", buka detail untuk **Riwayat Status** dan **Tanggapan Tim**.

| Tombol | API |
|---|---|
| Daftar | `GET /api/feedbacks` |
| **Tambah Masukan** (kirim) | `POST /api/feedbacks` |
| Detail | `GET /api/feedbacks/{id}` |

Detail aturan: `luma-backend-projek/usecase/bantuan-masukan`.

```relasi
Bantuan & Feedback — tombol Tambah Masukan | memanggil | POST /api/feedbacks
Bantuan & Feedback | memanggil | GET /api/feedbacks
```
