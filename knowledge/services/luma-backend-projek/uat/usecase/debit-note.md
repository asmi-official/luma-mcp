# Debit Note: menagih supplier sampai lunas — luma-backend-projek

## Ringkas

Menu **Debit & Credit Note** menagih yang menjadi tanggungan supplier: **Promo**, **Bonus** (`promo-supplier`), salah **Harga** di PO, dan **Biaya** yang dibayar lebih dulu.
Supplier menyetujui tagihannya dan memilih cara menggantinya, lalu penjual mengecek. Debit note baru **Lunas** setelah penjual setuju. Potongan untuk customer memakai credit note (`credit-note`).

## Untuk user

**Membuat debit note**: tekan **Buat**, pilih **Debit Note**, lalu alasannya. Bisa juga tekan **Tagih** di tab **Kesepakatan**.

*Promo atau Bonus* (hanya untuk cabang yang memakai Sales Order)
- Pilih promonya, lalu SO yang ditagih: semua barangnya sudah diterima customer dan return-nya selesai. Satu SO hanya bisa ditagih sekali.
- Jumlahnya dihitung dari barang yang benar-benar diterima customer, dikurangi return. Batas klaim promo diingatkan 14, 7, dan 1 hari sebelumnya.
- Supplier melihat Surat Promo, rincian SO, dan bukti barang diterima tanpa harga jual.
- Barang promo yang sudah punya harga sepakat dengan supplier itu memunculkan peringatan kuning **Harganya sudah dipotong di PO**. Hanya peringatan.

*Salah Harga*
- Pilih PO-nya. Yang harganya lebih mahal dari kesepakatan tampil di atas; PO lain bisa dicari.
- Harga yang benar terisi dari kesepakatan (`kesepakatan-supplier`), atau diisi sendiri per barang. Kosongkan barang yang harganya tidak salah.
- Yang dihitung hanya barang yang sudah diterima, tidak di-return, dan belum ditagih.
- Tanpa kesepakatan, **Bukti harga yang benar** dan **Penjelasan** wajib diisi.

*Biaya Pengganti*
- Pilih kesepakatan biayanya, atau tulis sendiri biayanya. Lalu pilih **Untuk PO** dan **Ambil dari Pengeluaran**; catat dulu di menu **Pengeluaran** kalau belum ada.
- Yang ditagih sebesar pengeluarannya, atau sampai batas kesepakatan untuk PO itu. Bukti bayar diambil dari Pengeluaran dan bisa diganti.

**Jawaban supplier** (link WhatsApp, tanpa login)
- **Saya Setuju**: debit note menjadi resmi, dan supplier diminta mengganti paling lambat 14 hari kemudian.
- **Minta Diubah**: penjual mengubah isinya atau menjelaskan, lalu **Kirim Lagi**. Yang dikeluarkan bisa ditagih lagi.

**Supplier memilih cara mengganti**

| Pilihan | Yang dikirim supplier | Sesudah penjual setuju |
|---|---|---|
| **Ganti Barang** (hanya bonus) | Jumlah dan tanggal kirim; surat jalan boleh kosong | Stok produk atau bahan Inventory bertambah sebanyak yang datang dalam kondisi baik. Barang gratis **Tanpa stok** tidak mengubah stok |
| **Transfer** | Jumlah, tanggal, dan bukti | **Pengeluaran** berkurang sebesar uang yang masuk |
| **Potong Tagihan** | PO yang dipotong dan bukti, misalnya surat potongan hutang | Hutang di PO itu berkurang |

**Mengecek penggantian**
1. Saring status **Perlu Dicek**, lalu buka debit note-nya. **Potong Tagihan** juga bisa dicek di **Hutang Piutang** dengan **Setujui Potongan** (`hutang-piutang`).
2. Transfer: isi **Uang yang masuk di rekening**, cocokkan dengan mutasi rekening. Barang: isi **Datang dalam kondisi baik** dan foto barangnya.
3. Tekan **Setuju, Lunas**. Kalau baru sebagian, tombolnya **Terima ...** dan supplier mengganti sisanya lewat link yang sama, boleh dengan cara lain.
4. **Tidak Sesuai** beserta alasannya kalau salah. Supplier dikabari dan mengirim lagi.

**Yang berubah saat Lunas**
- Tidak ada yang berubah di stok, Pengeluaran, atau hutang sebelum penjual setuju, dan debit note tidak pernah lunas sendiri, juga saat hutang PO-nya dibayar penuh.
- Salah harga: harga beli stok dari PO itu dibetulkan, jadi modal produknya ikut turun. Penjualan yang sudah tercatat tidak berubah.
- PDF debit note menulis diganti dengan apa, PO mana yang dipotong, dan siapa yang menyetujui. Bukti pembayaran PO-nya juga menulis debit note yang memotongnya.

