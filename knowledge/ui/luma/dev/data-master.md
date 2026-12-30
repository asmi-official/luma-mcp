# Data Master: Kategori, Role Pengguna, Metode Pembayaran, Event Promo, Promo & Kesepakatan — Luma CRM

## Kategori (`/data-master/kategori`)

"Kelola kategori produk & layanan untuk katalog bisnis Anda." Kategori milik satu cabang. Kartu ringkas **Total Kategori**, **Kategori Aktif**,
**Item Terkategori**; kartu per kategori. **Tambah Kategori**: nama (contoh "Kopi"), deskripsi, ikon, warna, status.

**Salin ke Cabang** (di HP: ikon salin di sebelah tombol tambah), atau **Salin ke Cabang Lain** di menu aksi satu kategori:
pilih **Semua kategori** / **Pilih kategori**, centang **Ke cabang** (bisa dicari), pilih **Perbarui** atau **Lewati** untuk yang
sudah ada, klik **Salin Kategori**. Form langsung tertutup; persennya terlihat di atas daftar dan hasilnya masuk ke notifikasi.

| Tombol | API |
|---|---|
| Daftar (filter `type_param = CATEGORY_OWNER` dan `owner_id`) | `GET /api/flex-params` |
| **Tambah Kategori** | `POST /api/flex-params` |
| **Salin Kategori** | `POST /api/flex-params/categories/copy` |
| Persen salinan yang berjalan | `GET /api/copy-jobs/running` |
| Ubah | `PUT /api/flex-params/{id}` |
| Hapus | `DELETE /api/flex-params/{id}` |

Detail: `luma-backend-projek/usecase/master-flex-params`, `luma-backend-projek/usecase/kategori-salin-cabang`.

## Role Pengguna (`/data-master/role-pengguna`)

"Atur peran dan hak akses setiap anggota tim Anda." Hanya Owner yang bisa mengubah. Kartu **Total Role**, **Total Pengguna**, **Akses Penuh**; kartu per
role dengan tingkat akses (Akses Dasar / Menengah / Tinggi / Penuh).

**Cara membuat role**
1. Klik **Tambah Role**, isi nama (contoh "manager") dan tanggung jawab, pilih ikon dan warna.
2. Centang menu yang boleh dipakai role ini (menu induk ikut membuka submenunya). Karyawan hanya melihat menu itu. Simpan.
3. Pakai role ini saat menambah karyawan atau pengelola cabang.

| Tombol | API |
|---|---|
| Daftar | `GET /api/role-menu-permissions` |
| **Tambah Role** | `POST /api/role-menu-permissions` |
| Ubah | `PUT /api/role-menu-permissions/{flex_param_role_id}` |
| Hapus | `DELETE /api/role-menu-permissions/{flex_param_role_id}` |
| Detail akses role | `GET /api/role-menu-permissions/detail?role_name=` |

Detail: `luma-backend-projek/usecase/role-pengguna`.

## Metode Pembayaran (`/data-master/metode-pembayaran`)

"Aktifkan metode pembayaran dan atur biaya transaksinya". Kartu **Total Metode**, **Metode Aktif**, **Metode Nonaktif**;
pencarian "Cari nama metode...".

**Kasir** hanya memakai **Tunai** dan **QRIS**.

**Cara mengaktifkan QRIS**
1. (Owner) Di **Koneksi Midtrans** klik **Hubungkan** pada kartu **Sandbox** (tes) atau **Production** (pembayaran asli); credential
   lama: **Perbarui**. Ikuti panduan: Login ke Midtrans, pastikan environment-nya sama, Settings → Access Keys, salin Merchant ID, Client Key, Server Key ke form, simpan.
2. Klik **Tambah Metode**, pilih jenis metode, lalu nyalakan toggle-nya.
3. Kartu bertanda **Dipakai** adalah mode yang berlaku. Ganti dengan **Pakai Mode Ini**, lalu **Ya, Pakai**.
4. Tunai bisa langsung dinyalakan tanpa Midtrans.
5. (Owner) **Struk WhatsApp Otomatis**: **Hubungkan**, lalu ketik kodenya di **Perangkat Tertaut** WhatsApp. **Putuskan** untuk berhenti.

| Tombol | API |
|---|---|
| Daftar | `GET /api/payment-methods` |
| **Tambah Metode** | `POST /api/payment-methods` |
| Toggle aktif | `PUT /api/payment-methods/{id}` |
| Status Midtrans | `GET /api/payment-gateway` |
| **Pakai Mode Ini** | `PUT /api/payment-gateway/active` |
| **Hubungkan** | `POST /api/payment-gateway` |
| **Simpan Perubahan** credential | `PUT /api/payment-gateway` |
| Status WhatsApp | `GET /api/whatsapp` |
| **Hubungkan** WhatsApp, **Minta Kode Baru** | `POST /api/whatsapp/link` |
| **Putuskan** WhatsApp | `DELETE /api/whatsapp` |

