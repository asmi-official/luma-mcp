# Peta menu aplikasi web Luma CRM

Aplikasi web untuk Owner dan karyawan usaha (React + Vite, `luma-frondend-projek`). Semua halaman memanggil backend
`luma-backend-projek` lewat `/api/...` (`VITE_API_BASE_URL`, bawaan `/api`) dengan `Authorization: Bearer <access_token>`;
token disimpan di browser (`localStorage`) dan diperbarui otomatis lewat `/api/users/refresh-token` saat 401.

Masuk: `/login` (Email + Password, tombol **Masuk**) atau daftar di `/register` (tombol **Daftar Sekarang**). Halaman
yang butuh login dijaga `ProtectedRoute`; yang sudah login tidak bisa membuka login/register (`GuestRoute`).

**Aturan tampil menu:** sidebar dibangun dari master `flex_params` `MENU_APP_LUMA` yang aktif (grup → menu → submenu),
diurutkan menurut daftar tetap; bila kosong, memakai susunan bawaan di bawah. Saat ini **semua menu aktif tampil untuk
semua user**, tidak disaring role. Akses menu per role (menu **Role Pengguna**) dipakai untuk izin aksi tertentu
(mis. mengelola **Kategori Konten**). Beberapa aksi hanya untuk **Owner** (cabang, Midtrans, AI Connect, akun sosial
media).

## Menu sidebar

| Menu (label persis) | Induk | URL di browser | Area (file) | Permission | Ringkas |
|---|---|---|---|---|---|
| `Dashboard` | - | `/dashboard` | bisnis.md | login | Halaman awal (ringkasan masih statis) |
| `Transaksi` | - | - | - | - | Grup |
| `Kasir` | `Transaksi` | `/kasir` | - | menu Kasir di role | Menjual produk, bayar Tunai atau QRIS |
| `Riwayat Transaksi` | `Transaksi` | `/riwayat-transaksi` | - | menu Kasir atau Riwayat Transaksi di role | Daftar transaksi, status bayar, cetak struk, export |
| `Bisnis` | - | - | - | - | Grup |
| `Produk` | `Bisnis` | `/product` | bisnis.md | login | Katalog produk, SKU, harga, stok |
| `Inventory` | `Bisnis` | `/inventory` | bisnis.md | login | Catatan penyesuaian stok per cabang |
| `Pengeluaran` | `Bisnis` | `/pengeluaran` | bisnis.md | login | Belanja barang & biaya operasional |
| `Data Master` | `Bisnis` | - | data-master.md | login | Submenu master |
| `Kategori` | `Data Master` | `/data-master/kategori` | data-master.md | login | Kategori produk |
| `Role Pengguna` | `Data Master` | `/data-master/role-pengguna` | data-master.md | login | Role dan akses menu |
| `Metode Pembayaran` | `Data Master` | `/data-master/metode-pembayaran` | data-master.md | login; Midtrans hanya Owner | Tunai/QRIS/VA dan koneksi Midtrans |
| `Event Promo` | `Data Master` | `/data-master/event-promo` | data-master.md | login | Promo dan diskon produk |
| `Pemasaran` | - | - | pemasaran.md | - | Grup |
| `Brief & Aset` | `Pemasaran` | `/pemasaran/brief` | pemasaran.md | login | Data brand untuk AI |
| `Pustaka Aset` | `Pemasaran` | `/pemasaran/pustaka-aset` | pemasaran.md | login | Folder gambar/video referensi |
| `Konten` | `Pemasaran` | `/pemasaran/konten` | pemasaran.md | login | Konten AI dan peninjauan |
| `Kategori Konten` | `Pemasaran` | `/pemasaran/kategori-konten` | pemasaran.md | login; ubah: Owner atau role dengan menu ini | Gaya caption |
| `Jadwal Tayang` | `Pemasaran` | `/pemasaran/jadwal` | pemasaran.md | login | Jadwal dan kalender tayang |
| `Akun Sosial Media` | `Pemasaran` | `/pemasaran/akun-sosial-media` | pemasaran.md | lihat: login; ubah: Owner | IG/FB/TikTok |
| `Analisis` | - | - | - | - | Grup |
| `Luma AI` | `Analisis` | - | luma-ai.md | - | Submenu AI |
| `AI Connect` | `Luma AI` | `/luma-ai/ai-connect` | luma-ai.md | Owner | Sambungan ke Middleware AI dan akun AI |
| `Laporan` | `Analisis` | `/laporan` | - | login | Belum ada halamannya |
| `Pengelolaan` | - | - | pengelolaan.md | - | Grup |
| `Karyawan` | `Pengelolaan` | `/karyawan` | pengelolaan.md | login | Karyawan dan akses login |
| `Cabang` | `Pengelolaan` | `/cabang` | pengelolaan.md | Owner | Cabang dan pengelola cabang |
| `Bantuan & Feedback` | - | `/bantuan` | - | login | Belum ada halamannya |

Menu `Evaluasi` dan `Iklan` sudah punya tempat di urutan menu tetapi belum ada halamannya.

## Halaman lain

| URL | Halaman |
|---|---|
| `/login`, `/register` | Masuk dan daftar (area akun.md) |
| `/product/create`, `/product/{id}/update` | Tambah/ubah produk |
| `/karyawan/create`, `/karyawan/{id}/update` | Tambah/ubah karyawan |
| `/cabang/create`, `/cabang/update/{id}`, `/cabang/detail/{id}`, `/cabang/detail/{id}/inventory` | Cabang |
| `/data-master/event-promo/create`, `/data-master/event-promo/{id}/update` | Tambah/ubah promo |

```relasi
Bisnis | berisi | Produk
Bisnis | berisi | Inventory
Bisnis | berisi | Pengeluaran
Data Master | berisi | Event Promo
Pemasaran | berisi | Pustaka Aset
Pemasaran | berisi | Kategori Konten
Pengelolaan | berisi | Karyawan
Pengelolaan | berisi | Cabang
Transaksi | berisi | Kasir
Transaksi | berisi | Riwayat Transaksi
Laporan | berarti | Menu yang belum ada halamannya
```
