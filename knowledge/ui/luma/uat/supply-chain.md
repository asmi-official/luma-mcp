# Supply Chain: Produksi, Purchase Order, Hutang Piutang, Debit & Credit Note, dan Supplier — Luma CRM

Grup **Supply Chain** di sidebar berisi **Sales Order**, **Produksi**, **Purchase Order**, **Return**, **Hutang Piutang**, **Debit & Credit Note**, dan **Supplier**. **Sales Order** dan **Produksi** hanya
tampil untuk cabang berjenis usaha **Supply Chain** atau **Keduanya**; saat **Semua Cabang** dipilih, cukup satu cabang yang berjenis itu. Menu lainnya tampil
untuk semua jenis usaha. Jenis usaha diatur di menu **Cabang**.
Halaman **Sales Order** dan **Return** dijelaskan di area transaksi.md.

## Produksi (`/produksi`)

"Olah bahan jadi produk siap kirim." Pencarian "Cari nomor, produk, atau nama..."; saring status. Kolom: No. Produksi, Produk, Rencana, Hasil Jadi,
Dikerjakan Oleh, Status (**Dikerjakan**, **Selesai**, **Dibatalkan**).

**Buat Produksi**: **Produk**, **Jumlah yang dibuat**, **Dikerjakan oleh**, dan **Bahan yang dipakai** yang dihitung sendiri, lalu **Mulai Produksi**.
Detailnya menampilkan **Biaya bahan**, **Modal per 1 ...** setelah selesai, dan rata-rata modal stoknya.
Kalau bahannya kurang, tombolnya menjadi **Buat PO untuk yang kurang**, yang membuka form PO dengan barang dan jumlahnya sudah terisi.

| Tombol | API |
|---|---|
| Daftar | `GET /api/productions` |
| (otomatis menghitung bahan) | `GET /api/productions/materials` |
| **Mulai Produksi** | `POST /api/productions` |
| Detail (klik nomor produksi) | `GET /api/productions/{id}` |
| **Produksi Selesai**, lalu **Simpan, Selesai** | `POST /api/productions/{id}/finish` |
| **Batalkan Produksi** (wajib alasan) | `POST /api/productions/{id}/cancel` |

Detail aturan: `luma-backend-projek/usecase/produksi`.

## Purchase Order (`/purchase-order`)

"Pesan bahan ke supplier sampai barangnya masuk stok." Tab **Berjalan** dan **History**; pencarian "Cari nomor PO, supplier, atau barang..."; saring
status dan cabang. Kolom: No. PO, Supplier, Barang, Total, Dibutuhkan, Status Barang (**Menunggu Supplier**, **Supplier Minta Diubah**, **Resmi, Menunggu Barang**, **Datang Sebagian**, **Barang Lengkap**,
**Selesai**, **Dibatalkan**), Pembayaran (**Belum Dibayar**, **DP Belum Dibayar**, **Tempo**, **Sisa Rp...**, **Telat Rp...**, **Dibayar, Menunggu Dicek**, **Uang Belum Diterima**, **Lunas**).

**Terima Barang**: **Jumlah datang** tiap barang (karton dan satuan kecil kalau dipesan per karton), **Ada yang ditolak?** (jumlah, alasan, dan foto), pilihan **Dikembalikan** / **Bonus gratis** kalau datang
lebih, **Foto surat jalan supplier**, dan **Diterima oleh**. PO yang sudah lengkap tidak punya tombol ini lagi.

**Buat PO**: **Supplier**, **Dikirim ke**, **Tanggal Dibutuhkan**, **Barang** (pilih yang pernah dibeli, atau **Bahan Baru**), jumlah, harga,
**Ada Bonus atau Potongan?** (**Barang gratis**, **Bonus Barang Baru**, **Potongan harga**), **Satuan Besar** kalau dibeli per karton (**Dibeli per**, **Isi per karton**, **Harga per karton**, **Yang akan datang**),
**Cara Bayar** (**Lunas**, **DP**, **Tempo**) dengan **Jadwal bayar**-nya, dan **Catatan** (boleh kosong), lalu **Terbitkan dan Kirim WA**.

