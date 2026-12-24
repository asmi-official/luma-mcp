# Katalog error — luma-backend-projek

## Cara membaca respons error

```json
{"status":"fail","message":"Validasi gagal","errors":[{"field":"name","message":"Nama produk wajib diisi"}]}
```

`message` adalah ringkasan; detail per isian ada di `errors[].message` (yang ditampilkan di bawah kolom form).
`status` `fail` = kesalahan yang bisa diperbaiki pengguna (HTTP 4xx); `error` = gangguan server (HTTP 5xx).
HTTP: **400** input/aturan, **401** belum login atau sesi habis, **403** tidak punya hak, **404** tidak ditemukan (juga
untuk data milik usaha lain), **409** bentrok/duplikat/status tidak sesuai, **500/502/504** gangguan server atau layanan
luar. Untuk pesan yang tidak ada di sini, cari kalimatnya di dokumen usecase (bagian Validasi).

## Daftar error

| Pesan persis | HTTP | Usecase | Artinya | Yang bisa dilakukan user |
|---|---|---|---|---|
| `Token tidak ditemukan` | 401 | `akun-login` | Permintaan tanpa login | Login lagi |
| `Token sudah expired` | 401 | `akun-login` | Sesi 15 menit habis | Biasanya diperbarui otomatis; bila tetap, login lagi |
| `Token tidak valid` | 401 | `akun-login` | Sesi rusak | Logout lalu login |
| `Refresh token tidak ditemukan` | 401 | `akun-login` | Sesi lengkap habis | Login lagi |
| `Email tidak terdaftar` | 401 | `akun-login` | Email belum punya akun | Cek ejaan atau daftar |
| `Password salah` | 401 | `akun-login` | Password tidak cocok | Ulangi; minta Owner reset |
| `Akses login karyawan sedang dinonaktifkan` | 401 | `akun-login` | Owner mematikan akses login | Minta Owner aktifkan di menu Karyawan |
| `Email sudah terdaftar` | 409 | `akun-register`, `cabang-kelola`, `karyawan-kelola` | Email dipakai akun lain di Luma | Pakai email lain |
| `Nomor telepon sudah terdaftar` | 409 | `akun-register`, `akun-profil`, `cabang-kelola` | Nomor HP dipakai akun lain | Pakai nomor lain |
| `Nomor HP sudah terdaftar` | 409 | `karyawan-kelola` | Nomor HP dipakai akun lain | Pakai nomor lain |
| `Username sudah digunakan` | 409 | `akun-register`, `cabang-kelola`, `karyawan-kelola` | Username dipakai | Ganti username |
| `Nama perusahaan wajib diisi untuk role owner` | 400 | `akun-register` | Nama Toko kosong | Isi Nama Toko |
| `Anda harus menyetujui syarat dan ketentuan` | 400 | `akun-register` | Persetujuan belum dicentang | Centang persetujuan |
| `Gagal membuat kode perusahaan, silakan coba lagi` | 500 | `akun-register`, `cabang-kelola` | Kode unik gagal dibuat | Coba lagi |
| `Hanya Owner yang dapat mengelola cabang` | 403 | `cabang-kelola` | Bukan Owner | Minta Owner |
| `Company pusat belum ada, buat company terlebih dahulu` | 404 | `cabang-kelola` | Akun Owner tanpa pusat | Hubungi Tim IT |
| `Cabang tidak ditemukan` | 404 | `cabang-kelola`, `karyawan-kelola`, `inventori-penyesuaian`, `pengeluaran-pembelian` | Cabang dihapus atau bukan milik usaha | Pilih cabang lain / muat ulang |
| `Pusat tidak memiliki akun pengelola cabang` | 400 | `cabang-kelola` | Pusat dikelola Owner langsung | Jangan isi akses pengelola untuk pusat |
| `Format jam harus HH:mm atau HH:mm:ss` | 400 | `cabang-kelola`, `promo-kelola` | Jam salah tulis | Isi seperti 08:00 |
| `Karyawan tidak ditemukan` | 404 | `karyawan-kelola` | Karyawan dihapus atau beda usaha | Muat ulang daftar |
| `ID karyawan sudah digunakan` | 409 | `karyawan-kelola` | ID dipakai karyawan lain | Kosongkan agar otomatis |
| `Email karyawan sudah digunakan` | 409 | `karyawan-kelola` | Email dipakai karyawan lain | Pakai email lain |
| `Akun login karyawan belum dibuat` | 400 | `karyawan-kelola` | Belum pernah diberi akses | Ubah karyawan, nyalakan Akses Luma |
| `Karyawan belum memiliki akses login` | 400 | `karyawan-kelola` | Reset password tanpa akun | Buat akses dulu |
| `Role tidak ditemukan` | 404 | `karyawan-kelola`, `role-pengguna` | Role dihapus / beda usaha | Pilih role lain |
| `Menu tidak ditemukan: %s` | 404 | `role-pengguna` | Menu sudah tidak ada | Muat ulang, pilih menu lain |
| `Akses menu role tidak ditemukan` | 404 | `role-pengguna` | Role tanpa menu | Atur menunya |
| `Value param sudah digunakan untuk type param ini` | 409 | `master-flex-params`, `role-pengguna` | Nama kategori/role sudah ada | Pakai nama lain |
| `Flex param tidak ditemukan` | 404 | `master-flex-params` | Data master dihapus | Muat ulang |
| `Nama produk sudah digunakan` | 409 | `produk-kelola` | Nama produk sudah ada di usaha | Pakai nama lain |
| `Kategori tidak ditemukan` | 404 | `produk-kelola`, `pemasaran-kategori-konten` | Kategori dihapus | Pilih / buat kategori |
| `Produk tidak ditemukan` | 404 | `produk-kelola`, `inventori-penyesuaian` | Produk dihapus atau beda usaha | Muat ulang |
| `Produk tidak ditemukan: %s` | 404 | `promo-kelola`, `pengeluaran-pembelian` | Sebagian produk sudah tidak ada | Hapus dari daftar, pilih ulang |
| `Ada produk yang masih terikat promo lain yang sedang berjalan` | 409 | `promo-kelola` | Produk ikut promo lain Aktif/Terjadwal | Keluarkan dari promo itu atau tunggu selesai |
| `Nama promo sudah digunakan` | 409 | `promo-kelola` | Nama promo sudah ada | Pakai nama lain |
| `Tanggal mulai tidak boleh sebelum hari ini` | 400 | `promo-kelola` | Promo dibuat mundur | Pilih hari ini atau sesudahnya |
| `Tanggal selesai tidak boleh sebelum tanggal mulai` | 400 | `promo-kelola` | Periode terbalik | Perbaiki tanggal |
| `Produk promo wajib diisi minimal 1` | 400 | `promo-kelola` | Promo tanpa produk | Pilih produk |
| `Diskon persentase tidak boleh lebih dari 100%` | 400 | `promo-kelola` | Persen > 100 | Isi 0–100 |
| `Promo yang sudah selesai tidak dapat diubah` | 400 | `promo-kelola` | Masa promo lewat | Buat promo baru |
| `Promo tidak ditemukan` | 404 | `promo-kelola` | Promo dihapus | Muat ulang |
| `Dokumen yang sudah selesai tidak dapat diubah` | 400 | `inventori-penyesuaian` | Penyesuaian sudah final | Buat penyesuaian baru |
| `Data inventory tidak ditemukan` | 404 | `inventori-penyesuaian` | Dokumen dihapus | Muat ulang |
| `Jumlah stok harus berupa angka bulat` | 400 | `inventori-penyesuaian` | Jumlah desimal/huruf | Isi bilangan bulat |
| `Pembelian dengan status %s tidak dapat diubah` | 400 | `pengeluaran-pembelian` | Sudah Selesai / Void | Buat pengeluaran baru |
| `Barang yang dibeli wajib diisi minimal 1` | 400 | `pengeluaran-pembelian` | Tanpa rincian | Tambah baris barang |
| `Pembelian tidak ditemukan` | 404 | `pengeluaran-pembelian` | Dokumen dihapus | Muat ulang |
| `Payment gateway belum terhubung` | 400 | `metode-pembayaran` | Midtrans belum dihubungkan | Owner hubungkan Midtrans |
| `Payment gateway belum aktif` | 400 | `metode-pembayaran` | Koneksi Midtrans dimatikan | Aktifkan koneksi Midtrans |
| `Metode pembayaran ini sudah terdaftar untuk owner Anda` | 409 | `metode-pembayaran` | Jenis metode sudah ada | Aktifkan baris yang ada |
| `Anda tidak terikat dengan owner manapun` | 403 | `metode-pembayaran` | Akun tidak tertaut usaha | Hubungi Owner/Tim IT |
| `Hanya Owner yang dapat mengakses credential payment gateway` | 403 | `midtrans-hubungkan` | Bukan Owner | Minta Owner |
| `Credential Midtrans tidak valid` | 400 | `midtrans-hubungkan` | Server Key ditolak | Salin ulang dari portal Midtrans |
| `Credential Midtrans tidak memiliki akses` | 400 | `midtrans-hubungkan` | Environment/akun belum aktif | Cek Sandbox/Production di Midtrans |
| `Midtrans sudah terhubung, gunakan update untuk mengubah credential` | 409 | `midtrans-hubungkan` | Sudah terhubung | Ubah credential, bukan hubungkan |
| `Koneksi ke Midtrans timeout, silakan coba lagi` | 500 | `midtrans-hubungkan` | Jaringan lambat | Coba lagi |
| `Tipe file tidak didukung: %s` | 500 | `dokumen-upload` | Jenis file ditolak | Pakai JPG/PNG/PDF/dst. |
| `Hanya Owner yang dapat mengatur koneksi AI` | 403 | `ai-connect` | Bukan Owner | Minta Owner |
| `Email sudah punya akun Middleware AI` | 409 | `ai-connect` | Email Owner sudah terdaftar di web middleware | Tempel secret key dari Profil web middleware |
| `Secret key middleware ditolak` | 400 | `ai-connect` | Key dihapus di web middleware | Buat key baru, tempel di AI Connect |
| `AI belum terhubung` | 400 | `ai-connect` | Owner belum membuka AI Connect | Minta Owner membuka AI Connect sekali |
| `Middleware AI tidak merespons, silakan coba lagi` | 504 | `ai-connect` | Middleware lambat | Coba lagi |
| `Tidak dapat terhubung ke middleware AI, pastikan servernya berjalan` | 502 | `ai-connect` | Middleware mati | Hubungi Tim IT |
| `Hanya Owner yang dapat mengatur akun sosial media` | 403 | `pemasaran-akun-sosial-media` | Bukan Owner | Minta Owner |
| `Akun sudah terhubung` | 409 | `pemasaran-akun-sosial-media` | Akun sama sudah ada | Pakai Hubungkan Ulang |
| `Koneksi akun gagal` | 400 | `pemasaran-akun-sosial-media` | Platform menolak token | Hubungkan ulang lewat tombol Hubungkan |
| `Sesi login sudah kedaluwarsa, ulangi dari tombol Hubungkan di Luma` | 400 | `pemasaran-akun-sosial-media` | Login lebih dari 10 menit | Ulangi |
| `Login dibatalkan atau tidak diizinkan` | 400 | `pemasaran-akun-sosial-media` | Izin tidak diberikan | Ulangi dan klik Izinkan |
| `Akun sosial media perlu dihubungkan ulang` | 400 | `pemasaran-akun-sosial-media`, `pemasaran-jadwal-dan-tayang` | Token habis | Hubungkan Ulang |
| `Nama brand sudah dipakai` | 409 | `pemasaran-brief-dan-aset` | Brand sudah ada | Pakai nama lain |
| `Folder masih berisi aset` | 409 | `pemasaran-brief-dan-aset` | Folder tidak kosong | Pindahkan/hapus aset dulu |
| `Kamu tidak punya akses menu Kategori Konten untuk membuat atau mengubah kategori` | 403 | `pemasaran-kategori-konten` | Role tanpa menu itu | Minta Owner beri akses di Role Pengguna |
| `Kategori bawaan Luma tidak bisa diubah` | 403 | `pemasaran-kategori-konten` | Kategori bawaan | Buat kategori sendiri |
| `Kategori sudah ada` | 409 | `pemasaran-kategori-konten` | Nama kategori sudah ada | Pakai nama lain |
| `Konten sedang dibuat AI` | 409 | `pemasaran-konten-ai` | Proses belum selesai | Tunggu |
| `Konten belum siap ditinjau` | 409 | `pemasaran-konten-ai` | Belum selesai dibuat | Tunggu |
| `Konten tidak ditemukan` | 404 | `pemasaran-konten-ai` | Konten dihapus | Muat ulang |
| `AI tidak berhasil menyusun rancangan gambar, silakan buat ulang` | 502 | `pemasaran-konten-ai` | AI gagal | Buat ulang |
| `AI tidak berhasil menyusun storyboard video, silakan buat ulang` | 502 | `pemasaran-konten-ai` | AI gagal | Buat ulang |
| `Adegan %s (%s) gagal dibuat: %s. Adegan yang sudah jadi tetap tersimpan; klik Lanjutkan untuk membuat sisanya.` | 502 | `pemasaran-konten-ai` | Satu adegan video gagal, sering karena kuota video habis | Klik Lanjutkan nanti |
| `Brief konten ini sudah dihapus` | 400 | `pemasaran-konten-ai` | Brief dihapus | Buat konten dengan brief lain |
| `Jadwal tidak ditemukan` | 404 | `pemasaran-jadwal-dan-tayang` | Jadwal dihapus | Muat ulang |
| `Tayang ini tidak bisa dicoba ulang` | 409 | `pemasaran-jadwal-dan-tayang` | Status bukan gagal/dilewati | — |
| `Tayang ini tidak bisa dibatalkan` | 409 | `pemasaran-jadwal-dan-tayang` | Sudah tayang/sedang diposting | — |
| `Tayang masih berjalan` | 409 | `pemasaran-jadwal-dan-tayang` | Hapus tayang yang masih terjadwal | Batalkan dulu |
| `Instagram hanya menerima gambar JPEG; buat ulang kontennya` | 400 | `pemasaran-jadwal-dan-tayang` | Format gambar tidak diterima IG | Buat ulang konten |
| `ffmpeg belum terpasang di server, video tidak bisa diproses` | 500 | `pemasaran-konten-ai` | Server kurang komponen | Hubungi Tim IT |
| `Validasi gagal` | 400 | semua | Isian tidak lengkap/salah | Lihat pesan per kolom |
| `<kolom> sudah digunakan` | 409 | semua | Data unik bentrok di database | Pakai nilai lain |
| `Referensi data tidak ditemukan` | 400 | semua | Data yang dirujuk tidak ada | Muat ulang, pilih ulang |
| `Terjadi kesalahan pada database` | 500 | semua | Gangguan database | Coba lagi; bila berulang hubungi Tim IT |
| `Terjadi kesalahan pada server` | 500 | semua | Error tak terduga | Hubungi Tim IT dengan waktu kejadian |

```relasi
Validasi gagal | muncul saat | Isian form tidak lengkap atau salah
Token sudah expired | muncul saat | Access token lebih dari 15 menit
Terjadi kesalahan pada server | ditangani oleh | Tim IT
Tidak dapat terhubung ke middleware AI, pastikan servernya berjalan | ditangani oleh | Tim IT
```
