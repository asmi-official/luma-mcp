# Bisnis: Dashboard, Produk, Inventory & GR, Pengeluaran — Luma CRM

## Dashboard (`/dashboard`)

Halaman awal setelah login. Angkanya diambil dari transaksi Lunas usaha Anda, mengikuti cabang yang dipilih di kotak **Bisnis** dan
periode di kanan atas: Hari Ini, 7 Hari Terakhir, 30 Hari Terakhir, 3 Bulan Terakhir, 6 Bulan Terakhir, Tahun Ini, atau
Rentang Tanggal. Angka tampil untuk Owner dan karyawan yang punya menu **Cabang**; karyawan lain hanya melihat sapaan.

- **Mulai di sini** (hanya Owner, sampai ada transaksi pertama): empat langkah untuk usaha baru, yaitu menyalakan pembayaran Tunai,
  membuat kategori, menambah produk, dan mencoba jualan. Langkah yang sudah selesai tercentang sendiri. Tanda silang
  menyembunyikannya di browser itu; langkahnya tetap ada di **Panduan**.
- **Penjualan**, **Estimasi Laba**, **Transaksi**, **Rata-rata Transaksi**, masing-masing dibanding periode sebelumnya.
  Estimasi laba = harga jual dikurangi harga modal, belum dikurangi biaya lain.
- **Barang keluar, belum dibayar**: tampil kalau ada Sales Order yang barangnya sudah dikirim tetapi belum lunas. **Lihat Piutang** membuka menu Hutang Piutang.
- **Tren Penjualan** dan **Jam Tersibuk**.
- **Insight dari Luma**: ditulis AI dari angka di atas, bisa makan waktu 1 sampai 2 menit. **Lihat Analisis Lengkap** membuka
  hasil lengkap dan rekomendasinya.
- **Produk / Layanan Terlaris**: **Lihat Semua** membuka daftar dengan pencarian, kategori, dan urutan. Klik produk untuk detailnya.
- **Peluang Bisnis**: Potensi Bundling, Produk Berkembang, Optimalkan Jam Sepi. Temuannya dihitung dari
  transaksi dan muncul bila datanya cukup; sarannya ditulis AI. Sebelum AI selesai, tampil saran bawaan. **Lihat Rekomendasi**
  membuka alasan dan langkahnya.
- **Perlu Perhatian**: stok 10 atau kurang, dan produk yang penjualannya turun.
- **Aktivitas Terbaru**: transaksi Lunas, pengeluaran, dan stok masuk.

Semua di atas ada di tab **Penjualan**. Tab **Supply Chain** (tombol di kanan atas, di samping periode) berisi keadaan per hari ini;
cabang Supply Chain langsung membuka tab ini:

- Kartu **Piutang**, **Pesanan Berjalan**, **Hutang**, **PO Belum Lengkap**. Cabang Layanan & Penjualan hanya melihat Hutang dan PO.
- **Perlu Ditindak**: yang paling mendesak di atas, lima pertama dan **Tampilkan ... lainnya**. Tombolnya (**Tagih**, **Bayar**,
  **Lihat PO**, **Produksi**, **Cek Bukti**, **Cek Foto**, **Jawab**, **Lihat DO**, **Cek**) membuka menu yang mengurusnya. Kosong:
  "Aman, tidak ada yang perlu ditindak sekarang".
- **Sedang Berjalan**: SO per tahap, produksi berjalan, PO Belum Datang dan Datang Sebagian, debit note belum diganti.
- **Uang Masuk dan Keluar** (cabang tanpa Sales Order: **Yang Harus Dibayar**): tagihan belum lunas menurut jatuh tempo, dengan
  **Kurang** bila yang harus dibayar lebih besar dari yang akan masuk.
- **Penjualan Sales Order**: SO lunas di periode yang dipilih di kartu itu, estimasi laba, dan **Customer terbesar**. Sudah termasuk di
  tab Penjualan.

| Bagian | API |
|---|---|
| Angka, grafik, produk, stok, aktivitas terbaru | `GET /api/dashboard` |
| Insight dari Luma | `GET /api/dashboard/insight` |
| Semua produk terlaris | `GET /api/dashboard/products` |
| Detail produk | `GET /api/dashboard/products/{id}` |
| Semua Aktivitas | `GET /api/dashboard/activities` |
| Tab Supply Chain | `GET /api/dashboard/supply` |

## Produk (`/product`)

