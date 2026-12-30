# Katalog error — luma-backend-projek

## Cara membaca respons error

```json
{"status":"fail","message":"Validasi gagal","errors":[{"field":"name","message":"Nama produk wajib diisi"}]}
```

`message` adalah ringkasan; detail per isian ada di `errors[].message` (yang ditampilkan di bawah kolom form).
`status` `fail` = kesalahan yang bisa diperbaiki pengguna (HTTP 4xx); `error` = gangguan server (HTTP 5xx).
HTTP: **400** input/aturan, **401** belum login atau sesi habis, **403** tidak punya hak, **404** tidak ditemukan (juga
untuk data milik usaha lain), **409** bentrok/duplikat/status tidak sesuai, **429** terlalu sering,
**500/502/504** gangguan server atau layanan
luar. Untuk pesan yang tidak ada di sini, cari kalimatnya di dokumen usecase (bagian Validasi).

## Daftar error

| Pesan persis | HTTP | Usecase | Artinya | Yang bisa dilakukan user |
|---|---|---|---|---|
| `Token tidak ditemukan` | 401 | `akun-login` | Permintaan tanpa login | Login lagi |
| `Token sudah expired` | 401 | `akun-login` | Sesi 15 menit habis | Biasanya diperbarui otomatis; bila tetap, login lagi |
| `Token tidak valid` | 401 | `akun-login` | Sesi rusak | Logout lalu login |
| `Refresh token tidak ditemukan` | 401 | `akun-login` | Sesi lengkap habis | Login lagi |
| `Email tidak terdaftar` | 401 | `akun-login` | Email belum punya akun | Cek ejaan atau daftar |
| `Password salah` | 401 | `akun-login` | Password tidak cocok | Ulangi, atau klik **Lupa password?** |
| `Sesi sudah berakhir. Silakan login kembali` | 401 | `akun-login` | Password baru saja diganti | Login dengan password baru |
| `Kode salah atau sudah tidak berlaku` | 400 | `akun-lupa-password` | Kode salah, lewat 10 menit, atau bukan kode terbaru | Pakai kode dari email terbaru, atau kirim ulang |
| `Terlalu banyak kode yang salah. Minta kode baru` | 400 | `akun-lupa-password` | 5 kali salah | Klik **Kirim ulang kode** |
| `Tunggu {n} detik sebelum meminta kode lagi` | 429 | `akun-lupa-password` | Jeda antar kode 60 detik | Tunggu |
| `Sudah terlalu banyak meminta kode hari ini. Coba lagi besok` | 429 | `akun-lupa-password` | 10 kode dalam 24 jam | Coba besok; karyawan bisa minta Owner mereset |
| `Email gagal dikirim. Coba lagi beberapa saat lagi` | 502 | `akun-lupa-password` | Server email bermasalah | Coba lagi sebentar lagi |
| `Pengiriman email belum aktif. Hubungi admin LUMA` | 503 | `akun-lupa-password` | Akun pengirim email belum diisi di server | Hubungi tim Luma |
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
| `Supplier tidak ditemukan` | 404 | `supplier-kelola` | Supplier dihapus, atau milik cabang lain | Muat ulang halaman Supplier |
| `Supplier dengan nama ini sudah ada di cabang ini` | 400 | `supplier-kelola` | Namanya sudah dipakai | Ubah supplier yang ada, atau pakai nama lain |
| `Cabang tidak ditemukan` | 404 | `cabang-kelola`, `dashboard`, `karyawan-kelola`, `inventori-stok-masuk`, `pengeluaran-pembelian` | Cabang dihapus atau bukan milik usaha | Pilih cabang lain / muat ulang |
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
| `Nama produk sudah digunakan` | 409 | `produk-kelola` | Nama produk sudah ada di cabang | Pakai nama lain |
| `Cabang tujuan harus berbeda dari cabang asal` | 400 | `produk-salin-cabang`, `kategori-salin-cabang` | Cabang asal ikut dipilih | Pilih cabang lain |
| `Cabang asal belum punya kategori` | 400 | `kategori-salin-cabang` | Cabang yang dibuka masih kosong | Buka cabang yang kategorinya mau disalin |
| `Cabang asal belum punya produk` | 400 | `produk-salin-cabang` | Cabang yang dibuka masih kosong | Buka cabang yang produknya mau disalin |
| `Salin produk sebelumnya masih berjalan. Tunggu sampai selesai, lalu coba lagi.` | 409 | `produk-salin-cabang` | Satu usaha menjalankan satu salin produk | Tunggu notifikasinya, lalu salin lagi |
| `Salin kategori sebelumnya masih berjalan. Tunggu sampai selesai, lalu coba lagi.` | 409 | `kategori-salin-cabang` | Satu usaha menjalankan satu salin kategori | Tunggu notifikasinya, lalu salin lagi |
| `Sekali salin maksimal 1.000 produk. Kurangi produk atau cabangnya.` | 400 | `produk-salin-cabang` | Produk × cabang tujuan lebih dari 1.000 | Salin per beberapa cabang |
| `Kategori tidak ditemukan` | 404 | `produk-kelola`, `pemasaran-kategori-konten` | Kategori dihapus | Pilih / buat kategori |
| `Menu tidak ditemukan` | 404 | `menu-pelanggan` | Cabangnya sudah dihapus atau link QR code-nya salah | Cetak ulang QR code dari menu Cabang |
| `Hanya pesanan lunas yang bisa ditandai` | 409 | `order-customer` | Pesanannya belum dibayar, dibatalkan, atau sudah refund | Muat ulang halaman Order Customer |
| `Pesanan tidak ditemukan` | 404 | `menu-pelanggan`, `order-customer` | Link pesanan salah | Periksa link, atau cari pesanannya di Riwayat Transaksi |
| `Bayar tunai langsung di kasir` | 400 | `menu-pelanggan` | Tunai tidak ada di menu QR | Bayar di kasir, atau pilih metode lain |
| `Terlalu banyak pesanan. Coba lagi dalam %s detik.` | 429 | `menu-pelanggan` | Lebih dari 5 pesanan per menit dari satu nomor | Tunggu sebentar |
| `WhatsApp usaha terputus. Hubungkan lagi nomornya` | - | `whatsapp-invoice` | Luma dikeluarkan dari Perangkat Tertaut, jadi struk otomatis gagal terkirim | Hubungkan lagi di Metode Pembayaran |
| `Terlalu sering meminta kode. Coba lagi dalam %s detik.` | 429 | `whatsapp-invoice` | Lebih dari 3 kode per menit | Tunggu sebentar |
| `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 | `whatsapp-invoice` | Kasir mengirim struk sebelum Owner menghubungkan WhatsApp | Minta Owner menghubungkannya |
| `Struk hanya untuk transaksi lunas` | 409 | `whatsapp-invoice` | Transaksinya belum dibayar atau dibatalkan | Selesaikan pembayarannya dulu |
| `Layanan WhatsApp Luma sedang tidak bisa dihubungi. Coba lagi nanti` | 503 | `whatsapp-invoice` | Layanan pengirim sedang mati | Coba lagi, atau lapor ke tim Luma |
| `Produk tidak ditemukan` | 404 | `produk-kelola`, `inventori-stok-masuk` | Produk dihapus atau beda usaha | Muat ulang |
| `Produk tidak ditemukan: %s` | 404 | `promo-kelola`, `pengeluaran-pembelian` | Sebagian produk sudah tidak ada | Hapus dari daftar, pilih ulang |
| `Ada produk yang masih terikat promo lain yang sedang berjalan` | 409 | `promo-kelola` | Produk ikut promo lain Aktif/Terjadwal | Keluarkan dari promo itu atau tunggu selesai |
| `Nama promo sudah digunakan` | 409 | `promo-kelola` | Nama promo sudah ada | Pakai nama lain |
| `Tanggal mulai tidak boleh sebelum hari ini` | 400 | `promo-kelola` | Promo dibuat mundur | Pilih hari ini atau sesudahnya |
| `Tanggal selesai tidak boleh sebelum tanggal mulai` | 400 | `promo-kelola` | Periode terbalik | Perbaiki tanggal |
| `Produk promo wajib diisi minimal 1` | 400 | `promo-kelola` | Promo tanpa produk | Pilih produk |
| `Diskon persentase tidak boleh lebih dari 100%` | 400 | `promo-kelola` | Persen > 100 | Isi 0–100 |
| `Promo yang sudah selesai tidak dapat diubah` | 400 | `promo-kelola` | Masa promo lewat | Buat promo baru |
| `Promo tidak ditemukan` | 404 | `promo-kelola` | Promo dihapus | Muat ulang |
| `Pembelian dengan status %s tidak dapat diubah` | 400 | `pengeluaran-pembelian` | Sudah Selesai / Void | Buat pengeluaran baru |
| `Barang yang dibeli wajib diisi minimal 1` | 400 | `pengeluaran-pembelian` | Tanpa rincian | Tambah baris barang |
| `Pembelian tidak ditemukan` | 404 | `pengeluaran-pembelian` | Dokumen dihapus | Muat ulang |
| `Payment gateway belum terhubung` | 400 | `metode-pembayaran` | Midtrans belum dihubungkan | Owner hubungkan Midtrans |
| `Payment gateway belum aktif` | 400 | `metode-pembayaran` | Koneksi Midtrans dimatikan | Aktifkan koneksi Midtrans |
| `Metode pembayaran ini sudah terdaftar untuk owner Anda` | 409 | `metode-pembayaran` | Jenis metode sudah ada | Aktifkan baris yang ada |
| `Hanya Owner yang dapat mengakses credential payment gateway` | 403 | `midtrans-hubungkan` | Bukan Owner | Minta Owner |
| `Credential Midtrans tidak valid` | 400 | `midtrans-hubungkan` | Server Key ditolak, atau dari environment lain | Salin ulang dari environment yang sama (Sandbox/Production) |
| `Credential Midtrans tidak memiliki akses` | 400 | `midtrans-hubungkan` | Environment/akun belum aktif | Cek Sandbox/Production di Midtrans |
| `Midtrans sudah terhubung, gunakan update untuk mengubah credential` | 409 | `midtrans-hubungkan` | Sudah terhubung | Ubah credential, bukan hubungkan |
| `Koneksi ke Midtrans timeout, silakan coba lagi` | 500 | `midtrans-hubungkan` | Jaringan lambat | Coba lagi |
| `Tipe file tidak didukung: %s` | 500 | `dokumen-upload` | Jenis file ditolak | Pakai JPG/PNG/PDF/dst. |
| `Hanya Owner yang dapat mengatur koneksi AI` | 403 | `ai-connect` | Bukan Owner | Minta Owner |
| `Email sudah punya akun Middleware AI` | 409 | `ai-connect` | Email Owner sudah terdaftar di web middleware | Tempel secret key dari Profil web middleware |
| `Secret key middleware ditolak` | 400 | `ai-connect` | Key dihapus di web middleware | Buat key baru, tempel di AI Connect |
| `AI belum terhubung` | 400 | `ai-connect` | Owner belum membuka AI Connect | Minta Owner membuka AI Connect sekali |
| `Middleware AI tidak merespons, silakan coba lagi` | 504 | `ai-connect` | Middleware lambat | Coba lagi |
| `Batas pemakaian AI sedang habis. Silakan coba beberapa saat lagi.` | 429 | `chat-ai`, `dashboard` | Kuota AI habis | Coba lagi nanti, atau sambungkan akun AI di AI Connect |
| `Jatah coba AI gratis sudah habis. Sambungkan akun AI Anda untuk melanjutkan.` | 402 | `chat-ai`, `dashboard` | 20 jawaban dari AI bawaan Luma sudah terpakai dan belum ada akun AI sendiri | Owner menyambungkan akun AI di **AI Connect** |
| `AI terlalu lama menjawab. Silakan coba beberapa saat lagi.` | 504 | `chat-ai`, `dashboard` | AI lambat | Coba lagi |
| `AI sedang tidak bisa dipakai. Silakan coba beberapa saat lagi.` | 502 | `chat-ai`, `dashboard` | Penyedia AI gangguan | Coba lagi nanti; bila terus terjadi hubungi Tim IT |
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
| `Slide %d gagal dibuat: %s. Slide yang sudah jadi tetap tersimpan; klik Lanjutkan untuk membuat sisanya.` | 502 | `pemasaran-konten-ai` | Satu slide gagal, sering karena kuota gambar habis | Klik Lanjutkan nanti |
| `AI tidak berhasil menyusun rancangan slide, silakan buat ulang` | 502 | `pemasaran-konten-ai` | AI gagal | Buat ulang |
| `Slide dan Story belum bisa diposting ke TikTok. Hapus centang akun %s` | 400 | `pemasaran-konten-ai` | Akun TikTok Otomatis dipilih | Hapus centang akun TikTok |
| `Konten ini tidak menunggu gambar` | 409 | `pemasaran-konten-ai` | Gambarnya sudah ada atau sedang dibuat AI Luma | Muat ulang; hapus atau buat ulang kontennya bila perlu |
| `Konten ini butuh %d gambar, yang dikirim %d` | 400 | `pemasaran-konten-ai`, `luma-mcp-sambungan` | Jumlah gambar tidak sama dengan jumlah slide | Unggah sebanyak slidenya |
| `Video hanya bisa dibuat AI Luma` | 400 | `pemasaran-konten-ai` | Video dengan pembuat lain | Pilih AI Luma |
| `AI ini belum boleh membuat konten. Pilih Baca & ubah untuk Pemasaran di menu Luma MCP.` | 400 | `pemasaran-konten-ai`, `pemasaran-jadwal-dan-tayang` | Izin AI-nya hanya baca | **Atur Izin** di Luma MCP |
| `Alamat panggilan tidak cocok. Salin "Fire URL" dari tugas terjadwal di Claude.` | 400 | `luma-mcp-sambungan` | Alamat bukan Fire URL Claude | Salin ulang Fire URL |
| `Konten ini diunggah sendiri. Untuk mengganti gambarnya, hapus lalu unggah lagi.` | 400 | `pemasaran-konten-ai` | Buat ulang konten unggahan | Hapus lalu unggah lagi |
| `Brief konten ini sudah dihapus` | 400 | `pemasaran-konten-ai` | Brief dihapus | Buat konten dengan brief lain |
| `Jadwal tidak ditemukan` | 404 | `pemasaran-jadwal-dan-tayang` | Jadwal dihapus | Muat ulang |
| `Tayang ini tidak bisa dicoba ulang` | 409 | `pemasaran-jadwal-dan-tayang` | Status bukan gagal/dilewati | — |
| `Tayang ini tidak bisa dibatalkan` | 409 | `pemasaran-jadwal-dan-tayang` | Sudah tayang/sedang diposting | — |
| `Tayang masih berjalan` | 409 | `pemasaran-jadwal-dan-tayang` | Hapus tayang yang masih terjadwal | Batalkan dulu |
| `Instagram hanya menerima gambar JPEG; buat ulang kontennya` | 400 | `pemasaran-jadwal-dan-tayang` | Format gambar tidak diterima IG | Buat ulang konten |
| `ffmpeg belum terpasang di server, video tidak bisa diproses` | 500 | `pemasaran-konten-ai` | Server kurang komponen | Hubungi Tim IT |
| `Role Anda tidak punya akses ke menu ini` | 403 | `role-pengguna` | Menu tidak dicentang di role | Minta Owner mencentangnya di Role Pengguna |
| `Role Anda tidak punya akses untuk mengubah data ini` | 403 | `master-flex-params` | Role tanpa menu Kategori | Minta Owner memberi menu Kategori |
| `Akun Anda belum terhubung ke usaha mana pun` | 403 | semua | Akun tidak tertaut usaha | Hubungi Owner / Tim IT |
| `Cabang wajib dipilih` | 400 | `cabang-kelola` | Akun tanpa cabang | Minta Owner memberi cabang di menu Karyawan |
| `Cabang tidak dapat diubah setelah dibuat` | 400 | `cabang-kelola`, `produk-kelola`, `promo-kelola` | Data tetap di cabang asalnya | Buat ulang di cabang yang benar |
| `Periode tidak dikenal` | 400 | `dashboard` | Periode salah | Pilih periode dari daftar |
| `Rentang paling panjang 366 hari` | 400 | `dashboard` | Rentang tanggal terlalu panjang | Pilih rentang lebih pendek |
| `Tanggal akhir tidak boleh melewati hari ini` | 400 | `dashboard` | Tanggal di masa depan | Pilih sampai hari ini |
| `Produk ini belum terjual di periode ini` | 404 | `dashboard` | Tidak ada penjualan produk itu | Pilih periode lain |
| `Karyawan ini punya akses ke cabang yang tidak Anda kelola. Minta Owner yang mengaturnya.` | 403 | `karyawan-kelola` | Melebihi akses pemberi | Minta Owner |
| `Role ini punya akses melebihi akses Anda. Minta Owner yang mengaturnya.` | 403 | `karyawan-kelola` | Melebihi akses pemberi | Minta Owner |
| `Hanya Owner yang dapat mengatur role dan akses menunya` | 403 | `role-pengguna` | Bukan Owner | Minta Owner |
| `Nama role Owner tidak boleh dipakai` | 400 | `role-pengguna`, `karyawan-kelola` | Nama khusus | Pakai nama lain |
| `Pilih minimal 1 produk yang memakai barang ini` | 400 | `inventori-stok-masuk` | Barang tanpa produk | Pilih atau buat produknya dulu |
| `Satuan harus sejenis dengan %s` | 400 | `inventori-stok-masuk` | Satuan takaran beda jenis | Pakai satuan sejenis |
| `Jumlah tidak boleh kurang dari yang sudah terpakai (%s)` | 400 | `inventori-stok-masuk` | Jumlah baru terlalu kecil | Isi minimal sebesar yang terpakai |
| `Stok masuk tidak ditemukan` | 404 | `inventori-stok-masuk` | Barang dihapus / cabang lain | Muat ulang |
| `Harga, promo, atau pajak baru saja berubah. Periksa totalnya lalu coba lagi.` | 409 | `transaksi-kasir` | Harga di layar sudah lama | Periksa total, ulangi |
| `Pembayaran dibatalkan: %s` | 409 | `transaksi-kasir` | Produk nonaktif, stok kurang, bahannya habis atau belum diisi, atau belum punya harga jual | Kurangi jumlah, tambah stok atau bahannya, atau isi Harga Jual produk |
| `Jenis usaha cabang ini Supply Chain, jadi tidak menerima penjualan lewat Kasir dan menu QR.` | 409 | `transaksi-kasir` | Jenis Usaha cabang hanya memasok usaha lain | Owner mengubah **Jenis Usaha** menjadi Keduanya di menu **Cabang** |
| `%s sedang nonaktif. Aktifkan di menu Metode Pembayaran` | 400 | `transaksi-kasir`, `metode-pembayaran` | Metode dimatikan | Aktifkan metodenya |
| `Server Key Midtrans ditolak. Minta Owner memeriksanya di menu Metode Pembayaran` | 400 | `transaksi-kasir` | Server Key salah | Owner memperbarui credential Midtrans |
| `Tidak dapat terhubung ke Midtrans, silakan coba lagi` | 500 | `transaksi-kasir` | Gangguan jaringan / Midtrans | Coba lagi, atau pakai Tunai |
| `Uang diterima kurang Rp%s` | 400 | `transaksi-kasir` | Uang tunai lebih kecil dari total | Isi uang yang benar, atau kosongkan bila pas |
| `Hanya transaksi lunas yang bisa dibatalkan` | 409 | `transaksi-kasir` | Belum lunas, atau sudah dibatalkan | Muat ulang |
| `Kasir sudah ditutup. Buka kasir lagi sebelum menjual` | 409 | `transaksi-kasir`, `tutup-kasir` | Shift ditutup di perangkat lain | Buka Kasir lagi |
| `Kasir Anda di cabang ini masih buka. Tutup dulu sebelum membuka lagi` | 409 | `tutup-kasir` | Sudah dibuka di perangkat lain | Muat ulang halaman Kasir |
| `Kasir ini sudah ditutup` | 409 | `tutup-kasir` | Sudah ditutup orang lain | Muat ulang |
| `Transaksi tidak ditemukan` | 404 | `transaksi-kasir` | Milik usaha atau cabang lain | Muat ulang |
| `Chat AI hanya untuk Owner` | 403 | `chat-ai` | Bukan Owner | Minta Owner yang bertanya |
| `Lampiran tidak bisa dikirim` | 400 | `chat-ai` | Jenis / ukuran lampiran | Lihat pesan rincinya |
| `Obrolan tidak ditemukan` | 404 | `chat-ai` | Obrolan dihapus | Mulai chat baru |
| `Chat AI belum dikonfigurasi: isi LUMA_CONTEXT_SECRET dan LUMA_APP_ENV di server` | 500 | `chat-ai` | Pengaturan server kurang | Hubungi Tim IT |
| `Hanya Owner yang dapat menyambungkan AI ke data usaha` | 403 | `luma-mcp-sambungan` | Bukan Owner | Minta Owner |
| `Luma MCP belum disiapkan di server ini` | 503 | `luma-mcp-sambungan` | Pengaturan server kurang | Hubungi Tim IT |
| `Permintaan ini sudah kedaluwarsa. Ulangi dari aplikasi AI-mu.` | 400 | `luma-mcp-sambungan` | Halaman izin terlalu lama dibuka | Ulangi dari aplikasi AI |
| `Data Luma sedang tidak bisa dibaca. Coba lagi sebentar lagi.` | 502 | `luma-mcp-sambungan` | luma-mcp tidak bisa dihubungi | Coba lagi; bila berulang hubungi Tim IT |
| `Hanya Owner yang dapat mengatur API integrasi` | 403 | `api-integrasi` | Bukan Owner | Minta Owner |
| `x-api-key tidak berlaku` | 401 | `api-integrasi` | Key salah, kedaluwarsa, atau dicabut | Owner membuat key baru di Profil |
| `Alamat ini tidak dibuka untuk API integrasi` | 403 | `api-integrasi` | Alamat di luar daftar | Lihat `/dokumentasi-api` |
| `Key ini tidak punya izin membuka <data>` | 403 | `api-integrasi` | Data itu tidak dibuka untuk key ini | Buat key baru dengan izin data itu |
| `Key ini hanya boleh membaca <data>` | 403 | `api-integrasi`, `luma-mcp-sambungan` | Izinnya hanya baca | API integrasi: buat key baru dengan izin **Baca & ubah**. Luma MCP: **Atur Izin** di AI yang tersambung |
| `Maksimal 120 permintaan per menit. Coba lagi dalam <n> detik.` | 429 | `api-integrasi` | Aplikasi memanggil terlalu sering | Tunggu sesuai `Retry-After` |
| `Data master ini dipakai semua usaha, jadi tidak dapat diubah lewat API` | 403 | `master-flex-params` | Satuan, menu, bank, dan master bawaan lain | Tidak bisa diubah; hubungi Tim IT |
| `Lampiran wajib diunggah` | 400 | `bantuan-masukan` | Laporan tanpa lampiran | Unggah tangkapan layar atau PDF |
| `Laporan tidak ditemukan` | 404 | `bantuan-masukan` | Laporan usaha lain | Muat ulang |
| `Toko tidak ditemukan` | 404 | `toko-online` | Link salah, atau usaha itu tidak punya cabang Supply Chain / Keduanya | Minta link baru; supplier memeriksa jenis usaha di Cabang |
| `Pesanan tidak ditemukan` | 404 | `toko-online`, `sales-order`, `order-customer` | Pesanan akun, usaha, atau cabang lain | Masuk dengan akun yang benar |
| `Isi {satuan besar} {produk} baru saja berubah menjadi {isi} {satuan}. Muat ulang toko lalu periksa keranjangnya.` | 409 | `toko-online`, `sales-order` | Penjual baru mengganti isi kartonnya | Muat ulang, periksa jumlahnya, lalu pesan lagi |
| `{produk} hanya dijual per {satuan besar}. Muat ulang toko lalu periksa keranjangnya.`, `{produk} sekarang hanya dijual per {satuan}. Muat ulang toko lalu periksa keranjangnya.` | 409 | `toko-online`, `sales-order` | Satuan itu tidak dijual ke usaha lain | Pesan dengan satuan yang ditampilkan |
| `Jumlahnya kurang dari minimal order: <produk> minimal <n> <satuan>` | 409 | `toko-online` | Jumlah di bawah minimal | Tambah jumlahnya |
| `Ada produk yang sudah tidak dijual. Muat ulang toko lalu periksa keranjangnya.` | 409 | `toko-online` | Produk dihapus, nonaktif, atau tanpa harga partai | Muat ulang, keluarkan produknya |
| `Harga baru saja berubah. Muat ulang toko lalu periksa totalnya.` | 409 | `toko-online` | Supplier baru mengubah harga | Muat ulang, periksa total |
| `Terlalu banyak pesanan. Coba lagi dalam <n> detik.` | 429 | `toko-online` | Lebih dari 5 pesanan per menit | Tunggu |
| `Alasan penolakan wajib diisi` | 400 | `sales-order` | Menolak tanpa alasan | Isi alasannya |
| `Pesanan ini sudah lunas` (atau `sudah dikirim`, `sudah ditolak`, `sudah dibatalkan`, `sudah diterima dan menunggu pembayaran`) | 409 | `sales-order` | Langkah itu sudah lewat, mungkin oleh karyawan lain | Muat ulang |
| `Tidak ada bukti transfer yang perlu dicek` | 409 | `sales-order` | Bukti belum dikirim atau sudah dijawab | Muat ulang; tunggu customer mengirim bukti |
| `Cabang ini belum menerima Sales Order. Ubah Jenis Usaha-nya di menu Cabang.` | 409 | `sales-order` | Buat SO untuk cabang Layanan & Penjualan | Ubah **Jenis Usaha** cabangnya |
| `Tagihan tidak ditemukan` | 404 | `sales-order` | Link tagihan salah | Minta link baru ke penjual |
| `Pesanan ini tidak menunggu pembayaran. Muat ulang halamannya.` | 409 | `sales-order` | Sudah lunas atau dibatalkan | Muat ulang |
| `Bukti transfer Anda masih dicek penjual` | 409 | `sales-order` | Bukti sebelumnya belum dijawab | Tunggu jawaban penjual |
| `Bukti transfer harus berupa JPG, PNG, WEBP, atau PDF` | 400 | `sales-order` | Jenis file salah | Kirim foto atau PDF |
| `Penjual ini tidak menerima transfer bank. Pilih cara bayar lain.` | 409 | `sales-order` | Rekening cabang belum diisi | Pilih cara bayar lain |
| `DO hanya bisa dibuat untuk Sales Order yang sudah lunas, atau yang DP dan Tempo-nya sudah berjalan, dan belum selesai dikirim` | 409 | `delivery-order` | SO belum lunas, sudah selesai, atau batal | Tunggu pembayaran atau persetujuan customer, atau muat ulang |
| `Sisa pembayarannya harus lunas dulu sebelum barang dikirim` | 409 | `delivery-order` | DP yang sisanya disepakati dibayar sebelum dikirim | Tagih sisanya dulu |
| `DO ditahan karena {no. SO} milik customer ini sudah lewat jatuh tempo. Tagih dulu, atau minta Owner mengizinkan kirim` | 409 | `delivery-order` | Customer punya tagihan lain yang telat | Tagih yang telat, atau Owner menekan **Izinkan Kirim** |
| `DO untuk pesanan ini tidak sedang ditahan` | 409 | `sales-order` | Izinkan Kirim padahal tidak ada yang menahan | Muat ulang, lalu Buat DO |
| `Customer ini belum boleh berhutang. Owner bisa memberi batas hutang di menu Hutang Piutang` | 409 | `sales-order` | Tempo atau DP dengan sisa setelah diterima, tanpa batas hutang | Owner memberi batas hutang, atau pilih cara bayar lain |
| `Melebihi batas hutang customer ini. Hutang pesanan ini Rp{jumlah}, sisa batasnya Rp{jumlah}` | 409 | `sales-order` | Hutang customer jadi lewat batasnya | Naikkan batasnya, atau pilih cara bayar lain |
| `Nominal DP wajib diisi dalam rupiah` | 400 | `sales-order` | DP kosong | Isi nominalnya |
| `DP harus lebih kecil dari totalnya. Kalau dibayar semua di muka, pilih Lunas` | 400 | `sales-order` | DP sama dengan atau lebih dari total | Kecilkan DP, atau pilih Lunas |
| `Jatuh tempo harus 1 sampai 365 hari` | 400 | `sales-order` | Hari jatuh tempo kosong atau terlalu lama | Isi 1 sampai 365 |
| `Pilih kapan sisanya dibayar` | 400 | `sales-order` | Waktu pelunasan belum dipilih | Pilih sebelum dikirim atau setelah diterima |
| `Pilih DP kembali atau hangus kalau customer batal` | 400 | `sales-order` | Nasib DP belum dipilih | Pilih salah satu |
| `Pilih siapa yang membatalkan` | 400 | `sales-order` | Membatalkan pesanan yang DP-nya sudah masuk | Pilih Customer atau Kami |
| `Sudah ada uang yang masuk, jadi cara bayarnya tidak bisa diubah` | 409 | `sales-order` | Ubah Cara Bayar sesudah ada pembayaran | Batalkan dan buat SO baru kalau memang harus diubah |
| `Setujui dulu cara bayarnya, lalu bayar` | 409 | `sales-order` | Customer membayar sebelum setuju | Tekan Saya Setuju dulu |
| `Syaratnya baru saja diubah penjual. Muat ulang halamannya lalu cek lagi` | 409 | `sales-order` | Penjual mengganti syaratnya saat customer membuka halaman | Muat ulang, cek, lalu setujui |
| `Pesanan ini tidak menunggu persetujuan. Muat ulang halamannya` | 409 | `sales-order` | Sudah disetujui atau dibatalkan | Muat ulang |
| `Barangnya sudah ada yang dikirim. Batalkan sisanya lewat menu Return` | 409 | `sales-order` | Batalkan Pesanan sesudah ada DO | Buat Return Tidak Bisa Dipenuhi |
| `Hanya untuk pesanan yang semua barangnya sudah diterima dan belum lunas` | 409 | `hutang-piutang` | Beri Waktu atau Tidak Bisa Ditagih terlalu awal, atau sudah lunas | Muat ulang |
| `Jatuh tempo baru harus sesudah yang sekarang dan belum lewat` | 400 | `hutang-piutang` | Tanggal barunya tidak mundur | Pilih tanggal sesudahnya |
| `Batas hutang wajib diisi dalam rupiah` | 400 | `hutang-piutang` | Batas kosong | Isi angkanya, atau pilih Tidak |
| `Customer tidak ditemukan` | 404 | `hutang-piutang` | Nomornya belum pernah memesan dan belum punya batas | Cek nomornya |
| `Hanya Owner yang dapat mengatur batas hutang` | 403 | `hutang-piutang` | Karyawan mengubah batas; pesan serupa untuk mengubah jatuh tempo, menghapus tagihan, dan mengizinkan kirim | Minta Owner |
| `Promo ini sudah resmi, jadi isinya terkunci. Hentikan lalu buat yang baru kalau ada yang berubah` | 409 | `promo-supplier` | Isinya sudah disetujui supplier | Hentikan promonya, lalu buat yang baru |
| `Promo ini sudah tidak berlaku. Pilih promo lain, atau buat pesanannya tanpa promo` | 409 | `promo-supplier`, `sales-order` | Promonya selesai atau dihentikan saat SO dibuat | Pilih promo lain |
| `{promo} tidak berlaku untuk customer ini` | 409 | `promo-supplier`, `sales-order` | Promonya hanya untuk customer tertentu | Cek nomor WhatsApp customer, atau pilih promo lain |
| `Syarat {promo} belum terpenuhi: {syarat}` | 409 | `promo-supplier`, `sales-order` | Jumlah barangnya kurang | Tambah jumlahnya, atau lepas promonya |
| `Barang gratis di {promo} sudah dihapus dari Inventory` (atau `dari Produk`) | 409 | `promo-supplier`, `sales-order` | Barang gratisnya dihapus sesudah promonya resmi | Pakai promo lain, atau hentikan promonya lalu terbitkan yang baru |
| `Bahannya tidak ada di Inventory cabang ini`, `Barang gratisnya tidak ada di cabang ini` | 400 | `promo-supplier` | Barang gratisnya milik cabang lain atau sudah dihapus | Pilih lagi, atau ketik namanya lalu Tambah |
| `Limit {promo} sudah habis` | 409 | `promo-supplier`, `sales-order` | Limitnya sudah dipakai semua SO lain | Buat SO tanpa promo, atau terbitkan promo baru |
| `Customer belum menyetujui invoice-nya. Ubah syarat atau isi SO-nya saja` | 409 | `credit-note` | Invoice DP atau Tempo belum disetujui customer | Tunggu customer menekan **Saya Setuju** di invoice, atau ubah SO-nya |
| `Pesanan ini belum diterima, ditolak, batal, atau pembayaran tes, jadi tidak bisa diberi credit note` | 409 | `credit-note` | SO-nya belum berjalan | Pilih SO lain |
| `Potongan paling banyak {rupiah}, nilai SO ini dikurangi credit note lainnya` | 400 | `credit-note` | Total credit note melebihi nilai SO | Kecilkan potongannya |
| `Potongannya lebih besar dari sisa tagihan. Pilih simpan jadi saldo atau transfer ke customer` | 400 | `credit-note` | Tagihan tinggal sedikit atau sudah lunas | Pilih **Simpan jadi Saldo** atau **Transfer ke customer** |
| `Hanya Owner yang dapat mengizinkan credit note` | 403 | `credit-note` | Karyawan menekan Izinkan | Minta Owner mengizinkan |
| `Credit note ini sudah disetujui customer, jadi isinya terkunci` | 409 | `credit-note` | Customer sudah setuju | Buat credit note baru kalau ada potongan lain |
| `Saldo credit note customer ini baru saja berubah. Muat ulang lalu periksa lagi` | 409 | `credit-note`, `sales-order` | Saldonya dipakai pesanan lain bersamaan | Muat ulang halamannya |
| `Batas klaim promo ini sudah lewat` | 409 | `debit-note` | Klaim dibuat sesudah tanggal yang disepakati | Bicarakan dengan supplier |
| `{nomor SO} barangnya belum diterima semua` | 409 | `debit-note` | POD-nya belum lengkap | Unggah POD di **DO & POD**, lalu klaim lagi |
| `{nomor SO} return-nya belum selesai` | 409 | `debit-note` | Jumlahnya masih bisa berubah | Selesaikan return-nya dulu |
| `Debit note ini sudah resmi, jadi isinya terkunci` | 409 | `debit-note` | Supplier sudah menyetujui klaimnya | Tunggu penggantiannya |
| `Kiriman sebelumnya masih dicek. Tunggu kabarnya dulu` | 409 | `debit-note` | Supplier mengirim dua kali | Tunggu penjual mengecek yang pertama |
| `Sisa tagihan {nomor PO} sudah lebih kecil dari potongannya. Pilih Tidak Sesuai supaya supplier memilih PO lain atau transfer` | 409 | `debit-note` | PO-nya keburu dibayar atau di-return | Tekan **Tidak Sesuai** |
| `Kesepakatan ini sudah resmi, jadi isinya terkunci. Buat yang baru kalau ada yang berubah` | 409 | `kesepakatan-supplier` | Supplier sudah menyetujuinya | Buat kesepakatan baru |
| `Kesepakatan ini sedang diubah atau sudah dibatalkan. Tunggu kabar berikutnya` | 409 | `kesepakatan-supplier` | Supplier membuka link saat isinya sedang diubah | Tunggu kiriman yang baru |
| `{barang} sudah ada dengan satuan {satuan}. Pilih dari daftar barang` | 400 | `kesepakatan-supplier` | Barang Baru memakai nama barang yang sudah tersimpan | Pilih barangnya dari daftar |
| `Kesepakatan ini belum disetujui atau tidak berlaku di tanggal pengeluarannya` | 400 | `debit-note` | Biayanya dibayar di luar masa kesepakatan | Pilih kesepakatan lain, atau tagih dengan bukti |
| `Harga {barang} yang benar harus lebih murah dari harga di PO` | 400 | `debit-note` | Tidak ada selisih yang bisa ditagih | Cek harganya, atau kosongkan barang itu |
| `Bukti harga yang benar wajib diisi, karena belum ada di kesepakatan` | 400 | `debit-note` | Harganya diketik sendiri | Unggah daftar harga atau chat |
| `{barang} dari PO ini belum datang, sudah dikembalikan, atau sudah ditagih` | 409 | `debit-note` | Tidak ada jumlah yang bisa ditagih | Catat **Terima Barang** dulu, atau pilih barang lain |
| `Pengeluaran ini sudah ditagih di debit note lain` | 409 | `debit-note` | Satu pengeluaran hanya untuk satu debit note | Buka debit note yang lama |
| `{biaya} untuk {nomor PO} sudah ditagih sampai batasnya` | 409 | `debit-note` | Batas kesepakatan biaya per PO habis | Bicarakan dengan supplier |
| `Debit note ini tidak bisa diganti dengan barang. Pilih transfer atau potong tagihan` | 409 | `debit-note` | Ganti Barang hanya untuk bonus | Pilih cara lain |
| `Pengeluaran ini sudah ditagih ke supplier lewat Debit Note, jadi tidak bisa dihapus` | 409 | `pengeluaran-pembelian` | Biayanya sedang atau sudah ditagih | Batalkan dulu debit note-nya kalau belum disetujui |
| `Selisih harga {barang} masih ditagih lewat debit note. Tunggu jawaban supplier, atau batalkan dulu debit note-nya` | 409 | `return-pembelian` | Harga barang yang di-return belum pasti | Tunggu jawaban supplier |
| `Supplier ini sudah punya kesepakatan. Nonaktifkan saja supaya tidak bisa dipakai lagi` | 409 | `supplier-kelola` | Supplier dihapus padahal punya kesepakatan | Nonaktifkan |
| `Uang ini tercatat dari Debit Note, jadi tidak bisa dihapus` | 409 | `pengeluaran-pembelian` | Uang pengganti dari supplier | Biarkan tercatat |
| `Supplier ini sudah punya promo. Nonaktifkan saja supaya tidak bisa dipakai lagi` | 409 | `supplier-kelola` | Supplier dihapus padahal punya promo | Nonaktifkan |
| `Tagihannya baru saja berubah. Muat ulang halamannya` | 409 | `purchase-order` | Tagihan PO berubah saat form Bayar terbuka | Muat ulang, lalu bayar jumlah yang baru |
| `Return ini sudah memotong tagihan customer, jadi tidak bisa dibatalkan` | 409 | `return-penjualan` | Return sudah resmi dan memotong tagihan | Tagih sisanya yang baru |
| `Return ini sudah memotong hutang ke supplier, jadi tidak bisa dibatalkan` | 409 | `return-pembelian` | Return sudah resmi dan memotong hutang | Bayar sisa hutang yang baru |
| `Ada bukti transfer customer yang belum dicek penjual. Return ini bisa disetujui sesudah itu` | 409 | `return-penjualan` | Customer baru mengirim bukti transfer | Penjual mengecek buktinya dulu |
| `{produk} tinggal {jumlah} {satuan} yang belum dikirim` | 409 | `delivery-order` | Jumlahnya melebihi sisa SO | Kurangi jumlahnya |
| `Isi jumlah yang dikirim minimal untuk 1 produk` | 400 | `delivery-order` | Semua jumlah 0 | Isi jumlahnya |
| `Foto surat jalan harus berupa JPG, PNG, WEBP, atau PDF` | 400 | `delivery-order` | Jenis file salah | Unggah foto |
| `Ukuran foto maksimal 10 MB` | 400 | `delivery-order` | Fotonya terlalu besar | Pakai foto yang lebih kecil |
| `DO ini sudah selesai` (atau `sudah dibatalkan`) | 409 | `delivery-order` | Sudah dikerjakan orang lain | Muat ulang |
| `Pilih siapa yang menanggung ongkir` | 400 | `delivery-order` | Penanggung ongkir belum dipilih | Pilih Penjual atau Customer |
| `Ongkir wajib diisi dalam rupiah` | 400 | `delivery-order` | Ditanggung penjual, jumlahnya kosong | Isi ongkirnya |
| `Nama driver wajib diisi`, `HP driver wajib diisi, mis. 081234567890`, `Plat nomor wajib diisi` | 400 | `delivery-order` | Data jasa angkut belum lengkap | Lengkapi sebelum DO terbit |
| `Foto surat jalannya masih menunggu dicek` | 409 | `delivery-order` | Foto dari customer belum dijawab | Buka DO-nya di tab DO & POD, tekan Cek Penerimaan, lalu DO Selesai atau minta foto baru |
| `Belum ada foto surat jalan yang perlu dicek` | 409 | `delivery-order` | Customer belum mengunggah, atau sudah dijawab orang lain | Muat ulang |
| `Foto surat jalan untuk DO ini diunggah oleh penjual` | 409 | `delivery-order` | DO dibawa tim penjual | Serahkan ke tim penjual |
| `Dokumen ini tidak tercatat di Luma` | 404 | `cek-dokumen` | QR dokumen tidak dikenal | Tanyakan ke pihak yang memberikan dokumennya |
| `Pesanan ini %s, jadi tidak punya invoice` | 409 | `cek-dokumen` | Pesanan belum diterima, ditolak, atau dibatalkan | Terima pesanannya dulu |
| `Surat jalan tidak ditemukan` | 404 | `delivery-order` | Link surat jalan salah | Minta link baru ke penjual |
| `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 | `delivery-order` | Kirim ulang surat jalan tanpa WhatsApp usaha | Salin link-nya dan kirim sendiri |
| `DO tidak ditemukan` | 404 | `delivery-order` | DO bukan milik SO itu | Muat ulang |
| `Return hanya untuk DO yang sudah selesai` | 409 | `return-penjualan` | DO belum diterima customer | Selesaikan DO-nya dulu |
| `{produk} dari DO ini tinggal {jumlah} {satuan} yang bisa dikembalikan` | 409 | `return-penjualan` | Melebihi yang diterima, atau sebagian sudah di-return | Kurangi jumlahnya |
| `Sales Order ini sudah dibatalkan dan uangnya sudah dikembalikan` | 409 | `return-penjualan` | Transaksi SO-nya sudah dibatalkan | Tidak perlu return lagi |
| `{produk} tinggal {jumlah} {satuan} yang belum dikirim` | 409 | `return-penjualan` | Melebihi yang belum masuk DO atau return lain | Kurangi jumlahnya, atau batalkan DO yang belum jalan |
| `Hanya Sales Order yang sudah berjalan dan belum selesai dikirim yang bisa dikembalikan uangnya` | 409 | `return-penjualan` | SO belum lunas atau semua barangnya sudah dikirim | Barang yang rusak: pilih Barang Rusak dari DO-nya |
| `Uang {no. SO} dikembalikan lewat menu Return, dengan persetujuan customer` | 409 | `return-penjualan` | Batalkan Transaksi untuk Sales Order | Buka transaksinya, tekan Kembalikan Uang lewat Return |
| `Return ini belum resmi, masih menunggu persetujuan {customer/supplier}` | 409 | `return-penjualan`, `return-pembelian` | Uang atau barang pengganti dicatat sebelum disetujui | Tunggu disetujui lewat link, atau catat persetujuannya beserta bukti |
| `Return ini belum resmi, {customer/supplier} minta jumlahnya diubah` | 409 | `return-penjualan`, `return-pembelian` | Permintaan ubahnya belum dijawab | Tekan Ubah Jumlah, lalu kirim lagi |
| `Return ini sudah resmi, jadi isinya terkunci. Kalau ada yang berubah, batalkan lalu buat yang baru` | 409 | `return-penjualan`, `return-pembelian` | Mengubah atau menyetujui return yang sudah resmi | Muat ulang; kalau memang berubah, batalkan dan buat baru |
| `Usulannya baru saja diubah. Muat ulang halaman ini, lalu cek jumlahnya lagi` | 409 | `return-penjualan`, `return-pembelian` | Customer atau supplier menjawab usulan lama | Muat ulang halaman link-nya |
| `Jumlahnya perlu diperbaiki {nama usaha} dulu. Mereka sudah dikabari` | 409 | `return-pembelian` | Supplier setuju, tetapi stoknya sudah terpakai | Pembeli mengubah jumlahnya, lalu mengirim lagi |
| `Isi nama bank, nomor rekening, dan nama pemiliknya` | 400 | `return-penjualan` | Rekening untuk uang kembali tidak lengkap | Contoh: BCA 1234567890 a.n. Rina |
| `Pilih barang pengganti atau uang kembali` | 400 | `return-penjualan` | Penyelesaian belum dipilih | Pilih salah satu sesuai kesepakatan |
| `Maksimal {rupiah}, sesuai harga barangnya` | 400 | `return-penjualan` | Uang kembali melebihi harga barang yang rusak | Kurangi jumlah uangnya |
| `Barang penggantinya sudah dikirim dengan {no. DO}` | 409 | `return-penjualan` | DO penggantinya sudah ada | Muat ulang |
| `Batalkan DO penggantinya dulu: {no. DO}` | 409 | `return-penjualan` | Return dibatalkan padahal DO pengganti masih ada | Batalkan DO itu dulu |
| `Return ini sudah selesai` (atau `sudah dibatalkan`) | 409 | `return-penjualan` | Sudah dikerjakan orang lain | Muat ulang |
| `Return tidak ditemukan` | 404 | `return-penjualan` | Return usaha atau cabang lain | Masuk dengan akun yang benar |
| `Stok kurang: {produk} tinggal {jumlah} {satuan}` | 409 | `delivery-order`, `return-penjualan` | Jumlah di DO melebihi stok | Kurangi jumlahnya, atau buat Produksi dulu |
| `Stok kurang: bahan {produk} cukup untuk {jumlah} {satuan}` | 409 | `delivery-order`, `return-penjualan` | Bahan produk yang dibuat saat dipesan tidak cukup | Kurangi jumlahnya, atau isi bahannya di Inventory |
| `Pilih dulu pesanannya sudah dibuat atau belum` | 400 | `transaksi-kasir`, `delivery-order` | Membatalkan produk yang dibuat saat dipesan | Pilih Belum dibuat atau Sudah dibuat |
| `Produk ini masih diproduksi. Selesaikan atau batalkan produksinya dulu.` | 409 | `produk-kelola` | Cara Menyiapkan diganti selagi produksinya berjalan | Selesaikan atau batalkan produksinya |
| `Bahan belum cukup: {bahan} kurang {jumlah} {satuan}. Paling banyak bisa dibuat {jumlah} {satuan produk}` | 409 | `produksi` | Bahan di Inventory kurang | Kurangi jumlahnya, atau buat PO |
| `{produk} belum punya bahan. Sambungkan bahannya di Inventory dulu` | 409 | `produksi` | Takaran produk belum diisi | Isi di menu Inventory |
| `Data supplier belum lengkap. Lengkapi dulu di menu Supplier` | 400 | `purchase-order` | Kontak, alamat, atau rekening supplier kosong | Lengkapi di menu Supplier |
| `Alamat cabang ini belum diisi. Lengkapi dulu di menu Cabang` | 400 | `purchase-order` | Alamat kirim belum ada | Isi alamat cabang |
| `Supplier ini sudah nonaktif` | 400 | `purchase-order` | Supplier dimatikan | Aktifkan, atau pilih supplier lain |
| `{barang} tinggal {jumlah} {satuan} yang belum datang. Pilih kelebihannya dikembalikan atau bonus dari supplier` | 409 | `purchase-order` | Barang datang lebih dari pesanan | Pilih Dikembalikan atau Bonus gratis |
| `Barang PO ini sudah selesai diterima. Untuk membeli lagi, buat PO baru` | 409 | `purchase-order` | PO sudah lengkap | Buat PO baru |
| `Yang ditolak tidak boleh lebih dari yang datang` | 400 | `purchase-order` | Jumlah ditolak salah | Perbaiki jumlahnya |
| `Uang yang masuk wajib diisi dalam rupiah` | 400 | `sales-order` | Jumlah transfer kosong atau tidak bulat | Isi uang yang masuk di rekening |
| `Ada bukti transfer yang belum dicek. Cek dulu uangnya, lalu batalkan` | 409 | `sales-order` | SO dibatalkan sebelum buktinya dijawab | Jawab bukti transfernya |
| `Kelebihan transfernya sudah dikembalikan` | 409 | `sales-order` | Sudah dicatat orang lain | Muat ulang |
| `Yang diterima tidak boleh lebih dari yang dikirim` | 400 | `delivery-order` | Jumlah diterima salah | Perbaiki jumlahnya |
| `Kalau tidak ada barang yang diterima, batalkan DO ini` | 400 | `delivery-order` | Semua produk diterima 0 | Batalkan DO |
| `Total belanja harus dalam rupiah, minimal 0` | 400 | `inventori-stok-masuk` | Total di nota negatif atau berkoma | Isi angka bulat, atau kosongkan |
| `Isi satuan besar harus bilangan bulat, paling sedikit 2` | 400 | `produk-kelola` | Isi kartonnya 1, 0, atau berkoma | Isi jumlah satuan di dalam 1 karton |
| `Satuan besar harus berbeda dari satuannya` | 400 | `produk-kelola`, `purchase-order` | Nama satuan besar sama dengan satuan stoknya | Pilih nama lain, contoh karton |
| `Isi 1 {satuan besar} harus lebih dari 1` | 400 | `purchase-order` | Isi karton di PO belum benar | Isi jumlah di dalam 1 karton |
| `Jumlah {satuan besar} harus bilangan bulat` | 400 | `purchase-order` | Jumlah karton berkoma | Isi karton utuh, atau beli per satuan kecil |
| `Biaya lain harus dalam rupiah, minimal 0` | 400 | `produk-kelola` | Biaya Lain negatif atau berkoma | Isi angka bulat, atau kosongkan |
| `Stok masuk ini berasal dari {nomor PO}, jadi ...` | 409 | `inventori-stok-masuk` | Barang dari PO terkunci | Barang rusak lewat Return |
| `Produk ini masih punya stok {jumlah} {satuan}. Cara menyiapkan bisa diganti sesudah stoknya habis.` | 409 | `produk-kelola` | Cara Menyiapkan diganti selagi stoknya ada | Habiskan stoknya dulu |
| `Produk ini masih ada di {nomor SO} yang belum selesai. Nonaktifkan saja produknya.` | 409 | `produk-kelola` | Produk dihapus selagi dipesan | Nonaktifkan |
| `Jenis usaha belum bisa diganti karena {nomor} masih berjalan. Selesaikan atau batalkan dulu` | 400 | `cabang-kelola` | Menu Supply Chain akan hilang | Selesaikan dokumennya |
| `Pengeluaran ini ongkir dari Delivery Order, jadi tidak bisa dihapus` | 409 | `pengeluaran-pembelian` | Ongkir tercatat dari DO | Biarkan tercatat |
| `Barang PO ini sudah datang, jadi tidak bisa dibatalkan` | 409 | `purchase-order` | Sebagian barang sudah diterima | Pakai Sisanya Tidak Dikirim |
| `Supplier sudah menerima uangnya, jadi pembayaran ini tidak bisa dibatalkan` | 409 | `purchase-order` | Supplier sudah menekan Uang Sudah Diterima | Hubungi supplier; uang kembali lewat Return atau pembatalan PO |
| `Supplier belum menjawab. Pembayaran bisa dibatalkan kalau supplier bilang uangnya belum diterima` | 409 | `purchase-order` | Pembayaran masih menunggu dicek | Tunggu atau hubungi supplier |
| `Masih ada return uang kembali untuk PO ini. Batalkan return-nya dulu` | 409 | `purchase-order` | Ada return ke supplier yang belum selesai | Batalkan return-nya, lalu ulangi |
| `Uangnya sudah dipastikan diterima` | 409 | `purchase-order` | Supplier menjawab dua kali, atau sudah dikonfirmasi otomatis | Tidak perlu apa-apa; kalau uangnya belum masuk, hubungi pembeli |
| `Bonus {barang} yang belum dibagikan tinggal {jumlah} {satuan}` | 409 | `purchase-order` | Bonusnya sudah dibagikan ke customer lain, atau belum datang semua | Kurangi jumlahnya, atau tarik dari customer lain |
| `Potongan yang belum dibagikan tinggal Rp{jumlah}` | 409 | `purchase-order` | Potongan PO sudah dibagikan sebagian | Kurangi nominalnya |
| `{nomor SO} sudah lunas atau ditutup. Berikan potongannya ke customer, supaya dipakai di SO berikutnya` | 409 | `purchase-order` | Tagihannya sudah tidak ada | Pilih **Customer** saat membagikan |
| `Bonus ini sudah masuk surat jalan atau return {nomor SO}, jadi tidak bisa ditarik` | 409 | `purchase-order` | Barangnya sudah dikirim | Batalkan DO-nya dulu kalau belum sampai |
| `Bonus untuk customer ini baru saja berubah. Muat ulang lalu periksa lagi` | 409 | `sales-order` | Jatahnya baru dipakai atau ditarik orang lain | Muat ulang |
| `Potongannya lebih besar dari harga pesanannya. Simpan untuk SO berikutnya` | 409 | `sales-order` | Potongan yang disimpan melebihi total SO | Hilangkan centang potongannya |
| `PO ini sudah disetujui` | 409 | `purchase-order` | Supplier menekan Saya Setuju dua kali | Tidak perlu apa-apa, dokumen resminya bisa diunduh |
| `PO ini sudah dibayar` | 409 | `purchase-order` | Sudah dibayar orang lain | Muat ulang |
| `Supplier ini sudah punya Purchase Order. Nonaktifkan saja supaya tidak bisa dipesan lagi` | 409 | `supplier-kelola` | Supplier dihapus padahal punya PO | Nonaktifkan |
| `Pengeluaran ini tercatat dari Purchase Order, jadi tidak bisa dihapus` | 409 | `pengeluaran-pembelian` | Dicatat otomatis dari PO | Urus lewat PO-nya |
| `Stok {barang} dari PO ini di Inventory tinggal {jumlah} {satuan}` | 409 | `return-pembelian` | Sebagian barangnya sudah terpakai | Kurangi jumlah yang dikembalikan |
| `Nomor rekening harus 5 sampai 30 digit angka` | 400 | `cabang-kelola` | Nomor rekening salah ketik | Isi angkanya saja |
| `QRIS maksimal Rp10.000.000. Pilih bank atau metode lain` | 400 | `transaksi-kasir`, `menu-pelanggan`, `sales-order` | Total di atas batas metode Midtrans itu | Pilih metode lain |
| `Rentang tanggal terlalu panjang` | 400 | `transaksi-kasir`, `bantuan-masukan` | Periode lebih dari 90 hari | Pilih periode lebih pendek |
| `Data baru saja diperbarui, coba lagi beberapa menit lagi` | 429 | `pemasaran-audiens` | Tombol Perbarui diklik lagi dalam 5 menit | Tunggu 5 menit |
| `Data audiens platform ini belum bisa dibaca Luma` | 400 | `pemasaran-audiens` | Akun TikTok atau platform lain | Hanya Instagram dan Facebook |
| `Akun ini perlu dihubungkan dulu di menu Akun Sosial Media` | 400 | `pemasaran-audiens` | Akun manual, nonaktif, atau token habis | Hubungkan ulang dengan cara tayang otomatis |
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
