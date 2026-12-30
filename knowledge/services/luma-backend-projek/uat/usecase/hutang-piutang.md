# Hutang Piutang: tagihan customer dan hutang ke supplier yang belum lunas — luma-backend-projek

## Ringkas

Menu **Hutang Piutang** mengumpulkan uang yang belum lunas: **Piutang** dari Sales Order DP dan Tempo (`sales-order`), dan **Hutang** dari
Purchase Order (`purchase-order`). Tidak ada yang dicatat manual di sini; isinya mengikuti pesanannya. Batas hutang customer juga diatur di sini.

## Untuk user

Menu ini ada di grup **Supply Chain** untuk semua jenis usaha. Di cabang **Layanan & Penjualan** hanya **Hutang** yang bisa dibuka. Karyawan melihatnya setelah dicentang di **Role Pengguna**, dan hanya tagihan cabangnya.

**Tab Piutang**
- Berisi SO DP dan Tempo yang sudah dikerjakan atau dikirim dan belum lunas. SO **Lunas** yang belum dibayar tidak ada di sini, karena barangnya belum dikerjakan.
- **Total piutang** dan **Sudah telat** ada di atas. Status tiap tagihan: **Belum Dihitung** (barangnya belum diterima semua), **... Hari Lagi**, **Hari Ini**, **Telat ... Hari**, atau **Bukti Perlu Dicek**.
- **Ingatkan** mengirim invoice dan link bayarnya ke WhatsApp customer sekarang juga.
- Klik nama customer untuk melihat batas hutang, yang terpakai, dan semua tagihannya.

**Hanya Owner**
1. **Beri Waktu**: isi **Jatuh tempo baru** dan alasannya. Tanggalnya hanya bisa mundur, dan customer dikabari tanggal barunya.
2. **Tidak Bisa Ditagih**: tagihannya ditutup dan tidak menjadi penjualan. Batas hutang customer itu menjadi 0. Uang yang sempat masuk tetap tercatat.
3. **Batas Hutang**: pilih customer, lalu isi boleh berhutang atau tidak, batasnya, dan **Jatuh tempo bawaan**. Customer dikenali dari nomor WhatsApp, dan batasnya berlaku di semua cabang.

**Tab Hutang**
- Berisi semua PO yang belum lunas dan tidak dibatalkan, beserta sisa dan jatuh temponya. Klik supplier atau nomor PO untuk membuka **Bayar Hutang**.
- Kalau ada debit note yang bisa memotongnya, di barisnya ada tanda, misalnya **Potongan Rp 260.000, perlu kamu cek**.

**Bayar Hutang**
1. **Kenapa sisanya segini?** merinci total PO, return, dan debit note yang sudah memotong, yang sudah dibayar, dan sisanya.
2. Supplier memilih memotong PO ini: cek suratnya, lalu **Setujui Potongan** atau **Tidak Sesuai**. Sesudah disetujui, sisa hutang langsung berkurang dan debit note-nya **Lunas** kalau sudah tertutup semua.
3. Supplier belum menjawab debit note-nya: tekan **Ingatkan Supplier**, atau **Tetap Bayar** penuh. Debit note tetap terbuka dan diganti supplier dengan transfer atau potongan di PO lain.
4. Bayar sisanya. Bukti pembayarannya menulis nilai PO, debit note yang memotong, dan yang dibayar (`purchase-order`).

**Pengingat otomatis** (mulai pukul 09.00 WIB)
- Customer: 3 hari sebelum jatuh tempo, di harinya, sehari sesudahnya, lalu tiap 7 hari. Berhenti selama ada bukti transfer yang belum dicek penjual.
- Owner, untuk hutang ke supplier: 3 hari sebelum dan di hari jatuh tempo, lewat tombol lonceng dan WhatsApp.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Tab **Piutang** | `GET /api/debts/receivables` | `debts/service.ts` |
| Tab **Hutang** | `GET /api/debts/payables` | `debts/service.ts` |
| **Bayar Hutang**: rincian dan debit note-nya | `GET /api/debts/payables/{id}` | `debts/service.ts`, `debts/open-notes.ts` |
| **Setujui Potongan**, **Tidak Sesuai** | `POST /api/debit-notes/{id}/payments/{paymentId}/accept`, `POST /api/debit-notes/{id}/payments/{paymentId}/reject` | `debit-notes/payments.ts` |
| **Batas Hutang**, daftar customer | `GET /api/debts/customers` | `debts/service.ts` |
| Detail customer | `GET /api/debts/customers/{phone}` | `debts/service.ts` |
| Sisa batas di form Sales Order | `GET /api/debts/customers/{phone}/credit` | `customer-credits/service.ts` |
| Simpan batas hutang (hanya Owner) | `PUT /api/debts/customers/{phone}/credit` | `customer-credits/service.ts` |
| **Ingatkan** | `POST /api/sales-orders/{id}/invoice` | `sales-orders/service.ts` |
| **Beri Waktu** (hanya Owner) | `PUT /api/sales-orders/{id}/due-date` | `sales-orders/owner-actions.ts` |
| **Tidak Bisa Ditagih** (hanya Owner) | `POST /api/sales-orders/{id}/write-off` | `sales-orders/owner-actions.ts` |
| Pengingat otomatis | berjalan sendiri | `payment-terms/reminders.ts` |

