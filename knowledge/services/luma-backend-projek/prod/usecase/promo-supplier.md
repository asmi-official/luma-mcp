# Promo dan bonus Sales Order yang disetujui supplier — luma-backend-projek

## Ringkas

Promo di tab **Kesepakatan** menu **Debit & Credit Note** adalah promo untuk pesanan partai (`sales-order`): potongan uang atau barang gratis. Promo yang ditanggung supplier harus disetujui
supplier dulu, lalu pemakaiannya dilaporkan ke supplier dan ditagih lewat `debit-note`. Promo jualan eceran di Kasir tetap di **Event & Promo** (`promo-kelola`).

## Untuk user

**Menerbitkan promo**
1. Buka **Debit & Credit Note**, tekan **Buat**, pilih **Promo atau Bonus** (hanya untuk cabang yang memakai Sales Order), isi **Nama promo**, lalu **Siapa yang menanggung?**: **Supplier** atau **Kita sendiri**.
2. Pilih **Bentuk promo**:
   - **Potongan Uang**: barang yang ikut, **Persen** atau **Rupiah per barang**, dan minimal pembelian per SO.
   - **Barang Gratis**: setiap beli sekian gratis sekian, barang gratisnya, dan nilai penggantinya per barang kalau supplier mengganti dengan uang.
     Barang gratisnya boleh berbeda dari yang dibeli, dan dipilih dengan salah satu cara:
     - **Dari Produk**: stok produknya berkurang saat Delivery Order terbit.
     - **Dari Inventory**, misalnya botol kosong yang tidak dijual sendiri: stok bahannya berkurang saat Delivery Order terbit, dan bertambah saat supplier mengganti dengan barang.
     - Diketik lalu **Tambah “nama”** beserta **Satuannya**, bertanda **Tanpa stok**: tidak perlu ada di Inventory. Tetap tertulis di invoice, surat jalan, laporan supplier, dan debit note, tetapi stoknya tidak dihitung.
   Kalau barangnya sudah punya harga sepakat dengan supplier yang sama (`kesepakatan-supplier`), muncul peringatan kuning **Harganya sudah dipotong di PO**: potongannya bisa dobel. Hanya peringatan; promonya tetap bisa dibuat.
3. Isi **Mulai** dan **Sampai**. **Limit uang** atau **Limit barang gratis** boleh kosong. Promo supplier juga punya **Paling lambat diklaim**.
4. Pilih semua customer atau customer tertentu (dikenali dari nomor WhatsApp).
5. **Terbitkan ke Supplier**. Surat Promo dikirim ke WhatsApp supplier, statusnya **Menunggu Supplier**. **Simpan Draf** kalau belum siap.
6. Supplier membuka link-nya, isi nama, lalu **Saya Setuju** atau **Minta Diubah**. Setelah disetujui, statusnya **Resmi** dan bisa dipakai sesuai tanggalnya.

Promo yang ditanggung sendiri tidak dikirim ke supplier: buatan Owner langsung **Aktif**, buatan karyawan **Menunggu Owner** sampai Owner menekan **Izinkan**. Promo ini tidak bisa diklaim.

**Memakai promo**
- Di **Buat SO**, promo yang cocok dengan barang, jumlah, dan customer-nya muncul di **Promo yang cocok**. Satu SO memakai satu promo.
- Potongan uang tampil di invoice customer sebagai **Potongan promo**. Barang gratis menjadi baris seharga Rp 0, ikut dikirim lewat DO, dan memotong stok kecuali yang **Tanpa stok**.
- Limit berkurang saat SO dibuat dan kembali kalau SO-nya batal. Kalau limitnya tinggal sedikit, customer mendapat sebatas sisanya, atau Owner memilih menanggung selisihnya.
- Pesanan dari toko online memakai promo ini otomatis: satu promo per pesanan per cabang, yang paling hemat (`toko-online`). Promo untuk
  customer tertentu tidak tampil di toko; pakai lewat **Buat SO**.