**Hal lain**
- **Potong Tagihan** hanya untuk PO supplier itu yang barangnya sudah lengkap diterima dan belum lunas.
- **Ganti Barang** tidak tersedia untuk produk **Dibuat saat dipesan** yang bahannya lebih dari satu macam.
- Supplier yang belum mengganti diingatkan lewat WhatsApp: 3 hari sebelum batasnya, di harinya, sehari sesudahnya, lalu tiap 7 hari.
- **Batalkan Klaim** bisa selama belum disetujui supplier. Isinya bisa ditagih lagi.
- Barang rusak tetap di **Return**. Barang kurang atau ditolak dicatat saat **Terima Barang**.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, detail | `GET /api/debit-notes`, `GET /api/debit-notes/{id}` | `debit-notes/service.ts` |
| Pilihan PO salah harga | `GET /api/debit-notes/price-choices` | `debit-notes/choices.ts` |
| Pilihan PO dan pengeluaran | `GET /api/debit-notes/cost-choices` | `debit-notes/choices.ts` |
| **Kirim Debit Note** | `POST /api/debit-notes` | `debit-notes/service.ts`, `debit-notes/sources` |
| **Kirim Lagi** | `PUT /api/debit-notes/{id}` | `debit-notes/service.ts` |
| **Unduh PDF**, bukti barang diterima | `GET /api/debit-notes/{id}/pdf`, `GET /api/debit-notes/{id}/proofs/{usageId}` | `debit-notes/document.ts`, `proof.ts` |
| **Kirim Ulang** | `POST /api/debit-notes/{id}/send` | `debit-notes/whatsapp.ts` |
| **Batalkan Klaim** | `POST /api/debit-notes/{id}/cancel` | `debit-notes/service.ts` |
| **Setuju, Lunas**, **Terima ...**, **Setujui Potongan** | `POST /api/debit-notes/{id}/payments/{paymentId}/accept` | `debit-notes/payments.ts` |
| **Tidak Sesuai** | `POST /api/debit-notes/{id}/payments/{paymentId}/reject` | `debit-notes/payments.ts` |
| Halaman supplier, tanpa login | `GET /api/supplier-debit-notes/{id}` | `debit-notes/public.ts` |
| **Saya Setuju**, tanpa login | `POST /api/supplier-debit-notes/{id}/approve` | `debit-notes/public.ts` |
| **Minta Diubah**, tanpa login | `POST /api/supplier-debit-notes/{id}/change-request` | `debit-notes/public.ts` |
| **Kirim Bukti**, **Kirim Jawaban**, tanpa login | `POST /api/supplier-debit-notes/{id}/payments` | `debit-notes/public.ts` |
| Pengingat otomatis | berjalan sendiri | `debit-notes/reminders.ts` |