**Bonus dari supplier** di detail PO: jumlah **Bonus yang datang** atau **Potongan dari supplier**, **Sudah dibagikan**, **Belum dibagikan**, daftar **Sudah dibagikan ke** per customer, dan tombol
**Bagikan ke Customer** / **Bagikan Lagi** (form **Bagikan Bonus**: **Berikan ke** **Sales Order** atau **Customer**), **Tarik**, dan **Unduh Laporan Bonus**.

| Tombol | API |
|---|---|
| Daftar | `GET /api/purchase-orders` |
| **Terbitkan dan Kirim WA** | `POST /api/purchase-orders` |
| Detail (klik nomor PO) | `GET /api/purchase-orders/{id}` |
| **Unduh PDF** | `GET /api/purchase-orders/{id}/note` |
| **Kirim Ulang** | `POST /api/purchase-orders/{id}/note/send` |
| Ikon salin link PO untuk supplier | tanpa API |
| **Bagikan** | `POST /api/purchase-orders/{id}/shares` |
| **Tarik** | `POST /api/purchase-orders/{id}/shares/{shareId}/cancel` |
| **Unduh Laporan Bonus** | `GET /api/purchase-orders/{id}/bonus-report` |
| **Terima Barang** | `POST /api/purchase-orders/{id}/receipts` |
| **Bayar**, **Bayar DP**, atau **Bayar Sisa**, lalu simpan | `POST /api/purchase-orders/{id}/payment` |
| **Unduh Dokumen** bukti pembayaran | `GET /api/purchase-orders/{id}/payments/{paymentId}/document` |
| **Kirim Ulang** bukti, atau **Tindak Lanjuti** lalu **Kirim Bukti Lagi** | `POST /api/purchase-orders/{id}/payments/{paymentId}/send` |
| **Tindak Lanjuti** lalu **Batalkan Pembayaran** (wajib alasan) | `POST /api/purchase-orders/{id}/payments/{paymentId}/cancel` |
| **Sisanya Tidak Dikirim** (wajib alasan) | `POST /api/purchase-orders/{id}/close` |
| **Batalkan PO** (wajib alasan) | `POST /api/purchase-orders/{id}/cancel` |
| **Buat Return** | `POST /api/purchase-returns` |

Kartu **Dokumen resmi** di detail PO menunjukkan pembeli dan supplier sudah memegang dokumennya atau belum.

**Halaman supplier** (`/pesanan-supplier/{id}`, tanpa login, dari link WhatsApp): isi PO, lalu **Saya Setuju** atau **Minta Diubah**. Sesudah
disetujui, supplier mengunduh dokumen resminya di halaman yang sama. Bonus yang sudah masuk SO tampil di **Bonus Anda sudah dibagikan** dengan **Unduh Laporan**.

**Halaman bukti bayar** (`/bukti-bayar/{id}`, tanpa login, dari link WhatsApp): nominal, return dan debit note yang memotongnya, rekening tujuan, bukti transfer, dan peringatan batas 3 hari, lalu
**Uang Sudah Diterima** atau **Belum Diterima**.

Detail aturan: `luma-backend-projek/usecase/purchase-order`.

## Hutang Piutang (`/hutang-piutang`)

Di cabang **Layanan & Penjualan** halaman langsung membuka **Hutang**. Tab **Piutang** tidak bisa ditekan dan tombol **Batas Hutang** tidak ada, karena piutang berasal dari Sales Order.

"Tagihan customer dan supplier yang belum lunas." Tab **Piutang** dan **Hutang**, masing-masing dengan total dan yang **Sudah telat**; pencarian nama atau nomor
pesanan. Kolom: Customer atau Supplier, nomor pesanan, Cabang, Sisa, Jatuh Tempo, Status (**Belum Dihitung**, **... Hari Lagi**, **Hari Ini**, **Telat ... Hari**,
**Bukti Perlu Dicek**, **Belum Dibayar**). Klik customer membuka batas hutang dan semua tagihannya; klik supplier membuka **Bayar Hutang**: rincian **Kenapa sisanya segini?**, debit note yang bisa memotongnya, dan pembayarannya.
Baris hutang diberi tanda kalau ada debit note yang perlu dicek atau belum dijawab supplier.

