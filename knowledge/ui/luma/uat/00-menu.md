# Peta menu aplikasi web Luma CRM

Aplikasi web untuk Owner dan karyawan usaha (React + Vite, `luma-frondend-projek`). Semua halaman memanggil backend
`luma-backend-projek` lewat `/api/...` (`VITE_API_BASE_URL`, bawaan `/api`) dengan `Authorization: Bearer <access_token>`;
token disimpan di browser (`localStorage`) dan diperbarui otomatis lewat `/api/users/refresh-token` saat 401.

Masuk: `/login` (Email + Password, tombol **Masuk**) atau daftar di `/register` (tombol **Daftar Sekarang**). Halaman
yang butuh login dijaga `ProtectedRoute`; yang sudah login tidak bisa membuka login/register (`GuestRoute`).

**Aturan tampil menu:** Owner melihat semua menu. Karyawan hanya melihat menu yang dicentang di role-nya (**Role Pengguna**);
**Dashboard**, **Panduan**, dan **Bantuan & Feedback** selalu tampil. Membuka halaman lain menampilkan "Anda tidak punya akses ke menu ini".
Susunannya dari master `flex_params` `MENU_APP_LUMA` yang aktif; bila kosong, memakai susunan bawaan di bawah.

**Grup Supply Chain** tampil untuk semua jenis usaha, karena semua cabang bisa belanja ke supplier. Di cabang **Layanan & Penjualan** isinya **Purchase Order**,
**Return**, **Hutang Piutang**, **Debit & Credit Note**, dan **Supplier**. **Sales Order** dan **Produksi** hanya tampil untuk cabang **Supply Chain** atau **Keduanya** (diatur di menu
**Cabang**); saat **Semua Cabang** dipilih, cukup satu cabang yang berjenis itu.

**Pilihan cabang:** kotak **Bisnis** di sidebar memilih cabang yang sedang dibuka ("Cari cabang...") atau **Semua Cabang**. Produk,
Kategori, Supplier, Event Promo, Kasir, dan halaman Pemasaran memakai satu cabang, jadi meminta **Pilih Cabang** saat **Semua Cabang**
dipilih. Karyawan hanya melihat cabang yang diberikan kepadanya.

**Notifikasi:** tombol lonceng di kanan atas menampilkan angka yang belum dibaca. Klik untuk melihat kabar pembayaran, stok, promo,
konten tayang, salinan ke cabang, dan status laporan; klik **Lihat Detail** untuk membuka datanya. Detail: `luma-backend-projek/usecase/notifikasi`.

**Panduan halaman ini:** tombol tanda tanya di kanan atas, di sebelah lonceng, membuka panduan untuk menu yang sedang dibuka.

**Daftar:** di laptop dan tablet ada **Baris per halaman** (20/50/100) dan **Ke halaman**; di HP daftar bertambah sendiri saat
digulir.

## Menu sidebar

