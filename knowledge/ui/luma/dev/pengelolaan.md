# Pengelolaan: Karyawan dan Cabang — Luma CRM

## Karyawan (`/karyawan`)

"Kelola karyawan dan akses mereka ke Luma." Ringkasan aktif/nonaktif, filter role/cabang/status, pencarian "Cari nama,
email, atau ID karyawan...".

**Cara menambah karyawan yang bisa login**
1. **Tambah Karyawan** → `/karyawan/create`.
2. **Informasi Karyawan**: Nama Lengkap, Email, Nomor HP, ID Karyawan (kosongkan = otomatis), Role, dan **Cabang** (boleh lebih
   dari satu, **Pilih semua**). Karyawan hanya bisa membuka data cabang yang dipilih dan menu yang ada di role-nya.
3. **Akses Luma**: nyalakan **Aktifkan akses login**, isi Username dan Password. Simpan.
4. Karyawan login di `/login` dengan **Email Login** dan password itu.

**Mematikan akses**: menu aksi **Kelola Akses** → Nonaktif. **Ganti password**: **Kelola Akses** →
**Reset Password**. **Hapus**: **Hapus Karyawan** (akun login ikut dihapus).

| Tombol | API |
|---|---|
| Daftar | `GET /api/karyawan` |
| **Tambah Karyawan** (simpan) | `POST /api/karyawan` |
| Ubah (simpan) | `PUT /api/karyawan/{id}` |
| **Lihat Detail** | `GET /api/karyawan/{id}` |
| **Kelola Akses** | `PATCH /api/karyawan/{id}/toggle-active` |
| Ubah password | `PATCH /api/karyawan/{id}/reset-password` |
| **Hapus Karyawan** | `DELETE /api/karyawan/{id}` |

Detail: `luma-backend-projek/usecase/karyawan-kelola`.

## Cabang (`/cabang`) — ubah hanya Owner

"Kelola cabang dan operasional bisnis Anda di satu tempat." Daftar (pusat ditandai), pencarian "Cari nama atau kode
cabang...".

**Cara menambah cabang dengan pengelola**
1. **Tambah Cabang** → `/cabang/create`.
2. **Informasi Cabang**: Nama Cabang, Alamat, Nomor Telepon / WhatsApp, Jam Operasional (Buka/Tutup), **Jenis Usaha**
   (Layanan & Penjualan, Supply Chain, atau Keduanya; bawaannya Layanan & Penjualan), Pajak Penjualan. Kode Cabang dibuat otomatis.
   Untuk Supply Chain dan Keduanya ada **Rekening Pembayaran** (bank, nomor, nama pemilik) untuk customer yang membayar Sales Order lewat transfer.
3. **Akses Cabang**: nyalakan **Aktifkan akun pengelola**, isi Username, Nama Pengguna, Email, Nomor HP Pengelola,
   Password, Role. Simpan.
4. **Lihat Detail** (`/cabang/detail/{id}`): angka hari ini (penjualan, transaksi, pengeluaran, stok menipis), arus kas bulan
   berjalan, lima transaksi dan pengeluaran terbaru, produk yang stoknya menipis, aktivitas terbaru, dan karyawan cabang.
   **Lihat Semua** membuka halamannya dan memindahkan pilihan cabang di sidebar ke cabang itu.
5. **Ubah Cabang** (`/cabang/update/{id}`): kosongkan Password untuk mempertahankan password pengelola. **Jenis Usaha**
   juga diubah di sini, termasuk untuk Pusat; hasilnya terlihat di daftar dan detail cabang.
6. **QR Code Menu** (menu titik tiga di daftar): gambar berisi nama cabang dan QR code untuk pelanggan. **Unduh Gambar** untuk
   dicetak, **Salin** untuk link-nya (`/menu/{id cabang}`, terbuka tanpa login). Kodenya tetap sama walaupun nama cabang diubah.
   Pelanggan melihat produk aktif cabang itu dengan harga promonya, memilih porsi, lalu memesan
   dan membayar dengan QRIS, VA, atau e-wallet. Tunai lewat kasir. Pesanannya masuk ke **Riwayat Transaksi**.
   Detail: `luma-backend-projek/usecase/menu-pelanggan`.

| Tombol | API |
|---|---|
| Daftar | `GET /api/cabangs` |
| **Tambah Cabang** (simpan) | `POST /api/cabangs` |
| **Ubah Cabang** (simpan) | `PUT /api/cabangs/{id}` |
| Angka hari ini di daftar | `GET /api/cabangs/today-totals` |
| **Lihat Detail** | `GET /api/cabangs/{id}`, `GET /api/cabangs/{id}/summary` |
| **Hapus Cabang** | `DELETE /api/cabangs/{id}` |

Detail: `luma-backend-projek/usecase/cabang-kelola`.

```relasi
Karyawan — tombol Tambah Karyawan | memanggil | POST /api/karyawan
Karyawan — tombol Kelola Akses | memanggil | PATCH /api/karyawan/{id}/toggle-active
Karyawan | memanggil | PATCH /api/karyawan/{id}/reset-password
Cabang — tombol Tambah Cabang | memanggil | POST /api/cabangs
Cabang — tombol Ubah Cabang | memanggil | PUT /api/cabangs/{id}
Cabang — tombol Lihat Detail | membuka | /cabang/detail/{id}
Cabang — QR Code Menu | membuka | /menu/{id}
Cabang — QR Code Menu | memanggil | GET /api/customer-menus/{company_id}
Karyawan | membuka | /karyawan/create
Cabang | membuka | /cabang/create
```
