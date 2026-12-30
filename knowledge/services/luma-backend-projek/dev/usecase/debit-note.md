# Debit Note: menagih promo ke supplier sampai lunas — luma-backend-projek

## Ringkas

Menu **Debit & Credit Note** menagih promo dan bonus yang ditanggung supplier (`promo-supplier`). Supplier menyetujui klaimnya, memilih sendiri cara menggantinya,
lalu penjual mengecek. Debit note baru **Lunas** setelah penjual setuju. Yang ada sekarang hanya debit note ke supplier; credit note untuk customer belum ada.

## Untuk user

**Membuat klaim**
1. **Buat Debit Note** lalu pilih promonya, atau **Buat Klaim** di detail promo.
2. Pilih SO yang diklaim. Hanya SO yang semua barangnya sudah diterima customer dan return-nya sudah selesai. Satu SO hanya bisa diklaim sekali; sisanya boleh diklaim lain waktu.
3. Kirim ke supplier. PDF debit note berisi nomor rekening cabang, dan link-nya berisi Surat Promo, rincian SO, dan bukti barang diterima tanpa harga jual.

- Jumlahnya dihitung sendiri dari barang yang benar-benar diterima customer, dikurangi return.
- Klaim harus dibuat paling lambat di batas klaim promonya. Diingatkan 14, 7, dan 1 hari sebelumnya, lewat tombol lonceng dan WhatsApp Owner.

**Jawaban supplier** (link WhatsApp, tanpa login)
- **Saya Setuju**: klaim menjadi resmi, dan supplier diminta mengganti paling lambat 14 hari kemudian.
- **Minta Diubah**: penjual menekan **Kirim Lagi** setelah menjelaskan, atau mengeluarkan SO yang bermasalah. SO yang dikeluarkan bisa diklaim lagi.

**Supplier memilih cara mengganti**

| Pilihan | Yang dikirim supplier | Sesudah penjual setuju |
|---|---|---|
| **Ganti Barang** (hanya promo barang gratis) | Jumlah dan tanggal kirim; surat jalan boleh kosong | Stok bertambah sebanyak yang datang dalam kondisi baik |
| **Transfer** | Jumlah, tanggal, dan bukti | **Pengeluaran** berkurang sebesar uang yang masuk |
| **Potong Tagihan** | PO yang dipotong dan bukti, misalnya surat potongan hutang | Hutang di PO itu berkurang |

**Mengecek penggantian**
1. Buka tab **Perlu Dicek**, lalu buka debit note-nya.
2. Transfer: isi **Uang yang masuk di rekening**, cocokkan dengan mutasi rekening. Barang: isi **Datang dalam kondisi baik** dan foto barangnya.
3. Tekan **Setuju, Lunas**. Kalau baru sebagian, tombolnya **Terima ...** dan supplier mengganti sisanya lewat link yang sama, boleh dengan cara lain.
4. **Tidak Sesuai** beserta alasannya kalau salah. Supplier dikabari dan mengirim lagi.

Tidak ada yang berubah di stok, Pengeluaran, atau hutang sebelum penjual setuju, dan debit note tidak pernah lunas sendiri.