| Menu (label persis) | Induk | URL di browser | Area (file) | Permission | Ringkas |
|---|---|---|---|---|---|
| `Dashboard` | - | `/dashboard` | bisnis.md | login | Halaman awal: tab Penjualan (ringkasan usaha dan insight AI) dan tab Supply Chain (piutang, hutang, PO, yang perlu ditindak) |
| `Transaksi` | - | - | - | - | Grup |
| `Kasir` | `Transaksi` | `/kasir` | transaksi.md | menu Kasir di role | Menjual produk, bayar Tunai atau QRIS |
| `Order Customer` | `Transaksi` | `/order-customer` | transaksi.md | menu di role | Pesanan menu QR yang belum dikirim dan history-nya |
| `Riwayat Transaksi` | `Transaksi` | `/riwayat-transaksi` | transaksi.md | menu Kasir atau Riwayat Transaksi di role | Daftar transaksi, status bayar, cetak struk, export |
| `Supply Chain` | - | - | supply-chain.md | - | Grup; Sales Order dan Produksi hanya untuk cabang Supply Chain atau Keduanya |
| `Sales Order` | `Supply Chain` | `/sales-order` | transaksi.md | menu di role | Pesanan partai: terima, buat sendiri, cek bukti transfer, kirim dengan surat jalan (DO), dan daftar DO & POD |
| `Produksi` | `Supply Chain` | `/produksi` | supply-chain.md | menu di role | Olah bahan Inventory menjadi stok produk |
| `Purchase Order` | `Supply Chain` | `/purchase-order` | supply-chain.md | menu di role | Pesan bahan ke supplier, terima barang, dan bayar |
| `Return` | `Supply Chain` | `/return` | transaksi.md | menu di role | Barang rusak, atau pesanan lunas yang tidak bisa dipenuhi, dengan persetujuan customer atau supplier |
| `Hutang Piutang` | `Supply Chain` | `/hutang-piutang` | supply-chain.md | menu di role | Tagihan customer dan hutang ke supplier yang belum lunas, dan batas hutang |
| `Debit & Credit Note` | `Supply Chain` | `/debit-credit-note` | supply-chain.md | menu di role | Credit note untuk customer; promo, harga, dan biaya yang disepakati dengan supplier, dan tagihannya sampai lunas |
| `Supplier` | `Supply Chain` | `/data-master/supplier` | supply-chain.md | menu di role | Kontak dan rekening pemasok per cabang |
| `Bisnis` | - | - | - | - | Grup |
| `Produk` | `Bisnis` | `/product` | bisnis.md | menu di role | Katalog produk, SKU, harga, stok |
| `Inventory & GR` | `Bisnis` | `/inventory` | bisnis.md | menu di role | Stok masuk barang dan takaran produk per cabang. GR (Goods Receipt) = barang diterima. Di database dan role tersimpan sebagai `Inventory` |
| `Pengeluaran` | `Bisnis` | `/pengeluaran` | bisnis.md | menu di role | Belanja barang & biaya operasional |
| `Data Master` | `Bisnis` | - | data-master.md | membuka semua submenu | Submenu master |
| `Kategori` | `Data Master` | `/data-master/kategori` | data-master.md | menu di role | Kategori produk |
| `Role Pengguna` | `Data Master` | `/data-master/role-pengguna` | data-master.md | lihat: menu di role; ubah: Owner | Role dan akses menu |
| `Metode Pembayaran` | `Data Master` | `/data-master/metode-pembayaran` | data-master.md | menu di role; Midtrans hanya Owner | Tunai/QRIS/VA/E-Wallet dan koneksi Midtrans |
| `Event Promo` | `Data Master` | `/data-master/event-promo` | data-master.md | menu di role | Promo dan diskon produk |
| `Pemasaran` | `Bisnis` | - | pemasaran.md | - | Submenu pemasaran |
| `Brief & Aset` | `Pemasaran` | `/pemasaran/brief` | pemasaran.md | menu di role | Data brand untuk AI |
| `Pustaka Aset` | `Pemasaran` | `/pemasaran/pustaka-aset` | pemasaran.md | menu di role | Folder gambar/video referensi |
| `Konten` | `Pemasaran` | `/pemasaran/konten` | pemasaran.md | menu di role | Konten AI dan peninjauan |
| `Kategori Konten` | `Pemasaran` | `/pemasaran/kategori-konten` | pemasaran.md | menu di role | Gaya caption |
| `Jadwal Tayang` | `Pemasaran` | `/pemasaran/jadwal` | pemasaran.md | menu di role | Jadwal dan kalender tayang |
| `Audiens` | `Pemasaran` | `/pemasaran/audiens` | pemasaran.md | menu di role | Umur, gender, daerah audiens dan hasil konten |
| `Akun Sosial Media` | `Pemasaran` | `/pemasaran/akun-sosial-media` | pemasaran.md | lihat: menu di role; ubah: Owner | IG/FB/TikTok |
| `Analisis` | - | - | - | - | Grup |
| `Luma AI` | `Analisis` | - | luma-ai.md | - | Submenu AI |
| `AI Connect` | `Luma AI` | `/luma-ai/ai-connect` | luma-ai.md | Owner | Sambungan ke Middleware AI dan akun AI |
| `Chat AI` | `Luma AI` | `/luma-ai/chat` | luma-ai.md | Owner | Tanya jawab dengan AI tentang data usaha |
| `Luma MCP` | `Luma AI` | `/luma-ai/mcp` | luma-ai.md | Owner | Menyambungkan Claude, ChatGPT, Gemini milik Owner |
| `Pengelolaan` | - | - | pengelolaan.md | - | Grup |
| `Karyawan` | `Pengelolaan` | `/karyawan` | pengelolaan.md | menu di role | Karyawan dan akses login |
| `Cabang` | `Pengelolaan` | `/cabang` | pengelolaan.md | lihat: menu di role; ubah: Owner | Cabang dan pengelola cabang |
| `Panduan` | - | `/panduan` | bantuan.md | login | Cara memakai tiap menu, tanpa AI |
| `Bantuan & Feedback` | - | `/bantuan` | bantuan.md | login | Laporan dan masukan ke tim Luma |