Butuh menu `Debit & Credit Note`. Daftarnya menerima `type`, `stage` (`waiting`, `checking`, `open`, `paid`, `cancelled`), `company_id`, dan `search`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `type` | Ya, untuk harga dan biaya | `price` atau `cost`; promo dan bonus ditentukan dari promonya |
| `trade_promo_id`, `usage_ids` | Ya, promo dan bonus | promo dan pemakaiannya (per SO) |
| `purchase_order_id` | Ya, harga dan biaya | PO-nya; tidak bisa diganti sesudah dikirim |
| `items` | Ya, harga | `item_id` dan `price` yang benar per satuan yang dibeli; `price` kosong = pakai kesepakatan |
| `expense_id`, `supplier_agreement_id` | `expense_id` wajib untuk biaya | pengeluaran berstatus Selesai; kesepakatan biayanya boleh kosong |
| `description`, `proof` | Ya, tanpa kesepakatan | penjelasan atau nama biaya; foto atau PDF maks. 5 MB |
| `method` | Ya, dari supplier | `transfer`, `offset` (Potong Tagihan), atau `goods` (Ganti Barang) |
| `sent_on` | Ya, dari supplier | transfer: tidak lebih dari hari ini; barang: paling lambat 60 hari lagi |
| `amount` | Tidak, saat setuju transfer | uang yang masuk; bawaannya seluruh sisa |
| `quantity`, `photo` | Ya, saat setuju barang | yang datang dalam kondisi baik; foto maks. 10 MB |
| `reason` | Ya, untuk `reject` dan `cancel` | maks. 200 karakter |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Tidak memilih SO | `Pilih Sales Order yang diklaim minimal 1` | 400 |
| 2 | Promonya ditanggung sendiri | `Promo ini ditanggung sendiri, jadi tidak ada yang diklaim` | 409 |
| 3 | Batas klaimnya lewat | `Batas klaim promo ini sudah lewat` | 409 |
| 4 | SO belum bisa diklaim | `{nomor SO} barangnya belum diterima semua`, `{nomor SO} return-nya belum selesai`, `{nomor SO} sudah masuk debit note lain` | 409 |
| 5 | Salah harga tanpa barang | `Pilih barang yang harganya salah` | 400 |
| 6 | Harga benar kosong atau tidak lebih murah | `Harga {barang} yang benar wajib diisi`, `Harga {barang} yang benar harus lebih murah dari harga di PO` | 400 |
| 7 | Barangnya tidak bisa ditagih | `{barang} dari PO ini belum datang, sudah dikembalikan, atau sudah ditagih` | 409 |
| 8 | Salah harga tanpa kesepakatan dan tanpa bukti | `Bukti harga yang benar wajib diisi, karena belum ada di kesepakatan` | 400 |
| 9 | Pengeluarannya tidak bisa dipakai | `Hanya pengeluaran yang sudah selesai yang bisa ditagih`, `Pembayaran PO tidak bisa ditagih sebagai biaya` | 400 |
| 10 | Pengeluarannya sudah ditagih | `Pengeluaran ini sudah ditagih di debit note lain` | 409 |
| 11 | Batas biaya habis | `{biaya} untuk {nomor PO} sudah ditagih sampai batasnya` | 409 |
| 12 | Kesepakatan biaya tidak cocok | `Kesepakatan ini belum disetujui atau tidak berlaku di tanggal pengeluarannya`, `PO ini bukan dari {supplier}` | 400 |
| 13 | Mengubah atau membatalkan sesudah disetujui | `Debit note ini sudah resmi, jadi isinya terkunci` | 409 |
| 14 | Mengganti barang untuk harga atau biaya | `Debit note ini tidak bisa diganti dengan barang. Pilih transfer atau potong tagihan` | 409 |
| 15 | Supplier mengirim lagi sebelum yang tadi dicek | `Kiriman sebelumnya masih dicek. Tunggu kabarnya dulu` | 409 |
| 16 | Sisa PO sudah lebih kecil dari potongannya | `Sisa tagihan {nomor PO} sudah lebih kecil dari potongannya. Pilih Tidak Sesuai supaya supplier memilih PO lain atau transfer` | 409 |
| 17 | Penggantian dijawab dua kali | `Penggantian ini sudah dicek` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `proposed` | Menunggu Supplier | `open`, `revising`, atau `cancelled` |
| `revising` | Minta Diubah | `proposed` atau `cancelled` |
| `open` | **Resmi, Belum Lunas**; **Cek Bukti** atau **Menunggu Barang** kalau ada kiriman supplier; **Belum Lunas, Sebagian** | `paid` |
| `paid` | Lunas, beserta keterangan diganti dengan apa | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **SO tidak bisa dipilih**: tulisan di sebelahnya menjelaskan, misalnya **Belum diterima** atau **Return belum selesai**.
- **Pilihan Promo atau Bonus tidak bisa ditekan**: cabangnya berjenis **Layanan & Penjualan**, yang tidak memakai Sales Order. Salah harga dan biaya tetap bisa.
- **Uang yang masuk kurang**: isi jumlah yang benar-benar masuk. Sisanya tetap ditagih.
- **Hutangnya terlanjur dibayar penuh**: debit note tetap terbuka. Supplier menggantinya dengan transfer, atau potongan di PO lain.
- **Barang di-return sesudah salah harganya ditagih**: uang kembalinya memakai harga yang benar (`return-pembelian`).
- **Customer me-return sesudah klaim promo disetujui**: jumlah debit note tidak berubah. Detailnya memberi tahu SO mana yang lebih klaim.
- **Pengeluaran tidak bisa dihapus**: uang pengganti dari debit note, `Uang ini tercatat dari Debit Note, jadi tidak bisa dihapus`; atau biaya yang sedang ditagih,
  `Pengeluaran ini sudah ditagih ke supplier lewat Debit Note, jadi tidak bisa dihapus`.

```relasi
Supply Chain | berisi | Debit & Credit Note
Debit & Credit Note | diatur di | Role Pengguna
Debit & Credit Note | membutuhkan | Supplier
Debit note promo | membutuhkan | Sales Order
Debit note salah harga | membutuhkan | Purchase Order
Debit note biaya | membutuhkan | Pengeluaran
Debit note transfer | lalu | Pengeluaran
Debit note potong tagihan | lalu | Hutang Piutang
Debit note ganti barang | lalu | Stok produk
Debit note | sama dengan | Klaim ke supplier
Debit & Credit Note | memanggil | GET /api/debit-notes
```