"Kelola produk yang tersedia di bisnis Anda." Daftar dengan pencarian "Cari nama produk atau SKU....", filter, ringkasan
aktif/nonaktif, harga modal (**Otomatis** atau **Diketik**) beserta untung atau ruginya, menu aksi **Ubah Produk**, **Lihat Detail**, **Analitik Penjualan**, **Salin ke Cabang Lain**,
**Hapus Produk**. Produk milik satu cabang: pilih cabangnya di sidebar dulu.

**Cara menambah produk**
1. Klik **Tambah Produk** → `/product/create`.
2. **Informasi Dasar**: Nama Produk, kategori (dari menu **Kategori**), Satuan, Deskripsi Produk. SKU dibuat otomatis.
   Isian harga mengikuti **Jenis Usaha** cabang: di **Supply Chain** bagiannya **Harga & Minimal Order** (Harga Modal, Harga Partai, Minimal Order,
   Satuan, Lama Pengerjaan), dan di **Keduanya** ada tambahan **Pesanan Supply Chain** yang boleh kosong.
3. **Harga & Stok**: **Harga Modal (HPP)** (**Otomatis dari bahan** atau **Isi sendiri**), Harga Jual, dan **Cara Menyiapkan**: **Diproduksi dulu** (isi Stok Awal) atau **Dibuat saat dipesan** (tanpa stok; bahannya dari menu **Inventory & GR**). Mengubah stok produk yang punya bahan meminta **Alasan Koreksi Stok**.
   Di cabang **Supply Chain** dan **Keduanya** ada tombol **Satuan Besar** (contoh karton isi 24 botol), lalu pilihan **Usaha lain boleh membeli per** **Karton saja** atau **Karton atau botol** dengan **Harga per karton**.
4. **Foto Produk** (opsional) dan **Status Produk** (Aktif/Nonaktif). Simpan.

**Cara menghitung modal otomatis**
1. Isi **Total Belanja** bahannya di **Inventory & GR**. Barang dari **Purchase Order** sudah membawa harganya.
2. Produk lama: klik **Lihat** di **N produk bisa dihitung otomatis**, periksa modal lama dan barunya, lalu **Pakai untuk N Produk**. Atau buka **Ubah Produk** dan pilih **Otomatis dari bahan**.
3. **Biaya Lain** per satuan boleh diisi, contoh gas dan ongkos kerja.

**Cara menyalin produk ke cabang lain** (tombol ini muncul kalau cabangnya lebih dari satu)
1. Buka cabang asalnya, klik **Salin ke Cabang** (di HP: ikon salin di sebelah tombol tambah), atau **Salin ke Cabang Lain** di menu aksi satu produk.
2. **Produk yang disalin**: **Semua produk** atau **Pilih produk**.
3. **Ke cabang**: centang satu, beberapa, atau **Pilih semua cabang**. Mulai 6 cabang ada kotak **Cari cabang...** dan daftarnya bisa di-scroll.
4. **Produk yang sudah ada di sana**: **Perbarui** (nama, foto, kategori, satuan, dan deskripsi disamakan dengan cabang ini, stok tetap) atau **Lewati**.
5. **Harga produk yang sudah ada** (muncul bila **Perbarui**): **Harga cabang tetap** atau **Samakan harga**. Klik **Salin Produk**. Produk baru tersalin lengkap dengan harga dan stoknya. Produk yang kategorinya belum ada di cabang tujuan dilewati.
6. Form langsung tertutup. Persennya terlihat di atas daftar produk sampai 100%. **Lihat Detail**, di sana atau di notifikasi, membuka form ini lagi dengan hasilnya di atas, dan **Buka Kategori** bila ada yang dilewati.

| Tombol | API |
|---|---|
| Daftar / cari | `GET /api/products` |
| **Salin Produk** | `POST /api/products/copy` |
| Persen salinan yang berjalan | `GET /api/copy-jobs/running` |
| **Tambah Produk** (simpan) | `POST /api/products` (multipart, foto `photo`) |
| Ubah (simpan) | `PUT /api/products/{id}` |
| Detail | `GET /api/products/{id}` |
| Analitik Penjualan | `GET /api/products/{id}/sales-analytics` |
| (otomatis) produk yang modalnya bisa dihitung | `GET /api/products/auto-costs` |
| **Pakai untuk N Produk** | `POST /api/products/auto-costs` |
| Hapus | `DELETE /api/products/{id}` |