Butuh menu `Hutang Piutang`. Membayar butuh menu `Purchase Order`, dan menyetujui potongan butuh menu `Debit & Credit Note`. Rincian hutang juga bisa dibaca dengan menu `Purchase Order`. Sisa batas juga bisa dibaca dengan menu `Sales Order`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `company_id`, `search` | Tidak | cabang; nama customer atau supplier, atau nomor pesanannya |
| `customer_name`, `credit_limit`, `tempo_days` | Ya, untuk batas hutang | `credit_limit` rupiah bulat, 0 = tidak boleh berhutang; `tempo_days` 1 sampai 365 |
| `due_date`, `reason` | Ya, untuk Beri Waktu | sesudah jatuh tempo yang sekarang dan belum lewat |
| `reason` | Ya, untuk Tidak Bisa Ditagih | maks. 200 karakter |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Bukan Owner | `Hanya Owner yang dapat mengatur batas hutang`, `Hanya Owner yang dapat mengubah jatuh tempo`, `Hanya Owner yang dapat menghapus tagihan` | 403 |
| 2 | Batas kosong atau bukan rupiah bulat | `Batas hutang wajib diisi dalam rupiah` | 400 |
| 3 | Jatuh tempo bawaan di luar batas | `Jatuh tempo harus 1 sampai 365 hari` | 400 |
| 4 | Nomor yang belum pernah memesan dan belum punya batas | `Customer tidak ditemukan` | 404 |
| 5 | Beri Waktu dengan tanggal yang tidak mundur | `Jatuh tempo baru harus sesudah yang sekarang dan belum lewat` | 400 |
| 6 | Beri Waktu atau menutup tagihan sebelum barangnya diterima, atau sesudah lunas | `Hanya untuk pesanan yang semua barangnya sudah diterima dan belum lunas` | 409 |
| 7 | Menutup tagihan selagi ada bukti yang belum dicek | `Ada bukti transfer yang belum dicek. Cek dulu uangnya` | 409 |

## Aturan bisnis

- Yang memakai batas hutang: sisa pesanan yang barangnya boleh keluar sebelum lunas, dihitung sejak SO-nya dibuat. DP tidak ikut dihitung.
- Menurunkan batas atau mengubahnya menjadi 0 tidak mengubah tagihan yang sudah berjalan.
- Selama satu tagihan customer lewat jatuh tempo, DO pesanannya yang lain ditahan.
- Return memotong sisa tagihan lebih dulu (`return-penjualan`, `return-pembelian`).
- Credit note yang disetujui customer memotong sisa tagihan SO-nya; di tagihannya tertulis **Sudah dipotong credit note** beserta nomornya (`credit-note`).
- Debit note yang diganti dengan **Potong Tagihan** mengurangi hutang PO-nya setelah penjual menyetujui buktinya (`debit-note`). Membayar hutang tidak pernah melunasi debit note.
- Debit note salah harga dan biaya hanya ditandai di PO-nya selama PO itu belum lunas; klaim promo ditandai di semua hutang ke supplier itu.
- Pembayaran tes (Midtrans Sandbox) tidak masuk piutang.

## Kasus

- **Customer sudah transfer tetapi masih tertulis Bukti Perlu Dicek**: buka SO-nya, cocokkan uangnya, lalu jawab buktinya.
- **Total piutang berbeda dengan "Barang keluar, belum dibayar" di Dashboard**: piutang juga menghitung pesanan yang masih dikerjakan, sedangkan Dashboard hanya barang yang sudah keluar.
- **Pengingat tidak sampai**: WhatsApp usaha belum terhubung (`whatsapp-invoice`).
- **Menu tidak terlihat**: role karyawan belum dicentang.

```relasi
Hutang Piutang | diatur di | Role Pengguna
Hutang Piutang | membutuhkan | Sales Order
Hutang Piutang | membutuhkan | Purchase Order
Hutang Piutang | membutuhkan | Debit & Credit Note
Hutang Piutang | memanggil | GET /api/debts/payables/{id}
Batas hutang customer | diatur di | Hutang Piutang
Hutang Piutang | memanggil | GET /api/debts/receivables
Hutang Piutang | memanggil | GET /api/debts/payables
```