**Hal lain**
- Barang gratis untuk customer tetap dikirim lewat DO, tidak menunggu ganti dari supplier.
- **Potong Tagihan** hanya untuk PO supplier itu yang barangnya sudah lengkap diterima dan belum lunas.
- **Ganti Barang** tidak tersedia untuk produk **Dibuat saat dipesan** yang bahannya lebih dari satu macam.
- Supplier yang belum mengganti diingatkan lewat WhatsApp: 3 hari sebelum batasnya, di harinya, sehari sesudahnya, lalu tiap 7 hari.
- **Batalkan Klaim** bisa selama belum disetujui supplier. SO-nya bisa diklaim lagi.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, detail | `GET /api/debit-notes`, `GET /api/debit-notes/{id}` | `debit-notes/service.ts` |
| Kirim klaim | `POST /api/debit-notes` | `debit-notes/service.ts` |
| **Kirim Lagi**, keluarkan SO | `PUT /api/debit-notes/{id}` | `debit-notes/service.ts` |
| **Unduh PDF**, bukti barang diterima | `GET /api/debit-notes/{id}/pdf`, `GET /api/debit-notes/{id}/proofs/{usageId}` | `debit-notes/document.ts`, `proof.ts` |
| **Kirim Ulang** | `POST /api/debit-notes/{id}/send` | `debit-notes/whatsapp.ts` |
| **Batalkan Klaim** | `POST /api/debit-notes/{id}/cancel` | `debit-notes/service.ts` |
| **Setuju, Lunas** atau **Terima ...** | `POST /api/debit-notes/{id}/payments/{paymentId}/accept` | `debit-notes/payments.ts` |
| **Tidak Sesuai** | `POST /api/debit-notes/{id}/payments/{paymentId}/reject` | `debit-notes/payments.ts` |
| Halaman supplier, tanpa login | `GET /api/supplier-debit-notes/{id}` | `debit-notes/public.ts` |
| **Saya Setuju**, tanpa login | `POST /api/supplier-debit-notes/{id}/approve` | `debit-notes/public.ts` |
| **Minta Diubah**, tanpa login | `POST /api/supplier-debit-notes/{id}/change-request` | `debit-notes/public.ts` |
| **Kirim Bukti**, **Kirim Jawaban**, tanpa login | `POST /api/supplier-debit-notes/{id}/payments` | `debit-notes/public.ts` |
| Pengingat otomatis | berjalan sendiri | `debit-notes/reminders.ts` |

Butuh menu `Debit & Credit Note`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `trade_promo_id`, `usage_ids` | Ya, membuat klaim | promo dan pemakaiannya (per SO) |
| `method` | Ya, dari supplier | `transfer`, `offset` (Potong Tagihan), atau `goods` (Ganti Barang) |
| `sent_on` | Ya, dari supplier | transfer: tidak lebih dari hari ini; barang: paling lambat 60 hari lagi |
| `proof` | Ya, kecuali `goods` | JPG, PNG, WEBP, atau PDF; maks. 5 MB |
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
| 5 | Mengubah atau membatalkan sesudah disetujui | `Debit note ini sudah resmi, jadi isinya terkunci` | 409 |
| 6 | Supplier mengirim lagi sebelum yang tadi dicek | `Kiriman sebelumnya masih dicek. Tunggu kabarnya dulu` | 409 |
| 7 | Sisa PO sudah lebih kecil dari potongannya | `Sisa tagihan {nomor PO} sudah lebih kecil dari potongannya. Pilih Tidak Sesuai supaya supplier memilih PO lain atau transfer` | 409 |
| 8 | Penggantian dijawab dua kali | `Penggantian ini sudah dicek` | 409 |
| 9 | Produknya tidak punya stok yang bisa ditambah | `Barang ini tidak punya stok yang bisa ditambah. Minta supplier mengganti dengan uang` | 409 |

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
- **Uang yang masuk kurang**: isi jumlah yang benar-benar masuk. Sisanya tetap ditagih.
- **Customer me-return sesudah klaim disetujui**: jumlah debit note tidak berubah. Detailnya memberi tahu SO mana yang lebih klaim, supaya bisa dibicarakan dengan supplier.
- **Uang klaim tidak bisa dihapus di Pengeluaran**: tercatat dari debit note, `Uang ini tercatat dari Debit Note, jadi tidak bisa dihapus`.

```relasi
Supply Chain | berisi | Debit & Credit Note
Debit & Credit Note | diatur di | Role Pengguna
Debit & Credit Note | membutuhkan | Promo & Kesepakatan
Debit & Credit Note | membutuhkan | Sales Order
Debit note transfer | lalu | Pengeluaran
Debit note potong tagihan | lalu | Hutang Piutang
Debit note ganti barang | lalu | Stok produk
Debit note | sama dengan | Klaim ke supplier
Debit & Credit Note | memanggil | GET /api/debit-notes
```