| Tombol | API |
|---|---|
| Tab **Piutang** | `GET /api/debts/receivables` |
| Tab **Hutang** | `GET /api/debts/payables` |
| Klik supplier (**Bayar Hutang**) | `GET /api/debts/payables/{id}` |
| **Setujui Potongan** | `POST /api/debit-notes/{id}/payments/{paymentId}/accept` |
| **Tidak Sesuai** (wajib alasan) | `POST /api/debit-notes/{id}/payments/{paymentId}/reject` |
| **Ingatkan Supplier** | `POST /api/debit-notes/{id}/send` |
| Klik customer | `GET /api/debts/customers/{phone}` |
| **Batas Hutang** | `GET /api/debts/customers` |
| **Ubah Batas Hutang**, lalu **Simpan** (hanya Owner) | `PUT /api/debts/customers/{phone}/credit` |
| **Ingatkan** | `POST /api/sales-orders/{id}/invoice` |
| **Beri Waktu**, lalu **Simpan dan Kabari** (hanya Owner) | `PUT /api/sales-orders/{id}/due-date` |
| **Tidak Bisa Ditagih** (hanya Owner, wajib alasan) | `POST /api/sales-orders/{id}/write-off` |

Detail aturan: `luma-backend-projek/usecase/hutang-piutang`.

## Debit & Credit Note (`/debit-credit-note`)

Tiga tab, dengan pencarian, saringan tipe, dan status:

- **Debit Note**: No. Debit Note, Tipe, Untuk, Supplier, Jumlah, Status (**Menunggu Supplier**, **Minta Diubah**, **Resmi, Belum Lunas**, **Cek Bukti**, **Menunggu Barang**,
  **Belum Lunas, Sebagian**, **Lunas**, **Dibatalkan**). Saringan status: **Menunggu Supplier**, **Perlu Dicek**, **Belum Lunas**, **Lunas**, **Dibatalkan**.
- **Credit Note** (potongan untuk customer, pencarian "Cari nomor, customer, atau SO...", tipe **Harga**, **Potongan**, **Biaya**): No. Credit Note, Tipe, Pesanan, Customer, Potongan,
  Status (**Menunggu Owner**, **Menunggu Customer**, **Customer Minta Diubah**, **Menunggu Transfer**, **Saldo Rp ...**, **Saldo Terpakai**, **Selesai**, **Dibatalkan**).
  Saringan status: **Menunggu**, **Jadi Saldo**, **Menunggu Transfer**, **Selesai**, **Dibatalkan**.
- **Kesepakatan**: Kesepakatan, Tipe, Supplier, Sampai, **Bisa Ditagih**, Status, dan **Tagih**. Saringan status: **Belum Resmi**, **Berlaku**, **Selesai**.

**Cara membuat**: tekan **Buat** ("Mau buat apa?"), lalu pilih:
1. **Potongan untuk customer**: **Credit Note**, lalu alasannya (**Harga di invoice kemahalan**, **Potongan menyusul**, **Biaya yang ditalangi customer**), SO-nya,
   dan potongannya. Kalau lebih dari sisa tagihan, pilih **Simpan jadi Saldo** atau **Transfer ke customer**. Lalu **Kirim ke Customer** (karyawan: **Minta Izin Owner**).
2. **Kesepakatan baru, disetujui supplier dulu**: **Promo atau Bonus**, **Harga**, atau **Biaya**. Semuanya dikirim ke supplier untuk disetujui.
3. **Tagih ke supplier**: **Debit Note**, lalu alasannya: **Promo atau Bonus** (pilih promo dan SO), **Salah Harga** (pilih PO dan harga yang benar), atau **Biaya Pengganti** (**Untuk PO** dan **Ambil dari Pengeluaran**).

