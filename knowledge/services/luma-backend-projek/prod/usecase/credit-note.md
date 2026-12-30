# Credit Note: potongan untuk customer sesudah SO disetujui — luma-backend-projek

## Ringkas

Menu **Debit & Credit Note**, tab **Credit Note**, memberi customer potongan untuk Sales Order yang invoice-nya sudah disetujui:
harga di invoice kemahalan, potongan yang dijanjikan tapi belum masuk invoice, atau biaya yang ditalangi customer.
Customer menyetujuinya lewat link WhatsApp. Sesudah itu potongannya memotong sisa tagihan SO, dan selebihnya menjadi **saldo**
untuk pesanan berikutnya atau **ditransfer** ke rekening customer. Credit note tidak mengubah stok; barang rusak atau kurang tetap lewat **Return** (`return-penjualan`).

## Untuk user

**Membuat credit note**
1. Tekan **Buat**, lalu **Credit Note** (di bagian **Potongan untuk customer**). Hanya cabang yang memakai Sales Order.
2. Pilih alasannya: **Harga di invoice kemahalan**, **Potongan menyusul**, atau **Biaya yang ditalangi customer**.
3. Pilih SO-nya. Yang bisa dipilih: SO yang sudah diterima, bukan pembayaran tes, belum dihapus tagihannya, dan disetujui customer
   (bayar penuh, atau DP/Tempo yang sudah ditekan **Saya Setuju**). SO yang credit note-nya sudah sebesar nilai SO tidak muncul.
4. Harga kemahalan: isi **Harga yang benar** per barang (harus lebih murah dari harga di invoice). Potongan atau biaya: isi **Potongan**.
   Lalu **Penjelasan untuk customer**.
5. Kalau potongannya lebih besar dari sisa tagihan, pilih **Uangnya diapakan?**: **Simpan jadi Saldo** atau **Transfer ke customer**.
6. **Kirim ke Customer**. Karyawan menekan **Minta Izin Owner**; Owner membuka notifikasinya lalu **Izinkan & Kirim**.

**Jawaban customer** (link WhatsApp, tanpa login)
- **Saya Setuju** dengan nama penyetuju. Kalau ada yang ditransfer, customer mengisi rekeningnya (bank, nomor, dan nama pemilik).
- **Minta Diubah** dengan alasannya. Penjual menekan **Ubah dan Kirim Lagi**.

**Sesudah customer setuju**

| Bagian | Yang berubah |
|---|---|
| Memotong tagihan | Sisa tagihan SO berkurang, sama seperti potongan return. Kalau sisanya jadi 0, SO langsung lunas |
| Saldo | Tersimpan untuk nomor WhatsApp customer itu di cabang yang sama. Muncul di **Buat SO** dan **Terima Pesanan** sebagai **Saldo customer**, sudah tercentang |
| Transfer | Status **Menunggu Transfer**. Penjual mentransfer sendiri ke rekening customer, lalu **Catat Transfer** dengan bukti. Luma tidak mengirim uang |

**Memakai saldo**
- Saldo dipotong sesudah promo dan diskon. Kalau saldo menutup seluruh pesanan, SO langsung lunas Rp 0 dan cara bayarnya penuh.
- SO yang dibatalkan mengembalikan saldonya. Invoice menulis **Saldo credit note** sebagai potongan.

**Laporan**: penjualan berkurang sebesar bagian yang memotong tagihan dan yang ditransfer, pada tanggal disetujui (atau tanggal SO lunas kalau lebih akhir).
Saldo baru mengurangi penjualan saat dipakai pesanan berikutnya. **Hutang Piutang** menulis **Sudah dipotong credit note** di tagihan SO-nya.

**Hal lain**
- Total credit note satu SO tidak boleh lebih dari nilai SO-nya. Return sesudahnya mengembalikan uang dengan harga yang sudah dipotong.
- Credit note bisa diubah atau dibatalkan selama belum disetujui customer.
- PDF credit note memuat QR **Cek Dokumen** (`cek-dokumen`) dan tertulis **USULAN, BELUM RESMI** sebelum disetujui.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, detail | `GET /api/credit-notes`, `GET /api/credit-notes/{id}` | `credit-notes/service.ts` |
| Pilihan SO | `GET /api/credit-notes/order-choices` | `credit-notes/choices.ts` |
| Saldo customer di Buat SO dan Terima Pesanan | `GET /api/credit-notes/balances` | `credit-notes/balance.ts` |
| **Kirim ke Customer**, **Minta Izin Owner** | `POST /api/credit-notes` | `credit-notes/service.ts`, `prepare.ts` |
| **Ubah**, **Ubah dan Kirim Lagi** | `PUT /api/credit-notes/{id}` | `credit-notes/service.ts` |
| **Izinkan & Kirim** (Owner) | `POST /api/credit-notes/{id}/allow` | `credit-notes/service.ts` |
| **Kirim Ulang** | `POST /api/credit-notes/{id}/send` | `credit-notes/whatsapp.ts` |
| **Batalkan** | `POST /api/credit-notes/{id}/cancel` | `credit-notes/service.ts` |
| **Catat Transfer** | `POST /api/credit-notes/{id}/transfer` | `credit-notes/service.ts` |
| **Unduh PDF** | `GET /api/credit-notes/{id}/pdf` | `credit-notes/document.ts` |
| Halaman customer, tanpa login | `GET /api/customer-credit-notes/{id}`, `GET /api/customer-credit-notes/{id}/pdf` | `credit-notes/public.ts` |
| **Saya Setuju**, tanpa login | `POST /api/customer-credit-notes/{id}/approve` | `credit-notes/public.ts`, `apply.ts` |
| **Minta Diubah**, tanpa login | `POST /api/customer-credit-notes/{id}/change-request` | `credit-notes/public.ts` |

