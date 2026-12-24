# Panduan, Bantuan & Feedback — Luma CRM

## Panduan (`/panduan`)

Cara memakai Luma langkah demi langkah. Isinya tertulis di aplikasi, jadi tetap bisa dibuka saat AI sedang limit atau belum
dihubungkan. Karyawan hanya melihat topik untuk menu yang boleh dibukanya.

1. Buka **Panduan** di menu samping, atau klik tanda tanya di kanan atas untuk panduan halaman yang sedang dibuka.
2. Cari di "Cari, mis. QRIS atau tutup kasir", atau pilih topiknya. Untuk usaha baru, mulai dari **Mulai di sini**.
3. Tombol di bawah panduan membuka menunya, misalnya **Buka Kasir**.

Alamat satu topik: `/panduan?topik=<id>`, misalnya `mulai`, `kasir`, `metode-pembayaran`, `produk`, `chat-ai`, `ai-connect`,
`luma-mcp`. Halaman ini tidak memanggil API.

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