Di cabang **Layanan & Penjualan**, **Credit Note** dan **Promo atau Bonus** tidak bisa ditekan karena butuh Sales Order.
Promo supplier dan debit note promo memunculkan peringatan kuning **Harganya sudah dipotong di PO** kalau barangnya sudah punya harga sepakat dengan supplier itu.

| Tombol | API |
|---|---|
| Tab **Debit Note**, detail | `GET /api/debit-notes`, `GET /api/debit-notes/{id}` |
| Tab **Credit Note**, detail | `GET /api/credit-notes`, `GET /api/credit-notes/{id}` |
| Credit note: pilih SO | `GET /api/credit-notes/order-choices` |
| **Kirim ke Customer**, **Minta Izin Owner** | `POST /api/credit-notes` |
| Credit note: **Ubah**, **Ubah dan Kirim Lagi** | `PUT /api/credit-notes/{id}` |
| Credit note: **Izinkan & Kirim** (hanya Owner) | `POST /api/credit-notes/{id}/allow` |
| Credit note: **Catat Transfer** (wajib bukti) | `POST /api/credit-notes/{id}/transfer` |
| Credit note: **Kirim Ulang**, **Unduh PDF**, **Batalkan** | `POST /api/credit-notes/{id}/send`, `GET /api/credit-notes/{id}/pdf`, `POST /api/credit-notes/{id}/cancel` |
| Peringatan **Harganya sudah dipotong di PO** | `GET /api/supplier-agreements/price-overlap` |
| Tab **Kesepakatan** | `GET /api/agreements` |
| **Kirim Debit Note** | `POST /api/debit-notes` |
| **Kirim Lagi** | `PUT /api/debit-notes/{id}` |
| **Unduh PDF** | `GET /api/debit-notes/{id}/pdf` |
| **Kirim Ulang** | `POST /api/debit-notes/{id}/send` |
| **Setuju, Lunas** atau **Terima ...** | `POST /api/debit-notes/{id}/payments/{paymentId}/accept` |
| **Tidak Sesuai** (wajib alasan) | `POST /api/debit-notes/{id}/payments/{paymentId}/reject` |
| **Batalkan Klaim** (wajib alasan) | `POST /api/debit-notes/{id}/cancel` |
| Kesepakatan harga atau biaya: kirim, ubah | `POST /api/supplier-agreements`, `PUT /api/supplier-agreements/{id}` |
| **Hentikan Kesepakatan** atau **Batalkan Kesepakatan** (wajib alasan) | `POST /api/supplier-agreements/{id}/stop` |
| Promo: detail, **Terbitkan ke Supplier**, **Ubah** | `GET /api/trade-promos/{id}`, `POST /api/trade-promos`, `PUT /api/trade-promos/{id}` |
| Promo: cari **Barang gratisnya** di Inventory | `GET /api/trade-promos/materials` |
| Promo: **Izinkan** (hanya Owner) | `POST /api/trade-promos/{id}/allow` |
| **Hentikan Promo** atau **Batalkan Promo** (wajib alasan) | `POST /api/trade-promos/{id}/stop` |
| Promo: **Kirim Ulang** | `POST /api/trade-promos/{id}/send` |
| **Unduh Surat Promo**, **Laporan** | `GET /api/trade-promos/{id}/letter`, `GET /api/trade-promos/{id}/report` |

**Halaman supplier**, tanpa login, dari link WhatsApp:
- `/klaim-supplier/{id}`: isi debit note dan buktinya, **Saya Setuju** atau **Minta Diubah**, lalu **Diganti dengan apa?** (**Ganti Barang**, **Transfer**, **Potong Tagihan**) dan **Kirim Bukti**.
- `/credit-note/{id}` (untuk customer): isi potongan dan sisa tagihan sesudahnya, **Saya Setuju** (beserta rekening kalau ada yang ditransfer) atau **Minta Diubah**.
- `/kesepakatan-supplier/{id}`: isi kesepakatan harga atau biaya, **Saya Setuju** atau **Minta Diubah**.
- `/promo-supplier/{id}`: isi promo, **Saya Setuju** atau **Minta Diubah**, lalu daftar pemakaiannya dan **Hentikan Promo**.