Butuh menu `Debit & Credit Note`; `balances` juga terbuka untuk menu `Sales Order`. Daftarnya menerima `type`, `stage`
(`waiting`, `balance`, `transfer`, `done`, `cancelled`), `company_id`, dan `search`. Saldo dipilih lewat `credit_note_ids` di Buat SO dan Terima Pesanan (`sales-order`).

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `type` | Ya | `price` (harga kemahalan), `discount` (potongan menyusul), `cost` (biaya ditalangi) |
| `sales_order_id` | Ya | SO yang disetujui customer, tidak bisa diganti sesudah dibuat |
| `items` | Ya, `price` | `item_id` dan `price` yang benar per satuan di SO; satu barang sekali; barang gratis tidak bisa |
| `amount` | Ya, `discount` dan `cost` | rupiah, paling banyak nilai SO dikurangi credit note lain |
| `description` | Ya | maks. 300 karakter |
| `excess_use` | Ya, kalau potongan lebih dari sisa tagihan | `balance` atau `transfer` |
| `name`, `version`, `account` | `account` wajib kalau ada yang ditransfer | jawaban customer; rekening maks. 150 karakter |
| `proof` | Ya, untuk transfer | bukti transfer, foto atau PDF maks. 5 MB |
| `reason` | Ya, untuk `cancel` | alasan batal |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Alasan tidak dipilih | `Pilih kenapa customer dapat potongan` | 400 |
| 2 | SO belum bisa diberi credit note | `Pesanan ini belum diterima, ditolak, batal, atau pembayaran tes, jadi tidak bisa diberi credit note` | 409 |
| 3 | Tagihan SO sudah dihapus | `Tagihan pesanan ini sudah dihapus, jadi tidak bisa diberi credit note` | 409 |
| 4 | Customer belum setuju invoice-nya | `Customer belum menyetujui invoice-nya. Ubah syarat atau isi SO-nya saja` | 409 |
| 5 | Harga kemahalan tanpa barang | `Pilih barang yang harganya kemahalan` | 400 |
| 6 | Harga yang benar tidak lebih murah | `Harga {barang} yang benar harus lebih murah dari {harga di invoice}` | 400 |
| 7 | Melebihi nilai SO | `Potongan paling banyak {rupiah}, nilai SO ini dikurangi credit note lainnya`, `Credit note untuk SO ini sudah sebesar nilai SO-nya` | 400 |
| 8 | Lebih dari sisa tagihan tanpa pilihan | `Potongannya lebih besar dari sisa tagihan. Pilih simpan jadi saldo atau transfer ke customer` | 400 |
| 9 | Karyawan mengizinkan | `Hanya Owner yang dapat mengizinkan credit note` | 403 |
| 10 | Mengubah sesudah disetujui | `Credit note ini sudah disetujui customer, jadi isinya terkunci` | 409 |
| 11 | Rekening tidak lengkap | `Isi nama bank, nomor rekening, dan nama pemiliknya` | 400 |
| 12 | Customer menjawab yang sudah berubah | `Credit note ini sedang diubah atau sudah dibatalkan. Tunggu kabar berikutnya` | 409 |
| 13 | Saldo dipakai pesanan lain bersamaan | `Saldo credit note customer ini baru saja berubah. Muat ulang lalu periksa lagi` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `review` | Menunggu Owner | `proposed` atau `cancelled` |
| `proposed` | Menunggu Customer | `balance`, `transfer`, `done`, `revising`, atau `cancelled` |
| `revising` | Customer Minta Diubah | `proposed`, `review`, atau `cancelled` |
| `transfer` | Menunggu Transfer | `done` (**Catat Transfer**) |
| `balance` | **Saldo Rp ...**, lalu **Saldo Terpakai** | — |
| `done` | Selesai | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **SO tidak muncul di pilihan**: invoice DP atau Tempo belum disetujui customer, SO-nya pembayaran tes, atau credit note-nya sudah sebesar nilai SO.
- **Pilihan Credit Note tidak bisa ditekan**: cabangnya berjenis **Layanan & Penjualan**, yang tidak memakai Sales Order.
- **Saldo tidak muncul di Buat SO**: nomor WhatsApp atau cabangnya berbeda, atau saldonya sudah terpakai.
- **Uangnya belum ditransfer**: credit note tetap **Menunggu Transfer** sampai penjual menekan **Catat Transfer**.
- **Barang juga rusak**: buat **Return** untuk barangnya; credit note hanya untuk harga dan biaya.

```relasi
Debit & Credit Note | berisi | Credit note
Credit note | membutuhkan | Sales Order
Credit note | lalu | Hutang Piutang
Credit note saldo | lalu | Sales Order
Credit note | sama dengan | Nota kredit
Credit note | ditolak bila | Customer belum menyetujui invoice
Debit & Credit Note | memanggil | GET /api/credit-notes
```