**Analitik Penjualan** satu produk, 30 hari terakhir: jumlah terjual, pendapatan sebelum pajak, perubahan dibanding 30 hari
sebelumnya, rata-rata terjual per hari (Senin sampai Minggu), dan peringkat di kategorinya. Hanya transaksi Lunas.

Detail aturan: `luma-backend-projek/usecase/produk-kelola` dan `luma-backend-projek/usecase/produk-salin-cabang`.

## Inventory & GR (`/inventory`)

"Catat belanjaan dan produk yang memakainya di setiap cabang." Pencarian "Cari nama barang...". Status **Baru**, **Dipakai**,
**Habis**.

**Cara mencatat belanja**
1. Klik **Tambah Stok Masuk**, pilih **Cabang**.
2. Isi **Nama Barang**, **Satuan**, **Jumlah**, dan **Total Belanja** (boleh kosong; angka di nota, untuk menghitung modal produk).
3. Pilih produk yang memakainya dan **Takaran** per satu produk; **Tambah Produk** untuk produk lain. Simpan.
4. Belanja barang yang sama lagi: menu aksi **Belanja Lagi**. Stok yang masuk duluan dipakai duluan, oleh **Produksi** atau produk **Dibuat saat dipesan** yang terjual.
5. **Lihat Detail** menampilkan semua produk pemakai, jumlah masuk, harga per satuan, dan urutan pakai. Barang dari PO menampilkan nomor PO-nya, dan nama, jumlah, serta harganya terkunci.

| Tombol | API |
|---|---|
| Daftar | `GET /api/inventories/batches` |
| **Tambah Stok Masuk** / **Belanja Lagi** (simpan) | `POST /api/inventories/batches` |
| **Ubah** (simpan) | `PUT /api/inventories/batches/{id}` |
| **Lihat Detail** | `GET /api/inventories/batches/{id}` |
| **Hapus** | `DELETE /api/inventories/batches/{id}` |

Detail aturan: `luma-backend-projek/usecase/inventori-stok-masuk`.

## Pengeluaran (`/pengeluaran`)

"Catat belanja barang dan biaya operasional perusahaan di setiap cabang." Filter periode (Bulan Ini, Bulan Lalu, 90 Hari
Terakhir, Semua periode), status (Draft, Selesai, Void), pencarian "Cari nomor pengeluaran, supplier, atau catatan...".

**Cara mencatat pengeluaran**
1. **Catat Pengeluaran**: Tanggal Belanja, Cabang, Supplier, catatan.
2. Tambah baris barang (nama barang, jumlah, satuan, harga). Total dihitung otomatis.
3. Unggah **Invoice** (foto struk/PDF) bila ada. Simpan.
4. Hanya pengeluaran **Draft** yang bisa diubah (**Edit Pengeluaran**).
5. **Export** mengunduh daftar sesuai filter.

Tanda **Pembelian Bahan**: tercatat otomatis dari **Purchase Order** dan tidak bisa diubah. Klik nomor PO di detailnya untuk membuka PO-nya. Nama barang yang mirip isi PO memunculkan **Mungkin sudah tercatat di Purchase Order**, juga di **Tambah Stok Masuk**. Total
bernilai minus adalah uang yang dikembalikan supplier.

| Tombol | API |
|---|---|
| Daftar | `GET /api/purchases` |
| Simpan baru / ubah | `POST /api/purchases`, `PUT /api/purchases/{id}` (multipart, file `attachment`) |
| Detail (**Lihat Detail**) | `GET /api/purchases/{id}` |

Detail aturan: `luma-backend-projek/usecase/pengeluaran-pembelian`.

```relasi
Produk — tombol Tambah Produk | memanggil | POST /api/products
Produk — tombol Salin Produk | memanggil | POST /api/products/copy
Produk | memanggil | PUT /api/products/{id}
Produk | memanggil | DELETE /api/products/{id}
Inventory — tombol Tambah Stok Masuk | memanggil | POST /api/inventories/batches
Pengeluaran | memanggil | POST /api/purchases
Pengeluaran | memanggil | PUT /api/purchases/{id}
Produk | membuka | /product/create
Dashboard | memanggil | GET /api/dashboard
Dashboard | memanggil | GET /api/dashboard/insight
Dashboard — tab Supply Chain | memanggil | GET /api/dashboard/supply
Dashboard | berarti | Ringkasan penjualan, laba, dan produk usaha dalam satu periode
```