- Pemakaian dari toko online berstatus **Belum diterima penjual** sampai SO-nya diterima, dan baru terlihat supplier sesudah itu.
  Limitnya sudah terpakai sejak pesanan dikirim, dan kembali kalau pesanannya ditolak.

**Yang dilihat supplier** (link yang sama, tanpa login)
- Nomor SO, nama customer, tanggal, jumlah yang dibeli, dan yang ditanggung supplier. Harga jual, nomor WhatsApp, dan alamat customer tidak ditampilkan.
- Kalau potongannya persen, supplier bisa menghitung sendiri harga jualnya. **Rupiah per barang** tidak.
- Isinya selalu terbaru. Ringkasannya dikirim ke WhatsApp supplier tiap Senin kalau ada pemakaian baru.

**Mengubah dan menghentikan**
- Selama belum resmi, isinya bisa diubah dan supplier menyetujui yang terakhir. Sesudah resmi terkunci: **Hentikan Promo**, lalu buat yang baru.
- Supplier juga bisa menghentikan promonya dari link. SO yang sudah memakainya tetap ditanggung dan bisa diklaim.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, detail | `GET /api/trade-promos`, `GET /api/trade-promos/{id}` | `trade-promos/service.ts` |
| **Terbitkan ke Supplier**, **Aktifkan Promo**, **Minta Izin Owner**, **Simpan Draf** | `POST /api/trade-promos` | `trade-promos/service.ts` |
| **Ubah** | `PUT /api/trade-promos/{id}` | `trade-promos/service.ts` |
| **Izinkan** (hanya Owner) | `POST /api/trade-promos/{id}/allow` | `trade-promos/service.ts` |
| **Hentikan Promo**, **Batalkan Promo** | `POST /api/trade-promos/{id}/stop` | `trade-promos/service.ts` |
| **Kirim Ulang** | `POST /api/trade-promos/{id}/send` | `trade-promos/whatsapp.ts` |
| **Unduh Surat Promo**, **Laporan** | `GET /api/trade-promos/{id}/letter`, `GET /api/trade-promos/{id}/report` | `trade-promos/document.ts` |
| Bahan Inventory untuk barang gratis | `GET /api/trade-promos/materials` | `trade-promos/goods.ts` |
| Promo yang cocok di form SO | `POST /api/sales-orders/promos` | `trade-promos/use.ts` |
| Halaman supplier, tanpa login | `GET /api/supplier-promos/{id}` | `trade-promos/public.ts` |
| **Saya Setuju**, tanpa login | `POST /api/supplier-promos/{id}/approve` | `trade-promos/public.ts` |
| **Minta Diubah**, tanpa login | `POST /api/supplier-promos/{id}/change-request` | `trade-promos/public.ts` |
| **Hentikan Promo** oleh supplier, tanpa login | `POST /api/supplier-promos/{id}/stop` | `trade-promos/public.ts` |