Menu `Evaluasi` dan `Iklan` sudah punya tempat di urutan menu tetapi belum ada halamannya.

## Halaman lain

| URL | Halaman |
|---|---|
| `/login`, `/register` | Masuk dan daftar (area akun.md) |
| `/surat-jalan/{id}` | Surat jalan satu DO untuk customer, tanpa login (area transaksi.md) |
| `/bukti-bayar/{id}` | Supplier mengecek uang pembayaran PO, tanpa login (area supply-chain.md) |
| `/promo-supplier/{id}` | Supplier menyetujui promo dan melihat pemakaiannya, tanpa login (area supply-chain.md) |
| `/credit-note/{id}` | Customer menyetujui credit note, tanpa login (area supply-chain.md) |
| `/kesepakatan-supplier/{id}` | Supplier menyetujui kesepakatan harga atau biaya, tanpa login (area supply-chain.md) |
| `/klaim-supplier/{id}` | Supplier menyetujui debit note dan mengirim penggantinya, tanpa login (area supply-chain.md) |
| `/cek/{jenis}/{kode}` | Cek keaslian dokumen dari QR, tanpa login (area transaksi.md) |
| `/tagihan/{id}` | Tagihan satu Sales Order untuk customer, tanpa login (area transaksi.md) |
| `/toko/{id}` | Toko online partai satu supplier, tanpa login (area transaksi.md) |
| `/toko/keranjang`, `/toko/masuk`, `/toko/daftar` | Keranjang, masuk, dan daftar pembeli |
| `/toko`, `/toko/pesanan`, `/toko/pesanan/{id}`, `/toko/akun` | Beranda, pesanan, detail pesanan, dan akun pembeli |
| `/profil` | Profil sendiri dan tombol **Keluar**, dibuka dari ikon profil di kanan atas, untuk semua role (area akun.md) |
| `/product/create`, `/product/{id}/update` | Tambah/ubah produk |
| `/karyawan/create`, `/karyawan/{id}/update` | Tambah/ubah karyawan |
| `/cabang/create`, `/cabang/update/{id}`, `/cabang/detail/{id}`, `/cabang/detail/{id}/inventory` | Cabang |
| `/hubungkan-ai` | Izin aplikasi AI membaca data usaha (dibuka dari Claude/ChatGPT) |
| `/data-master/event-promo/create`, `/data-master/event-promo/{id}/update` | Tambah/ubah promo |

```relasi
Bisnis | berisi | Produk
Bisnis | berisi | Inventory
Bisnis | berisi | Pengeluaran
Bisnis | berisi | Pemasaran
Luma AI | berisi | Chat AI
Luma AI | berisi | Luma MCP
Menu aplikasi | diatur di | Role Pengguna
Data Master | berisi | Event Promo
Supply Chain | berisi | Supplier
Supply Chain | berisi | Purchase Order
Supply Chain | berisi | Hutang Piutang
Supply Chain | berisi | Debit & Credit Note
Pemasaran | berisi | Pustaka Aset
Pemasaran | berisi | Kategori Konten
Pengelolaan | berisi | Karyawan
Pengelolaan | berisi | Cabang
Transaksi | berisi | Kasir
Transaksi | berisi | Order Customer
Supply Chain | berisi | Sales Order
Supply Chain | berisi | Return
Transaksi | berisi | Riwayat Transaksi
```