Detail aturan: `luma-backend-projek/usecase/credit-note`, `luma-backend-projek/usecase/debit-note`, `luma-backend-projek/usecase/kesepakatan-supplier`, `luma-backend-projek/usecase/promo-supplier`.

## Supplier (`/data-master/supplier`)

"Simpan kontak dan rekening tempat kamu membeli bahan." Milik satu cabang. Kolom **Nama Supplier**, **Penanggung Jawab** (nama, nomor WhatsApp, email),
**Rekening**, **Alamat**, **Status** (**Aktif** / **Nonaktif**); pencarian "Cari supplier..." dan saringan **Semua Status**. Klik nama supplier untuk mengubahnya.

**Cara menambah**: klik **Tambah Supplier**, isi **Nama Supplier**, **Nama Penanggung Jawab**, **Nomor WhatsApp**, **Email (opsional)**, **Alamat**, lalu **Rekening Bank**
(**Nama Bank**, **Nomor Rekening**, **Atas Nama**), klik **Simpan**. Semua wajib kecuali email. **Supplier Aktif** dimatikan kalau
supplier sudah tidak dipakai; datanya tetap tersimpan.

| Tombol | API |
|---|---|
| Daftar dan pencarian | `GET /api/suppliers` |
| **Tambah Supplier** | `POST /api/suppliers` |
| **Ubah**, **Nonaktifkan**, **Aktifkan** | `PUT /api/suppliers/{id}` |
| **Hapus** | `DELETE /api/suppliers/{id}` |
| **Chat WhatsApp** | membuka WhatsApp, tanpa API |

Detail: `luma-backend-projek/usecase/supplier-kelola`.

```relasi
Produksi | membuka | /produksi
Produksi | memanggil | GET /api/productions
Produksi — tombol Mulai Produksi | memanggil | POST /api/productions
Produksi — tombol Simpan, Selesai | memanggil | POST /api/productions/{id}/finish
Purchase Order | membuka | /purchase-order
Purchase Order | memanggil | GET /api/purchase-orders
Purchase Order — tombol Terbitkan dan Kirim WA | memanggil | POST /api/purchase-orders
Halaman supplier — tombol Saya Setuju | memanggil | POST /api/supplier-orders/{id}/approve
Purchase Order — tombol Terima Barang | memanggil | POST /api/purchase-orders/{id}/receipts
Purchase Order — tombol Bagikan | memanggil | POST /api/purchase-orders/{id}/shares
Purchase Order — tombol Bayar | memanggil | POST /api/purchase-orders/{id}/payment
Hutang Piutang | membuka | /hutang-piutang
Hutang Piutang | memanggil | GET /api/debts/receivables
Hutang Piutang — tombol Ubah Batas Hutang | memanggil | PUT /api/debts/customers/{phone}/credit
Hutang Piutang — tombol Beri Waktu | memanggil | PUT /api/sales-orders/{id}/due-date
Debit & Credit Note | membuka | /debit-credit-note
Debit & Credit Note | memanggil | GET /api/agreements
Debit & Credit Note | memanggil | GET /api/credit-notes
Hutang Piutang — tombol Setujui Potongan | memanggil | POST /api/debit-notes/{id}/payments/{paymentId}/accept
Halaman kesepakatan supplier — tombol Saya Setuju | memanggil | POST /api/public-supplier-agreements/{id}/approve
Halaman promo supplier — tombol Saya Setuju | memanggil | POST /api/supplier-promos/{id}/approve
Debit & Credit Note — tombol Setuju | memanggil | POST /api/debit-notes/{id}/payments/{paymentId}/accept
Halaman klaim supplier — tombol Saya Setuju | memanggil | POST /api/supplier-debit-notes/{id}/approve
Halaman bukti bayar — tombol Uang Sudah Diterima | memanggil | POST /api/supplier-payments/{id}/received
Supplier — tombol Tambah Supplier | memanggil | POST /api/suppliers
```