Butuh menu `Debit & Credit Note`. Daftarnya di layar memakai `GET /api/agreements` (`kesepakatan-supplier`), bersama kesepakatan harga dan biaya.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `funded_by`, `supplier_id` | Ya; supplier hanya untuk `supplier` | `supplier` atau `self`; supplier cabang itu yang aktif |
| `form`, `value` | Ya | `percent` (0,01 sampai 90), `amount` (rupiah per satuan), `goods` (rupiah pengganti per barang gratis) |
| `product_ids` | Ya | 1 sampai 50 barang; untuk `goods` hanya 1 |
| `min_quantity` | Tidak | jumlah minimal per SO, bawaannya 1 |
| `buy_quantity`, `free_quantity` | Ya, untuk `goods` | setiap beli sekian, gratis sekian |
| `free_product_id` atau `free_goods` | Salah satu, untuk `goods` | produk; atau `free_goods` berisi `source` `material` dan `name` (bahan Inventory), atau `source` `other`, `name`, dan `unit` (tanpa stok) |
| `budget` | Tidak | rupiah, atau jumlah barang gratis; kosong = tidak dibatasi |
| `starts_on`, `ends_on`, `claim_until` | Ya; `claim_until` hanya untuk `supplier` | tanggal; batas klaim tidak sebelum promo selesai |
| `customers` | Tidak | paling banyak 100; kosong = semua customer |
| `trade_promo_id`, `over_limit` | Tidak, di Buat SO | `over_limit`: `limit` (sebatas sisa) atau `self` (selisih ditanggung sendiri, hanya Owner) |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Persen di luar batas | `Potongan harus 0,01 sampai 90 persen` | 400 |
| 2 | Lebih dari satu barang untuk barang gratis | `Promo barang gratis hanya untuk 1 barang yang dibeli` | 400 |
| 3 | Tanggalnya salah | `Tanggal selesai tidak boleh sebelum tanggal mulai`, `Tanggal selesai tidak boleh sudah lewat`, `Batas klaim tidak boleh sebelum promo selesai` | 400 |
| 4 | Supplier nonaktif | `Supplier ini nonaktif. Aktifkan dulu di Data Supplier` | 400 |
| 5 | Mengubah promo yang sudah resmi | `Promo ini sudah resmi, jadi isinya terkunci. Hentikan lalu buat yang baru kalau ada yang berubah` | 409 |
| 6 | Dipakai sesudah selesai atau dihentikan | `Promo ini sudah tidak berlaku. Pilih promo lain, atau buat pesanannya tanpa promo` | 409 |
| 7 | Bukan untuk customer itu | `{promo} tidak berlaku untuk customer ini` | 409 |
| 8 | Jumlahnya belum cukup | `Syarat {promo} belum terpenuhi: minimal {jumlah} {satuan} {barang}` | 409 |
| 9 | Limitnya habis | `Limit {promo} sudah habis` | 409 |
| 10 | Potongannya sebesar harga barang atau lebih | `Potongan {promo} lebih besar dari harga barangnya` | 409 |
| 11 | Supplier menyetujui isi yang baru diganti | `Isinya baru saja diubah. Muat ulang halaman ini, lalu cek lagi` | 409 |
| 12 | Kirim Ulang saat WhatsApp belum terhubung | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 13 | Barang gratisnya bukan dari cabang itu | `Barang gratisnya tidak ada di cabang ini`, atau `Bahannya tidak ada di Inventory cabang ini` | 400 |
| 14 | Barang gratisnya sudah dihapus saat promo dipakai | `Barang gratis di {promo} sudah dihapus dari Inventory`, atau `... dari Produk` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `draft` | Draf | `proposed`, `active`, `waiting_owner`, atau `cancelled` |
| `waiting_owner` | Menunggu Owner | `active` atau `cancelled` |
| `proposed` | Menunggu Supplier | `active`, `revising`, atau `cancelled` |
| `revising` | Minta Diubah | `proposed` atau `cancelled` |
| `active` | Resmi (supplier) atau Aktif (ditanggung sendiri); **Masa promo selesai** sesudah tanggalnya lewat | `stopped` |
| `stopped`, `cancelled` | Dihentikan, Dibatalkan | — |

Di tab **Kesepakatan**, tipe **Promo** untuk potongan uang dan **Bonus** untuk barang gratis. Saringan statusnya **Belum Resmi**, **Berlaku**, dan **Selesai**.

## Kasus

- **Promo tidak muncul di Buat SO**: belum resmi, belum mulai, sudah selesai, barangnya tidak ikut, customer-nya tidak termasuk, atau cabangnya berbeda.
- **Supplier tidak menerima Surat Promo**: hubungkan WhatsApp usaha lalu **Kirim Ulang**, atau salin link-nya.
- **Untungnya turun**: yang ditanggung sendiri dan selisih yang ditanggung Owner tidak bisa diklaim ke supplier.

```relasi
Debit & Credit Note | berisi | Promo supplier
Promo supplier | membutuhkan | Supplier
Promo supplier | membutuhkan | Produk
Promo supplier | lalu | Sales Order
Promo supplier | lalu | Debit note
Promo supplier | membutuhkan | Persetujuan supplier
Promo supplier | memanggil | GET /api/trade-promos
```