Detail: `luma-backend-projek/usecase/metode-pembayaran`, `luma-backend-projek/usecase/midtrans-hubungkan`,
`luma-backend-projek/usecase/whatsapp-invoice`.

## Event Promo (`/data-master/event-promo`)

Judul "Promo & Event": "Buat dan kelola promo, voucher, serta kampanye diskon". Pencarian "Cari nama promo....",
ringkasan per status.

**Cara membuat promo**
1. **Tambah Promo** → `/data-master/event-promo/create`.
2. **Informasi Promo**: Nama Promo, Deskripsi. **Aturan Promo**: Jenis Promo (Diskon / Harga Spesial) dan Nilai.
3. **Periode Promo**: Tanggal Mulai (tidak boleh sebelum hari ini), Tanggal Berakhir, opsional Jam Mulai/Jam Berakhir.
4. **Produk yang Dipromosikan**: pilih minimal satu produk. Simpan.
5. Harga promo dipakai otomatis di **Kasir**. Tanggal dan jam memakai WIB.
6. Status diperbarui otomatis tiap 5 menit (Terjadwal → Aktif → Selesai).

| Tombol | API |
|---|---|
| Daftar | `GET /api/promos` |
| **Tambah Promo** (simpan) | `POST /api/promos` |
| Ubah / ubah status | `PUT /api/promos/{id}` |
| Detail | `GET /api/promos/{id}` |
| Hapus | `DELETE /api/promos/{id}` |

Detail: `luma-backend-projek/usecase/promo-kelola`.

## Promo & Kesepakatan (`/data-master/promo-kesepakatan`)

"Promo dan bonus untuk Sales Order, dasar untuk debit note." Tab **Berlaku**, **Belum Resmi**, **History**; pencarian "Cari nama, nomor, atau supplier...".
Isi daftar: nama dan nomor promo, **Ditanggung**, **Untuk customer**, **Berlaku**, **Sisa limit**, dan status (**Draf**, **Menunggu Owner**, **Menunggu Supplier**,
**Minta Diubah**, **Resmi** atau **Aktif**, **Dihentikan**, **Dibatalkan**).

Detailnya menampilkan limit yang terpakai, SO yang memakainya beserta bisa diklaim atau belum, dan **Persetujuan** kedua pihak.

| Tombol | API |
|---|---|
| Daftar, detail | `GET /api/trade-promos`, `GET /api/trade-promos/{id}` |
| **Buat Promo**, lalu **Terbitkan ke Supplier** | `POST /api/trade-promos` |
| **Ubah** | `PUT /api/trade-promos/{id}` |
| **Izinkan** (hanya Owner) | `POST /api/trade-promos/{id}/allow` |
| **Hentikan Promo** atau **Batalkan Promo** (wajib alasan) | `POST /api/trade-promos/{id}/stop` |
| **Kirim Ulang** | `POST /api/trade-promos/{id}/send` |
| **Unduh Surat Promo**, **Laporan** | `GET /api/trade-promos/{id}/letter`, `GET /api/trade-promos/{id}/report` |
| **Buat Klaim** | `POST /api/debit-notes` |

**Halaman supplier** (`/promo-supplier/{id}`, tanpa login, dari link WhatsApp): isi promo, **Saya Setuju** atau **Minta Diubah**, lalu daftar pemakaiannya dan **Hentikan Promo**.

Detail: `luma-backend-projek/usecase/promo-supplier`.

```relasi
Kategori — tombol Tambah Kategori | memanggil | POST /api/flex-params
Kategori — tombol Salin Kategori | memanggil | POST /api/flex-params/categories/copy
Role Pengguna — tombol Tambah Role | memanggil | POST /api/role-menu-permissions
Metode Pembayaran — tombol Tambah Metode | memanggil | POST /api/payment-methods
Metode Pembayaran — tombol Hubungkan Sekarang | memanggil | POST /api/payment-gateway
Event Promo — tombol Tambah Promo | memanggil | POST /api/promos
Event Promo | memanggil | PUT /api/promos/{id}
Event Promo | membuka | /data-master/event-promo/create
Promo & Kesepakatan | membuka | /data-master/promo-kesepakatan
Promo & Kesepakatan — tombol Terbitkan ke Supplier | memanggil | POST /api/trade-promos
Halaman promo supplier — tombol Saya Setuju | memanggil | POST /api/supplier-promos/{id}/approve
```
